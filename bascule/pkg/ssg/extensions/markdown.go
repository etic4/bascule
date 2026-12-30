// Package extensions defines the Markdown of the sites: goldmark, and what
// Bascule adds to it.
package extensions

import (
	"io"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/text"
)

// Extension adds a syntax, or changes the HTML of another one. It belongs to one
// Markdown only.
type Extension struct {
	parser []parser.Option
	html   []html.Option
}

// ParserOptions implements parser.Extension.
func (e Extension) ParserOptions(*parser.Config) []parser.Option { return e.parser }

// RendererOptions implements html.Extension.
func (e Extension) RendererOptions(*html.Config) []html.Option { return e.html }

// Markdown converts texts to HTML with some extensions.
type Markdown struct {
	parser   parser.Parser
	renderer html.Renderer
}

// New returns a Markdown with these extensions only.
func New(extensions ...Extension) *Markdown {
	var parserOptions []parser.Option
	var htmlOptions []html.Option
	for _, e := range extensions {
		parserOptions = append(parserOptions, parser.WithExtensions(e))
		htmlOptions = append(htmlOptions, html.WithExtensions(e))
	}
	return &Markdown{parser.New(parserOptions...), html.New(htmlOptions...)}
}

// Parse returns the tree of a text.
func (m *Markdown) Parse(source []byte) ast.Node { return m.parser.Parse(source) }

// Convert writes the HTML of a text.
func (m *Markdown) Convert(source []byte, w io.Writer) error {
	return m.renderer.Render(w, source, m.Parse(source))
}

// cutText removes the first bytes of a text.
func cutText(t *ast.Text, length int, decoder text.Decoder) {
	index := t.Value.Index()
	t.Value = text.NewSingleLineValueFromIndex(text.NewIndex(index.Start+length, index.Stop), decoder)
}

// setAttribute sets an attribute of a node, as it will be read.
func setAttribute(n ast.Node, name, value string) {
	n.SetAttribute(name, text.NewMultiLineValueFromString(value, text.IdentityDecoder))
}

// attribute returns an attribute set by setAttribute, or "" if there is none.
func attribute(n ast.Node, name string) string {
	value, _ := n.Attribute(name)
	return value.Value(nil)
}
