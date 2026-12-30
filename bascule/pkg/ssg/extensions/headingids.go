package extensions

import (
	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/text"
	"github.com/yuin/goldmark/v2/util"
)

// frenchIDs makes the ID of a heading from its text. The parser adds -1, -2, etc.
// to the ones a page already has.
type frenchIDs struct{}

func (frenchIDs) Generate(value []byte, _ ast.NodeKind) []byte {
	if slug := Slugify(string(value)); slug != "" {
		return []byte(slug)
	}
	return []byte("heading")
}

// headingIDsTransformer gives an ID to the headings, aligned or not. The one of
// goldmark is made from the source: it contains the colors and the addresses.
type headingIDsTransformer struct{}

func (t *headingIDsTransformer) Transform(doc *ast.Document, reader text.Reader, pc parser.Context) {
	_ = ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		aligned, ok := node.(*TextAlign)
		if node.Kind() == ast.KindHeading || ok && aligned.isHeading() {
			setAttribute(node, "id", string(pc.IDs().Generate(headingText(node, reader.Source()), ast.KindHeading)))
		}
		return ast.WalkContinue, nil
	})
}

// NewHeadingIDsExtension creates the extension that gives an ID to the headings.
func NewHeadingIDsExtension() Extension {
	return Extension{
		parser: []parser.Option{
			parser.WithIDGenerator(frenchIDs{}),
			// After the ones that remove the attributes from the text.
			parser.WithASTTransformers(util.Prioritized[parser.ASTTransformer](&headingIDsTransformer{}, 200)),
		},
	}
}
