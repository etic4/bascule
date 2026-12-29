package extensions

import (
	"bytes"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
)

// ExternalLinkRenderer adds target="_blank" rel="noopener" to external links
// (those starting with http:// or https://).
type ExternalLinkRenderer struct{}

// NewExternalLinkRenderer returns a goldmark NodeRenderer for external links.
func NewExternalLinkRenderer() renderer.NodeRenderer {
	return &ExternalLinkRenderer{}
}

func (r *ExternalLinkRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindLink, r.renderLink)
	reg.Register(ast.KindAutoLink, r.renderAutoLink)
}

func (r *ExternalLinkRenderer) renderLink(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	link := node.(*ast.Link)
	dest := string(link.Destination)
	isExternal := strings.HasPrefix(dest, "http://") || strings.HasPrefix(dest, "https://")

	if entering {
		_, _ = w.WriteString(`<a href="`)
		_, _ = w.Write(util.EscapeHTML(link.Destination))
		_, _ = w.WriteString(`"`)
		if link.Title != nil {
			_, _ = w.WriteString(` title="`)
			_, _ = w.Write(util.EscapeHTML(link.Title))
			_, _ = w.WriteString(`"`)
		}
		if isExternal {
			_, _ = w.WriteString(` target="_blank" rel="noopener"`)
		}
		_, _ = w.WriteString(">")
	} else {
		_, _ = w.WriteString("</a>")
	}
	return ast.WalkContinue, nil
}

func (r *ExternalLinkRenderer) renderAutoLink(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.AutoLink)
	url := n.URL(source)
	label := n.Label(source)

	_, _ = w.WriteString(`<a href="`)
	if n.AutoLinkType == ast.AutoLinkEmail && !bytes.HasPrefix(bytes.ToLower(url), []byte("mailto:")) {
		_, _ = w.WriteString("mailto:")
	}
	_, _ = w.Write(util.EscapeHTML(util.URLEscape(url, false)))
	_, _ = w.WriteString(`"`)
	if n.AutoLinkType == ast.AutoLinkURL {
		_, _ = w.WriteString(` target="_blank" rel="noopener"`)
	}
	_, _ = w.WriteString(`>`)
	_, _ = w.Write(util.EscapeHTML(label))
	_, _ = w.WriteString(`</a>`)
	return ast.WalkContinue, nil
}

type externalLinkExtension struct{}

// NewExternalLinkExtension creates a goldmark extension that adds
// target="_blank" rel="noopener" to external links.
func NewExternalLinkExtension() goldmark.Extender {
	return &externalLinkExtension{}
}

func (e *externalLinkExtension) Extend(m goldmark.Markdown) {
	m.Renderer().AddOptions(
		renderer.WithNodeRenderers(
			util.Prioritized(NewExternalLinkRenderer(), 50),
		),
	)
}
