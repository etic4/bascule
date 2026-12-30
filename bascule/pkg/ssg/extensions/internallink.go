package extensions

import (
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// internalLinkTransformer rewrites @/ links to root-relative URLs.
type internalLinkTransformer struct{}

func (t *internalLinkTransformer) Transform(node *ast.Document, reader text.Reader, pc parser.Context) {
	_ = ast.Walk(node, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		link, ok := n.(*ast.Link)
		if !ok {
			return ast.WalkContinue, nil
		}
		dest := string(link.Destination)
		if !strings.HasPrefix(dest, "@/") {
			return ast.WalkContinue, nil
		}
		// Strip @/ prefix
		path := dest[2:]
		// Ensure trailing slash. Without a path, the link leads to the home page.
		if path != "" && !strings.HasSuffix(path, "/") {
			path = path + "/"
		}
		// Add leading slash
		resolved := "/" + path

		link.Destination = []byte(resolved)
		return ast.WalkContinue, nil
	})
}

type internalLinkExtension struct{}

// NewInternalLinkExtension creates a goldmark extension for internal @/ links.
func NewInternalLinkExtension() goldmark.Extender { return &internalLinkExtension{} }

func (e *internalLinkExtension) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(
		parser.WithASTTransformers(
			util.Prioritized(&internalLinkTransformer{}, 100),
		),
	)
}
