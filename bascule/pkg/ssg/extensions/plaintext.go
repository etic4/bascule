package extensions

import (
	"bytes"

	"github.com/yuin/goldmark/v2/ast"
)

// headingText returns the text of a heading as the editor of the admin sees it,
// since it finds the address of the headings by itself: without the images, and
// with the tags, which it shows. Pendant of extractHeadings() in
// ui/static/editor/headings.js.
func headingText(heading ast.Node, source []byte) []byte {
	var buf bytes.Buffer
	writePlainText(&buf, heading, source, true)
	return buf.Bytes()
}

// altText returns the description of an image, without its formatting. Pendant
// of altText() in ui/static/editor/markdown.js.
func altText(image *ast.Image, source []byte) []byte {
	var buf bytes.Buffer
	writePlainText(&buf, image, source, false)
	return buf.Bytes()
}

func writePlainText(buf *bytes.Buffer, parent ast.Node, source []byte, heading bool) {
	for n := parent.FirstChild(); n != nil; n = n.NextSibling() {
		switch n := n.(type) {
		case *ast.Text:
			buf.WriteString(n.Value.Value(source))
			if n.SoftLineBreak() || n.HardLineBreak() {
				buf.WriteByte(' ')
			}
		case *ast.CodeSpan:
			buf.WriteString(n.Value.Value(source))
		case *ast.AutoLink:
			buf.WriteString(n.Label.Value(source))
		case *ast.RawHTML:
			if heading {
				buf.WriteString(n.Value.Value(source))
			}
		case *ast.Image:
			if !heading {
				writePlainText(buf, n, source, heading)
			}
		default:
			writePlainText(buf, n, source, heading)
		}
	}
}
