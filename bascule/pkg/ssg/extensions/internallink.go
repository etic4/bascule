package extensions

import (
	"fmt"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// InternalLinkTransformer rewrites @/ links to root-relative URLs
// and collects warnings for broken links.
type InternalLinkTransformer struct {
	KnownPaths    map[string]bool // Set of valid content paths (e.g. "blog/mon-article")
	CurrentSource string          // Source file being rendered (e.g. "agenda/mon-article.md")
	Warnings      []string        // Populated with broken link warnings after Transform
}

func (t *InternalLinkTransformer) Transform(node *ast.Document, reader text.Reader, pc parser.Context) {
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

		// Check for broken links
		if t.KnownPaths != nil && path != "" {
			lookupPath := strings.Trim(resolved, "/")
			if !t.KnownPaths[lookupPath] {
				t.Warnings = append(t.Warnings, fmt.Sprintf("lien interne cass\u00e9 : %s (dans %s)", dest, t.CurrentSource))
			}
		}

		link.Destination = []byte(resolved)
		return ast.WalkContinue, nil
	})
}

type internalLinkExtension struct {
	Transformer *InternalLinkTransformer
}

// NewInternalLinkExtension creates a goldmark extension for internal @/ links.
// knownPaths is a set of valid content paths for broken link detection (can be nil).
// Returns the transformer (to read Warnings after conversion) and the extension.
func NewInternalLinkExtension(knownPaths map[string]bool) (*InternalLinkTransformer, goldmark.Extender) {
	t := &InternalLinkTransformer{KnownPaths: knownPaths}
	return t, &internalLinkExtension{Transformer: t}
}

func (e *internalLinkExtension) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(
		parser.WithASTTransformers(
			util.Prioritized(e.Transformer, 100),
		),
	)
}
