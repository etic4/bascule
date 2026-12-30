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

	last text.Segment // content before a closing tag that does not start its line
	rest text.Segment // text after the closing tag
}

func (n *TextAlign) isHeading() bool { return n.Tag[0] == 'h' }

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
		node.rest = seg.WithStart(seg.Start + contentEnd + len(closeTag))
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

	line, lineSeg := reader.PeekLine()
	seg := lineSeg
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
		if !ta.inline {
			ta.last = seg.WithStop(seg.Start + closeIdx)
		}
		ta.rest = lineSeg.WithStart(lineSeg.Start + closeIdx + len("</"+ta.Tag+">"))
		advanceToLineEnd(reader, line)
		return parser.Close
	}
	if ta.inline {
		return parser.Continue | parser.NoChildren
	}

	return parser.Continue | parser.HasChildren
}

func trimSegment(s text.Segment, source []byte) text.Segment {
	s = s.TrimLeftSpace(source)
	return s.TrimRightSpace(source)
}

// Close adds what shares a line with the closing tag.
func (p *textAlignParser) Close(node ast.Node, reader text.Reader, pc parser.Context) {
	ta := node.(*TextAlign)
	source := reader.Source()

	if last := trimSegment(ta.last, source); !last.IsEmpty() {
		paragraph, ok := ta.LastChild().(*ast.Paragraph)
		if ok {
			// Its last line has lost its line feed.
			i := paragraph.Lines().Len() - 1
			previous := paragraph.Lines().At(i)
			end := previous.Stop + bytes.IndexByte(source[previous.Stop:], '\n') + 1
			if ok = bytes.IndexByte(source[end:last.Start], '\n') < 0; ok { // no blank line
				paragraph.Lines().Set(i, previous.WithStop(end))
			}
		}
		if !ok {
			paragraph = ast.NewParagraph()
			ta.AppendChild(ta, paragraph)
		}
		paragraph.Lines().Append(last)
	}

	if rest := trimSegment(ta.rest, source); !rest.IsEmpty() {
		paragraph := ast.NewParagraph()
		paragraph.Lines().Append(rest)
		ta.Parent().InsertAfter(ta.Parent(), ta, paragraph)
	}
}

func (p *textAlignParser) CanInterruptParagraph() bool { return true }
func (p *textAlignParser) CanAcceptIndentedLine() bool { return false }

// textAlignTransformer unwraps auto-generated Paragraph nodes inside TextAlign blocks.
// Goldmark wraps inline content in <p> tags by default, which produces invalid HTML
// like <h2><p>...</p></h2> or <p><p>...</p></p>. A <p> cannot contain several
// blocks: it becomes a <div>.
type textAlignTransformer struct{}

func (t *textAlignTransformer) Transform(doc *ast.Document, reader text.Reader, pc parser.Context) {
	ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering || node.Kind() != KindTextAlign {
			return ast.WalkContinue, nil
		}
		ta := node.(*TextAlign)
		first := ta.FirstChild()
		if first == nil || first.Type() == ast.TypeInline {
			return ast.WalkContinue, nil
		}
		if !ta.isHeading() && (ta.ChildCount() > 1 || first.Kind() != ast.KindParagraph) {
			ta.Tag = "div"
			return ast.WalkContinue, nil
		}
		for child := first; child != nil; {
			next := child.NextSibling()
			if child.Kind() == ast.KindParagraph {
				if child != first {
					lineBreak := ast.NewText()
					lineBreak.SetHardLineBreak(true)
					node.InsertBefore(node, child, lineBreak)
				}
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
		if id, ok := ta.AttributeString("id"); ok {
			_, _ = w.WriteString(` id="`)
			_, _ = w.Write(util.EscapeHTML(id.([]byte)))
			_, _ = w.WriteString(`"`)
		}
		_, _ = w.WriteString(` style="text-align: `)
		_, _ = w.WriteString(ta.Align)
		_, _ = w.WriteString(`">`)
		if ta.Tag == "div" {
			_, _ = w.WriteString("\n")
		}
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
