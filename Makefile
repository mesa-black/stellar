.DEFAULT_GOAL := help
.PHONY: help test image serve stop sky extension browser ctlogs endorse audit anchor

# Everything runs in containers: the workstation needs a container engine, not
# Go. Podman by default; `make serve ENGINE=docker` works the same.
ENGINE ?= podman
IMAGE  ?= localhost/stellar
PORT   ?= 8099
TTY    := $(shell [ -t 0 ] && echo -t)

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-8s\033[0m %s\n", $$1, $$2}'

test: ## Check formatting, vet and run the tests
	$(ENGINE) build --target build -t $(IMAGE)-build .

# In the image that compiles Stellar, with the Firefox of its distribution:
# nothing to install on the machine, and the same browser for everybody.
browser: ## Drive the site in a real Firefox, without a window, and check what it shows
	@$(ENGINE) run --rm -v "$(CURDIR):/src:ro" -w /src \
		-e GOFLAGS=-buildvcs=false -e GOCACHE=/tmp/gocache -e HOME=/tmp -e STELLAR_BROWSER_REQUIRED=1 \
		$$(sed -n 's/^FROM --platform=[^ ]* \([^ ]*\) AS build$$/\1/p' Dockerfile) \
		sh -c 'apk add --no-cache firefox >/dev/null && go test -count=1 -run TestBrowser -v ./web'

# The logs rotate: each serves a few months of certificates. A receipt from
# a log opened since the list was taken cannot be checked.
ctlogs: ## Refresh ctlogs.json, the public logs whose receipts Stellar can check
	@go run tools/ctlogs.go

extension: ## Package the Firefox extension into bin/stellar-extension.zip
	@mkdir -p bin && rm -f bin/stellar-extension.zip
	@cd extension && zip -q -r -X ../bin/stellar-extension.zip . -x test.js -x README.md -x LISTING.md
	@printf '  %s\n' "bin/stellar-extension.zip"

image: ## Build the image (runs the tests first)
	$(ENGINE) build -t $(IMAGE) .

serve: image ## Serve the website on http://localhost:8099 (PORT=…, URL=https://… for share links)
	$(ENGINE) run --rm -i $(TTY) --name stellar --read-only --cap-drop=ALL \
		--security-opt=no-new-privileges -p 127.0.0.1:$(PORT):8080 $(IMAGE) \
		serve -addr :8080 $(if $(URL),-url $(URL))

stop: ## Stop the website started by `make serve`
	-$(ENGINE) stop stellar

sky: image ## Draw a key in the terminal: make sky KEY=~/.ssh/id_ed25519.pub or HOST=example.com
ifdef HOST
	@$(ENGINE) run --rm -i $(TTY) $(IMAGE) -host $(HOST)
else
	@test -n "$(KEY)" || { echo "usage: make sky KEY=<public key file> | HOST=<name>"; exit 2; }
	@$(ENGINE) run --rm -i $(TTY) $(IMAGE) - < $(KEY)
endif

# --- the signed cryptographic inventory -------------------------------------
# What Sablier says about this repository, as mesa.black and the Observatoire
# publish it: signed by this repository's key, dated by three authorities in
# three jurisdictions, anchored in Bitcoin. The pages go to web/audit, which
# the binary embeds and serves under /audit/: French at the root, English and
# Spanish under en/ and es/. Sablier runs from a release, in the image its own
# Makefile pins, with the key mounted read-only; the key never enters the
# repository: its public halves are in sablier.json, its private halves in
# ~/.sablier.
SABLIER_DIR ?= ../sablier
SABLIER_KEY ?= $(HOME)/.sablier/stellar.key
SABLIER_IMAGE ?= php:8.5-cli-alpine@sha256:1b413e16d0cb7eeba41057586d782e662f99079f2f260e368b0d64169e966404
SABLIER = $(ENGINE) run --rm -i -e HOME=/tmp -v "$(CURDIR):/app" -v "$(abspath $(SABLIER_DIR)):/sablier:ro" \
	-v "$(dir $(SABLIER_KEY)):/keys:ro" -w /app $(SABLIER_IMAGE) php /sablier/bin/sablier
KEY_IN = /keys/$(notdir $(SABLIER_KEY))
TSA ?= http://time.certum.pl,http://timestamp.globalsign.com/tsa/r6advanced1,http://timestamp.digicert.com
ANCHOR ?= opentimestamps

# A report that names a version it was not built from is the first thing this
# tool refuses: sablier must stand exactly on a release tag, clean.
# UNRELEASED=1 for a local run that is not meant to be published.
SABLIER_RELEASED = v=$$(sed -n "s/^ *public const \(string \)\{0,1\}NUMBER = '\([^']*\)';.*/\2/p" $(SABLIER_DIR)/src/Version.php); \
	 tag=$$(git -C $(SABLIER_DIR) describe --exact-match --tags HEAD 2>/dev/null || true); \
	 if [ -z "$(UNRELEASED)" ] && { [ "$$tag" != "v$$v" ] || [ -n "$$(git -C $(SABLIER_DIR) status --porcelain)" ]; }; then \
		echo "✗ sablier is not at a clean release ($$v, HEAD $${tag:-untagged}): check out the tag, or UNRELEASED=1"; exit 1; \
	 fi; printf '  sablier %s (%s)\n' "$$v" "$$tag"

endorse: ## Sign sablier.json, the declaration, with the repository's key
	@test -f "$(SABLIER_KEY)" || { echo "✗ signing key not found: $(SABLIER_KEY)"; exit 1; }
	@$(SABLIER) endorse sablier.json --sign=$(KEY_IN) --lang=fr

# One rendering per language, each with its own timestamp tokens: a document
# beside a token it never mentions would be a silent gap. The signature covers
# the findings, not the page, so the three carry the same digest.
audit: ## Write the signed, timestamped cryptographic inventory into web/audit
	@test -f "$(SABLIER_KEY)" || { echo "✗ signing key not found: $(SABLIER_KEY)"; exit 1; }
	@$(SABLIER_RELEASED)
	@for lang in fr en es; do \
		dir=web/audit; [ "$$lang" = fr ] || dir=web/audit/$$lang; \
		mkdir -p "$$dir"; \
		$(SABLIER) scan . --out="$$dir/report.html" --audit="$$dir/audit.html" --pdf="$$dir/report.pdf" \
			--lang=$$lang --sign=$(KEY_IN) --timestamp=$(TSA) --anchor=$(ANCHOR) --quiet || exit 1; \
		test -s "$$dir/report.html.tsr" \
			|| { echo "✗ no token for $$lang: the inventory would claim a date nobody attests"; exit 1; }; \
	done
	@$(SABLIER) verify web/audit/report.html.sig --declare=sablier.json --lang=fr

# A fresh anchoring is a promise from the calendars, not a proof: they put
# their digests in a block every few hours. Run this some hours after `make
# audit`, and commit the proofs it completes.
anchor: ## Complete the Bitcoin anchoring of the inventory, hours after make audit
	@for dir in web/audit web/audit/en web/audit/es; do \
		test -f "$$dir/report.html.ots" || continue; \
		$(SABLIER) anchor "$$dir/report.html.ots" --lang=fr; \
	done

# The site's declaration in the format of draft-nadaud-crypto-declaration: the
# decisions of sablier.json for stellar.mesa.black, signed in full by both halves of the
# repository's key, served at /.well-known/crypto-declaration.json. It prints
# the TXT record that binds the key to the domain, at _crypto-declaration.
declaration: ## Write /.well-known/crypto-declaration.json and print its DNS record
	@$(SABLIER) publish-declaration sablier.json --host=stellar.mesa.black --sign=$(KEY_IN) --out=. --lang=fr
