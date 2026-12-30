package extensions

import (
	"io"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer"
	"github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/text"
	"github.com/yuin/goldmark/v2/util"
)

// Underline AST node (inline, wraps content).
var KindUnderline = ast.NewNodeKind("Underline")

type Underline struct {
	ast.BaseInline
}

func (n *Underline) Kind() ast.NodeKind        { return KindUnderline }
func (n *Underline) Dump([]byte) *ast.NodeDump { return ast.NewNodeDump(n, nil) }

// Delimiter processor for ++ pairs.
type underlineDelimiterProcessor struct{}

func (p *underlineDelimiterProcessor) IsDelimiter(b byte) bool { return b == '+' }
func (p *underlineDelimiterProcessor) CanOpenCloser(opener, closer *parser.Delimiter) bool {
	// After a pair, `+++a+++` has a sign left on each side: it stays in the text.
	return opener.Char == closer.Char && opener.Length >= 2 && closer.Length >= 2
}
func (p *underlineDelimiterProcessor) OnMatch(consumes int) ast.Node {
	if consumes != 2 {
		return nil // ParseDelimiter does not ask CanOpenCloser for a simple text
	}
	n := &Underline{}
	n.Init(n)
	return n
}

// Inline parser
type underlineParser struct{}

func (s *underlineParser) Trigger() []byte { return []byte{'+'} }

func (s *underlineParser) Parse(parent ast.Node, block text.Reader, pc parser.Context) ast.Node {
	return parser.ParseDelimiter(block, 2, &underlineDelimiterProcessor{}, pc)
}

// Renderer
func renderUnderline(writer io.Writer, source []byte, node ast.Node, entering bool, rc renderer.Context) (ast.WalkStatus, error) {
	w := writer.(util.BufWriter)
	if entering {
		_, _ = w.WriteString("<u>")
	} else {
		_, _ = w.WriteString("</u>")
	}
	return ast.WalkContinue, nil
}

// NewUnderlineExtension creates the extension for ++text++.
func NewUnderlineExtension() Extension {
	return Extension{
		parser: []parser.Option{
			parser.WithInlineParsers(util.Prioritized[parser.InlineParser](&underlineParser{}, 51)),
		},
		html: []html.Option{
			html.WithNodeRenderer(KindUnderline, html.NodeRendererFunc(renderUnderline)),
		},
	}
}
