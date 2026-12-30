package extensions

import (
	"io"
	"strings"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/renderer"
	"github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/util"
)

func renderLink(writer io.Writer, source []byte, node ast.Node, entering bool, rc renderer.Context) (ast.WalkStatus, error) {
	w := writer.(util.BufWriter)
	link := node.(*ast.Link)
	if entering {
		address := link.Destination.Value(source)
		_, _ = w.WriteString(`<a href="`)
		writeAddress(rc, address)
		_, _ = w.WriteString(`"`)
		if !link.Title.IsEmpty() {
			_, _ = w.WriteString(` title="`)
			_, _ = link.Title.WriteTo(html.ContextTextWriter(rc), source)
			_, _ = w.WriteString(`"`)
		}
		if strings.HasPrefix(address, "http://") || strings.HasPrefix(address, "https://") {
			_, _ = w.WriteString(` target="_blank" rel="noopener"`)
		}
		_, _ = w.WriteString(">")
	} else {
		_, _ = w.WriteString("</a>")
	}
	return ast.WalkContinue, nil
}

func renderAutoLink(writer io.Writer, source []byte, node ast.Node, entering bool, rc renderer.Context) (ast.WalkStatus, error) {
	w := writer.(util.BufWriter)
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.AutoLink)
	address, label := n.Destination.Value(source), n.Label.Value(source)

	_, _ = w.WriteString(`<a href="`)
	writeAddress(rc, address)
	_, _ = w.WriteString(`"`)
	isEmail := address != label // goldmark has added mailto:
	if !isEmail && !IsDangerousAddress(address) {
		_, _ = w.WriteString(` target="_blank" rel="noopener"`)
	}
	_, _ = w.WriteString(`>`)
	_, _ = html.ContextTextWriter(rc).WriteString(label)
	_, _ = w.WriteString(`</a>`)
	return ast.WalkContinue, nil
}

// NewExternalLinkExtension creates the extension that adds target="_blank"
// rel="noopener" to external links (those starting with http:// or https://).
func NewExternalLinkExtension() Extension {
	return Extension{
		html: []html.Option{
			html.WithNodeRenderer(ast.KindLink, html.NodeRendererFunc(renderLink)),
			html.WithNodeRenderer(ast.KindAutoLink, html.NodeRendererFunc(renderAutoLink)),
		},
	}
}
