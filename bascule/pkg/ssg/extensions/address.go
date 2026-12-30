package extensions

import (
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/util"
)

// ResolveAddress returns the address of a link or an image without the escapes
// and the entities of Markdown: `a\_b&amp;c` is `a_b&c`.
func ResolveAddress(destination []byte) []byte { return resolve(destination) }

// resolve returns a text of the source without its escapes and entities.
func resolve(source []byte) []byte {
	return util.ResolveEntityNames(util.ResolveNumericReferences(util.UnescapePunctuations(source)))
}

// IsDangerousAddress tells if a resolved address is left out of the site, as it
// could run a script: `javascript:`, `vbscript:`, `file:`, and `data:` except
// for the common image formats.
func IsDangerousAddress(address []byte) bool {
	return html.IsDangerousURL(util.URLEscape(address, false))
}

// writeAddress writes a resolved address in an attribute, or nothing if it is
// dangerous.
func writeAddress(w util.BufWriter, address []byte) {
	if !IsDangerousAddress(address) {
		_, _ = w.Write(util.EscapeHTML(util.URLEscape(address, false)))
	}
}

// writeText writes a text of the source in an attribute.
func writeText(w util.BufWriter, source []byte) {
	html.DefaultWriter.Write(w, source)
}
