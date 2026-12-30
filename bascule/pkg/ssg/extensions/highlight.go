package extensions

import (
	"regexp"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Highlight AST node (inline, wraps content).
var KindHighlight = ast.NewNodeKind("Highlight")

type Highlight struct {
	ast.BaseInline
	Color string // e.g. "#fef08a", empty = default
}

func (n *Highlight) Kind() ast.NodeKind { return KindHighlight }
func (n *Highlight) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"Color": n.Color}, nil)
}

const defaultHighlightColor = "#fef08a"

// Delimiter processor for == pairs.
type highlightDelimiterProcessor struct{}

func (p *highlightDelimiterProcessor) IsDelimiter(b byte) bool { return b == '=' }
func (p *highlightDelimiterProcessor) CanOpenCloser(opener, closer *parser.Delimiter) bool {
	// After a pair, `===a===` has a sign left on each side: it stays in the text.
	return opener.Char == closer.Char && opener.Length >= 2 && closer.Length >= 2
}
func (p *highlightDelimiterProcessor) OnMatch(consumes int) ast.Node {
	return &Highlight{Color: defaultHighlightColor}
}

// Inline parser
type highlightParser struct{}

func (s *highlightParser) Trigger() []byte { return []byte{'='} }

func (s *highlightParser) Parse(parent ast.Node, block text.Reader, pc parser.Context) ast.Node {
	before := block.PrecendingCharacter()
	line, segment := block.PeekLine()
	node := parser.ScanDelimiter(line, before, 2, &highlightDelimiterProcessor{})
	if node == nil {
		return nil
	}
	node.Segment = segment.WithStop(segment.Start + node.OriginalLength)
	block.Advance(node.OriginalLength)
	pc.PushDelimiter(node)
	return node
}

// AST transformer: read optional color attribute `{#hex}` or `{rgb(...)}` /
// `{rgba(...)}` after the closing == and set Color on Highlight node.
// Non-hex forms are normalized to `#rrggbb` via NormalizeCSSColor ; invalid
// values are ignored and leave the default highlight color.
var colorAttrRe = regexp.MustCompile(`^\{(#[0-9a-fA-F]{3,8}|rgba?\([^)]+\))\}`)

type highlightColorTransformer struct{}

func (t *highlightColorTransformer) Transform(doc *ast.Document, reader text.Reader, pc parser.Context) {
	src := reader.Source()

	// Pass 1 — standard consumption: `==X=={rgb|#hex}` where the attribute is
	// the immediate text sibling of the Highlight.
	ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering || node.Kind() != KindHighlight {
			return ast.WalkContinue, nil
		}
		hl := node.(*Highlight)
		next := node.NextSibling()
		if next == nil || next.Kind() != ast.KindText {
			return ast.WalkContinue, nil
		}
		textNode := next.(*ast.Text)
		seg := textNode.Segment
		content := string(src[seg.Start:seg.Stop])
		m := colorAttrRe.FindStringSubmatch(content)
		if m == nil {
			return ast.WalkContinue, nil
		}
		if hex := NormalizeCSSColor(m[1]); hex != "" {
			hl.Color = hex
		}
		remaining := content[len(m[0]):]
		if remaining == "" && !textNode.SoftLineBreak() && !textNode.HardLineBreak() {
			next.Parent().RemoveChild(next.Parent(), next)
		} else {
			textNode.Segment = text.NewSegment(seg.Start+len(m[0]), seg.Stop)
		}
		return ast.WalkContinue, nil
	})

	// Pass 2 — legacy cleanup: a malformed input like
	//   `==A=={rgb}**==B=={rgb}**==C==`
	// can produce an AST where `{rgb(...)}` ends up as the *first text
	// descendant* of a nested Highlight instead of its sibling. Strip any
	// such prefix to avoid it leaking as visible text. We don't reassign the
	// color — the enclosing Highlight already has whatever color the writer
	// intended.
	ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering || node.Kind() != KindHighlight {
			return ast.WalkContinue, nil
		}
		textNode := findFirstTextDescendant(node)
		if textNode == nil {
			return ast.WalkContinue, nil
		}
		seg := textNode.Segment
		content := string(src[seg.Start:seg.Stop])
		m := colorAttrRe.FindStringSubmatch(content)
		if m == nil {
			return ast.WalkContinue, nil
		}
		textNode.Segment = text.NewSegment(seg.Start+len(m[0]), seg.Stop)
		return ast.WalkContinue, nil
	})
}

// findFirstTextDescendant returns the first *ast.Text descendant of n in
// document order, or nil if none.
func findFirstTextDescendant(n ast.Node) *ast.Text {
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		if c.Kind() == ast.KindText {
			return c.(*ast.Text)
		}
		if inner := findFirstTextDescendant(c); inner != nil {
			return inner
		}
	}
	return nil
}

// Renderer
type highlightRenderer struct{}

func (r *highlightRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(KindHighlight, r.render)
}

func (r *highlightRenderer) render(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	hl := node.(*Highlight)
	if entering {
		// Defense-in-depth : la valeur stockée est déjà normalisée (#rrggbb) mais
		// on repasse par NormalizeCSSColor pour absorber d'éventuels hex legacy,
		// named colors, ou valeurs cassées.
		color := NormalizeCSSColor(hl.Color)
		if color == "" {
			color = defaultHighlightColor
		}
		_, _ = w.WriteString(`<mark style="background-color: `)
		_, _ = w.WriteString(color)
		_, _ = w.WriteString(`">`)
	} else {
		_, _ = w.WriteString("</mark>")
	}
	return ast.WalkContinue, nil
}

// Extension
type highlightExtension struct{}

func NewHighlightExtension() goldmark.Extender { return &highlightExtension{} }

func (e *highlightExtension) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(
		parser.WithInlineParsers(
			util.Prioritized(&highlightParser{}, 50),
		),
		parser.WithASTTransformers(
			util.Prioritized(&highlightColorTransformer{}, 101),
		),
	)
	m.Renderer().AddOptions(
		renderer.WithNodeRenderers(
			util.Prioritized(&highlightRenderer{}, 50),
		),
	)
}
