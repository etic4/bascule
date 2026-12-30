package extensions

import (
	"github.com/yuin/goldmark/v2/renderer"
	"github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/util"
)

// IsDangerousAddress tells if an address is left out of the site, as it could run
// a script: `javascript:`, `vbscript:`, `file:`, and `data:` except for the
// common image formats.
func IsDangerousAddress(address string) bool {
	return html.IsDangerousURL(string(util.URLEscape([]byte(address))))
}

// writeAddress writes an address in an attribute, or nothing if it is dangerous.
func writeAddress(rc renderer.Context, address string) {
	if !IsDangerousAddress(address) {
		_, _ = html.ContextLinkURLWriter(rc).WriteString(address)
	}
}
