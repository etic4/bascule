package extensions

import (
	"strings"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/text"
	"github.com/yuin/goldmark/v2/util"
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
		dest := link.Destination.Value(reader.Source())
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

		link.Destination = text.NewSingleLineValueFromString(resolved, text.IdentityDecoder)
		return ast.WalkContinue, nil
	})
}

// NewInternalLinkExtension creates the extension for internal @/ links.
func NewInternalLinkExtension() Extension {
	return Extension{
		parser: []parser.Option{
			parser.WithASTTransformers(util.Prioritized[parser.ASTTransformer](&internalLinkTransformer{}, 100)),
		},
	}
}
