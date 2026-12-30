package extensions

import (
	"fmt"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// FrenchIDs implements parser.IDs with a French-friendly slugifier.
// Create a new instance per page — do not share across pages,
// otherwise duplicate counters accumulate incorrectly.
type FrenchIDs struct {
	values map[string]bool
}

// NewFrenchIDs returns a new IDs instance for heading ID generation.
func NewFrenchIDs() parser.IDs {
	return &FrenchIDs{values: map[string]bool{}}
}

// Generate produces an ID for a heading based on its text content.
// Duplicate headings get suffixed with -1, -2, etc.
func (ids *FrenchIDs) Generate(value []byte, kind ast.NodeKind) []byte {
	slug := Slugify(string(value))
	if slug == "" {
		slug = "heading"
	}

	if !ids.values[slug] {
		ids.values[slug] = true
		return []byte(slug)
	}

	for i := 1; ; i++ {
		candidate := fmt.Sprintf("%s-%d", slug, i)
		if !ids.values[candidate] {
			ids.values[candidate] = true
			return []byte(candidate)
		}
	}
}

// Put registers an existing ID so it won't be reused.
func (ids *FrenchIDs) Put(value []byte) {
	ids.values[string(value)] = true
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
			node.SetAttributeString("id", pc.IDs().Generate(headingText(node, reader.Source()), ast.KindHeading))
		}
		return ast.WalkContinue, nil
	})
}

type headingIDsExtension struct{}

// NewHeadingIDsExtension creates a goldmark extension that gives an ID to the
// headings, with the parser.IDs of the context.
func NewHeadingIDsExtension() goldmark.Extender { return &headingIDsExtension{} }

func (e *headingIDsExtension) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(
		parser.WithASTTransformers(
			// After the ones that remove the attributes from the text.
			util.Prioritized(&headingIDsTransformer{}, 200),
		),
	)
}
