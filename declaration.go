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
)
