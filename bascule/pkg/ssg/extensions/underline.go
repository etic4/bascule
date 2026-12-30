package extensions

import (
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Underline AST node (inline, wraps content).
var KindUnderline = ast.NewNodeKind("Underline")

type Underline struct {
	ast.BaseInline
}

func (n *Underline) Kind() ast.NodeKind { return KindUnderline }
func (n *Underline) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, nil, nil)
}

// Delimiter processor for ++ pairs.
type underlineDelimiterProcessor struct{}

func (p *underlineDelimiterProcessor) IsDelimiter(b byte) bool { return b == '+' }
func (p *underlineDelimiterProcessor) CanOpenCloser(opener, closer *parser.Delimiter) bool {
	// After a pair, `+++a+++` has a sign left on each side: it stays in the text.
	return opener.Char == closer.Char && opener.Length >= 2 && closer.Length >= 2
}
func (p *underlineDelimiterProcessor) OnMatch(consumes int) ast.Node {
	return &Underline{}
}

// Inline parser
type underlineParser struct{}

func (s *underlineParser) Trigger() []byte { return []byte{'+'} }

func (s *underlineParser) Parse(parent ast.Node, block text.Reader, pc parser.Context) ast.Node {
	before := block.PrecendingCharacter()
	line, segment := block.PeekLine()
	node := parser.ScanDelimiter(line, before, 2, &underlineDelimiterProcessor{})
	if node == nil {
		return nil
	}
	node.Segment = segment.WithStop(segment.Start + node.OriginalLength)
	block.Advance(node.OriginalLength)
	pc.PushDelimiter(node)
	return node
}

// Renderer
type underlineRenderer struct{}

func (r *underlineRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(KindUnderline, r.render)
}

func (r *underlineRenderer) render(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		_, _ = w.WriteString("<u>")
	} else {
		_, _ = w.WriteString("</u>")
	}
	return ast.WalkContinue, nil
}

// Extension
type underlineExtension struct{}

func NewUnderlineExtension() goldmark.Extender { return &underlineExtension{} }

func (e *underlineExtension) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(
		parser.WithInlineParsers(
			util.Prioritized(&underlineParser{}, 51),
		),
	)
	m.Renderer().AddOptions(
		renderer.WithNodeRenderers(
			util.Prioritized(&underlineRenderer{}, 50),
		),
	)
}
