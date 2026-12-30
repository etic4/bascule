// Package extensions defines the Markdown of the sites: goldmark, and what
// Bascule adds to it.
package extensions

import (
	"io"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// Extension adds a syntax, or changes the HTML of another one.
type Extension = goldmark.Extender

// NewTableExtension creates the extension for the tables of goldmark.
func NewTableExtension() Extension { return extension.NewTable() }

// Markdown converts texts to HTML with some extensions.
type Markdown struct {
	md goldmark.Markdown
}

// New returns a Markdown with these extensions only.
func New(extensions ...Extension) *Markdown {
	return &Markdown{goldmark.New(goldmark.WithExtensions(extensions...))}
}

// Parse returns the tree of a text.
func (m *Markdown) Parse(source []byte) ast.Node {
	return m.md.Parser().Parse(text.NewReader(source), withIDs())
}

// Convert writes the HTML of a text.
func (m *Markdown) Convert(source []byte, w io.Writer) error {
	return m.md.Convert(source, w, withIDs())
}

// withIDs gives each text its own IDs: the duplicates are counted per page.
func withIDs() parser.ParseOption {
	return parser.WithContext(parser.NewContext(parser.WithIDs(NewFrenchIDs())))
}
