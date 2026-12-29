package extensions

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// TextAlign AST node represents a block with text-align style (p or h1-h6).
var KindTextAlign = ast.NewNodeKind("TextAlign")

type TextAlign struct {
	ast.BaseBlock
	Tag      string // "p" or "h1"-"h6"
	Align    string // "center", "right", "left"
	complete bool   // true when the closing tag was on the same line as the opening tag
	inline   bool   // true when the content starts right after the opening tag
}

func (n *TextAlign) Kind() ast.NodeKind { return KindTextAlign }
func (n *TextAlign) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"Tag": n.Tag, "Align": n.Align}, nil)
}

// Regex for the opening tag.
var textAlignOpenRe = regexp.MustCompile(
	`^<(p|h[1-6])\s+style="text-align:\s*(center|right|left)"\s*>`,
)

// Max lines to scan ahead for the closing tag.
// Prevents capturing a distant unrelated closing tag.
const maxTextAlignLines = 50

// Parser — block parser that recognizes aligned p/h HTML blocks.
//
// Architecture: follows the same pattern as FencedDiv.
// Supports three formats:
//   - Single-line: <tag style="text-align: ...">content</tag>
//     Content is added as Lines() for goldmark to inline-parse.
//   - Line breaks: <tag style="text-align: ...">line\⏎line</tag>
//     Same, with one entry in Lines() per line, added by Continue().
//   - Multi-line:  <tag style="text-align: ...">\ncontent\n</tag>
//     Content is fed via Continue() + HasChildren (like FencedDiv).
type textAlignParser struct{}

func NewTextAlignParser() parser.BlockParser { return &textAlignParser{} }

func (p *textAlignParser) Trigger() []byte { return []byte{'<'} }

func (p *textAlignParser) Open(parent ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	line, seg := reader.PeekLine()
	s := string(line)

	loc := textAlignOpenRe.FindStringSubmatchIndex(s)
	if loc == nil {
		return nil, parser.NoChildren
	}
	tag := s[loc[2]:loc[3]]
	align := s[loc[4]:loc[5]]
	closeTag := "</" + tag + ">"

	// Single-line: closing tag on the same line as the opening tag.
	// ProseMirror serializes aligned blocks this way.
	afterOpen := s[loc[1]:]
	if closeIdx := strings.Index(afterOpen, closeTag); closeIdx >= 0 {
		node := &TextAlign{Tag: tag, Align: align, complete: true}
		contentStart := loc[1]
		contentEnd := loc[1] + closeIdx
		if contentEnd > contentStart {
			node.Lines().Append(text.NewSegment(seg.Start+contentStart, seg.Start+contentEnd))
		}
		advanceToLineEnd(reader, line)
		return node, parser.NoChildren
	}

	// Multi-line: verify closing tag exists within maxTextAlignLines.
	src := reader.Source()
	rest := src[seg.Start+len(line):]
	found := false
	linesScanned := 0
	for len(rest) > 0 && linesScanned < maxTextAlignLines {
		nlIdx := bytes.IndexByte(rest, '\n')
		var curLine []byte
		if nlIdx < 0 {
			curLine = rest
			rest = nil
		} else {
			curLine = rest[:nlIdx+1]
			rest = rest[nlIdx+1:]
		}
		if bytes.Contains(curLine, []byte(closeTag)) {
			found = true
			break
		}
		linesScanned++
	}
	if !found {
		return nil, parser.NoChildren
	}

	node := &TextAlign{Tag: tag, Align: align}
	if strings.TrimSpace(afterOpen) != "" {
		node.inline = true
		node.Lines().Append(seg.WithStart(seg.Start + loc[1]))
		advanceToLineEnd(reader, line)
		return node, parser.NoChildren
	}
	advanceToLineEnd(reader, line)
	return node, parser.HasChildren
}

// advanceToLineEnd consumes a line but not its line feed: goldmark moves to the
// next line by itself, and would otherwise skip one.
func advanceToLineEnd(reader text.Reader, line []byte) {
	reader.Advance(len(bytes.TrimSuffix(line, []byte("\n"))))
}

func (p *textAlignParser) Continue(node ast.Node, reader text.Reader, pc parser.Context) parser.State {
	ta := node.(*TextAlign)

	// Single-line: block was fully parsed in Open, close immediately.
	if ta.complete {
		return parser.Close
	}

	line, seg := reader.PeekLine()
	closeIdx := bytes.Index(line, []byte("</"+ta.Tag+">"))

	if ta.inline {
		if closeIdx >= 0 {
			seg = seg.WithStop(seg.Start + closeIdx)
		}
		if seg = seg.TrimLeftSpace(reader.Source()); !seg.IsEmpty() {
			ta.Lines().Append(seg)
		}
	}
	if closeIdx >= 0 {
		advanceToLineEnd(reader, line)
		return parser.Close
	}
	if ta.inline {
		return parser.Continue | parser.NoChildren
	}

	return parser.Continue | parser.HasChildren
}

func (p *textAlignParser) Close(node ast.Node, reader text.Reader, pc parser.Context) {}
func (p *textAlignParser) CanInterruptParagraph() bool                                 { return true }
func (p *textAlignParser) CanAcceptIndentedLine() bool                                 { return false }

// textAlignTransformer unwraps auto-generated Paragraph nodes inside TextAlign blocks.
// Goldmark wraps inline content in <p> tags by default, which produces invalid HTML
// like <h2><p>...</p></h2> or <p><p>...</p></p>.
type textAlignTransformer struct{}

func (t *textAlignTransformer) Transform(doc *ast.Document, reader text.Reader, pc parser.Context) {
	ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering || node.Kind() != KindTextAlign {
			return ast.WalkContinue, nil
		}
		for child := node.FirstChild(); child != nil; {
			next := child.NextSibling()
			if child.Kind() == ast.KindParagraph {
				for gc := child.FirstChild(); gc != nil; {
					gcNext := gc.NextSibling()
					node.InsertBefore(node, child, gc)
					gc = gcNext
				}
				node.RemoveChild(node, child)
			}
			child = next
		}
		return ast.WalkContinue, nil
	})
}

// Renderer
type textAlignRenderer struct{}

func (r *textAlignRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(KindTextAlign, r.render)
}

func (r *textAlignRenderer) render(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	ta := node.(*TextAlign)
	if entering {
		_, _ = w.WriteString("<")
		_, _ = w.WriteString(ta.Tag)
		_, _ = w.WriteString(` style="text-align: `)
		_, _ = w.WriteString(ta.Align)
		_, _ = w.WriteString(`">`)
	} else {
		_, _ = w.WriteString("</")
		_, _ = w.WriteString(ta.Tag)
		_, _ = w.WriteString(">\n")
	}
	return ast.WalkContinue, nil
}

// Extension
type textAlignExtension struct{}

func NewTextAlignExtension() goldmark.Extender { return &textAlignExtension{} }

func (e *textAlignExtension) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(
		parser.WithBlockParsers(
			util.Prioritized(NewTextAlignParser(), 49),
		),
		parser.WithASTTransformers(
			util.Prioritized(&textAlignTransformer{}, 99),
		),
	)
	m.Renderer().AddOptions(
		renderer.WithNodeRenderers(
			util.Prioritized(&textAlignRenderer{}, 50),
		),
	)
}
