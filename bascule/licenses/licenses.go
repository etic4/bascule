// Package licenses holds the license of Bascule and those of the software it
// contains, to be distributed with the binary.
package licenses

import _ "embed"

// AGPL is the license of Bascule, the same text as LICENSE at the root of the
// repository.
//
//go:embed AGPL-3.0.txt
var AGPL string

// ThirdParty is written by tools/licenses.sh.
//
//go:embed third-party.txt
var ThirdParty string
