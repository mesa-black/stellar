package stellar

import _ "embed"

// The repository's declaration to Sablier (sablier.json): what the project
// holds, with which cryptography, and how long each part must stay
// confidential, with its signature by the repository's key. Part of the
// binary, so the declaration served is the one of the build that serves it.
var (
	//go:embed sablier.json
	Declaration []byte
	//go:embed sablier.json.sig
	DeclarationSignature []byte
	// The same decisions in the format of draft-nadaud-crypto-declaration,
	// written by `make declaration`: what the site says about itself, bound to
	// the domain by the TXT record at _crypto-declaration.stellar.mesa.black.
	//go:embed crypto-declaration.json
	CryptoDeclaration []byte
	//go:embed crypto-declaration.json.sig
	CryptoDeclarationSignature []byte
)
