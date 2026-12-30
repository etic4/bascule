package extensions

import (
	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/extension"
	extast "github.com/yuin/goldmark/v2/extension/ast"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/text"
	"github.com/yuin/goldmark/v2/util"
)

// textAboveTable replaces the text left above a table by a copy. goldmark v2.2.1
// only looks if the paragraph is still there to know that it became a table: a
// line of - or = below the table would make a heading of the text, and move it
// after the table.
type textAboveTable struct{}

func (textAboveTable) Transform(node *ast.Paragraph, reader text.Reader, pc parser.Context) {
	if _, ok := node.NextSibling().(*extast.Table); !ok {
		return
	}
	paragraph := ast.NewParagraph()
	paragraph.SetSource(node.Source())
	paragraph.SetPos(node.Pos())
	paragraph.SetBlankPreviousLines(node.HasBlankPreviousLines())
	node.Parent().ReplaceChild(node, paragraph)
}

// NewTableExtension creates the extension for the tables of goldmark.
func NewTableExtension() Extension {
	return Extension{
		parser: append(extension.NewTableParser().ParserOptions(&parser.Config{}),
			// After the one that makes the tables, 200.
			parser.WithParagraphTransformers(util.Prioritized[parser.ParagraphTransformer](textAboveTable{}, 201))),
		html: extension.NewTableHTMLRenderer().RendererOptions(&html.Config{}),
	}
}
