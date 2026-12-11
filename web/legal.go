package web

import (
	"embed"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// What the site says about itself rather than about keys: who publishes it
// and what it keeps, where to report a flaw, and the inventory of its
// cryptography.

func (s *Server) legal(w http.ResponseWriter, r *http.Request) {
	v := s.newView(r, "")
	v.Legal, v.ReadsLogs = true, s.Logs != nil
	v.finish()
	render(w, http.StatusOK, v)
}

// securityExpires is the date after which security.txt must not be believed
// (RFC 9116): the same as on the other sites of BlackMesa, renewed with them.
const securityExpires = "2027-10-20T00:00:00.000Z"

// securityTxt says where to report a flaw: in private, on GitHub, as
// SECURITY.md asks. Canonical is the site's own address, when it knows it: a
// copy served under another name must not claim to be this one.
func (s *Server) securityTxt(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	text := "Contact: https://github.com/mesa-black/stellar/security/advisories/new\n" +
		"Expires: " + securityExpires + "\n" +
		"Preferred-Languages: fr, en, es\n"
	if s.BaseURL != "" {
		text += "Canonical: " + s.BaseURL + "/.well-known/security.txt\n"
	}
	text += "Policy: https://github.com/mesa-black/stellar/security/policy\n"
	io.WriteString(w, text)
}

// serveDeclaration answers with the repository's declaration to Sablier, or its
// signature: both JSON, where a program looking for what the site declares
// would look. `sablier verify sablier.json.sig --declare=sablier.json` checks
// the pair.
func serveDeclaration(body []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.Write(body)
	}
}

// The signed inventory of the site's cryptography, as Sablier writes it with
// `make audit`: the report in French at the root, in English and Spanish under
// en/ and es/, each with its signatures, timestamp tokens and Bitcoin anchoring
// beside it. They are part of the binary, so the inventory served is the one
// of the build that serves it. Until the first audit the directory holds
// nothing but its placeholder, and /audit/ answers 404.
//
//go:embed all:audit
var auditFS embed.FS

// auditTypes names what the files beside a report are; the rest is known to
// Go (.html, .pdf).
var auditTypes = map[string]string{
	".sig": "application/json",
	".tsr": "application/timestamp-reply",
	".ots": "application/octet-stream",
}

func auditFiles() http.Handler {
	files, _ := fs.Sub(auditFS, "audit")
	server := http.FileServerFS(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/audit/")
		// Files only: no listing of a directory, nothing hidden.
		if name == "" || strings.HasSuffix(name, "/") || strings.HasPrefix(path.Base(name), ".") {
			http.NotFound(w, r)
			return
		}
		if kind, ok := auditTypes[path.Ext(name)]; ok {
			w.Header().Set("Content-Type", kind)
		}
		// A new audit replaces the files under the same names.
		w.Header().Set("Cache-Control", "no-cache")
		// Sablier's pages carry their style inline and their pictures as
		// data: the policy of the site would show them bare. Still no
		// script, no form, nothing from elsewhere.
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src data:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/" + name
		server.ServeHTTP(w, r2)
	})
}

// AuditURL is the inventory in the page's language, the French one when
// there is no other, and empty before the first audit.
func (v view) AuditURL() string {
	for _, name := range []string{v.Lang + "/report.html", "report.html"} {
		if _, err := fs.Stat(auditFS, "audit/"+name); err == nil {
			return "/audit/" + name
		}
	}
	return ""
}
