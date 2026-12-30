package extensions

import (
	"io"
	"regexp"
	"strings"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer"
	"github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/text"
	"github.com/yuin/goldmark/v2/util"
)

// FencedDiv AST node represents a :::name block.
var KindFencedDiv = ast.NewNodeKind("FencedDiv")

type FencedDiv struct {
	ast.BaseBlock
	Name  string
	Attrs map[string]string // key=value pairs (e.g. bg=#f0f4f8)

	Closed bool // false if the closing ::: is missing
}

func (n *FencedDiv) Kind() ast.NodeKind { return KindFencedDiv }
func (n *FencedDiv) Dump([]byte) *ast.NodeDump {
	return ast.NewNodeDump(n, map[string]any{"Name": n.Name})
}

// Parser

type fencedDivParser struct{}

// NewFencedDivParser returns a goldmark BlockParser for :::name blocks.
func NewFencedDivParser() parser.BlockParser {
	return &fencedDivParser{}
}

func (p *fencedDivParser) Trigger() []byte {
	return []byte{':'}
}

func (p *fencedDivParser) Open(parent ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	line, _ := reader.PeekLine()
	trimmed := strings.TrimSpace(string(line))
	if !strings.HasPrefix(trimmed, ":::") {
		return nil, parser.NoChildren
	}
	rest := strings.TrimSpace(trimmed[3:])
	if rest == "" {
		return nil, parser.NoChildren
	}
	// Paren-aware tokenizer: `bg=rgb(r, g, b)` stays a single value even with spaces.
	name, attrs := parseContainerHeader(rest)
	advanceToLineEnd(reader, line)
	n := &FencedDiv{Name: name, Attrs: attrs}
	n.Init(n)
	return n, parser.HasChildren
}

func (p *fencedDivParser) Continue(node ast.Node, reader text.Reader, pc parser.Context) parser.State {
	line, _ := reader.PeekLine()
	trimmed := strings.TrimSpace(string(line))
	if trimmed == ":::" {
		node.(*FencedDiv).Closed = true
		advanceToLineEnd(reader, line)
		return parser.Close
	}
	return parser.Continue | parser.HasChildren
}

func (p *fencedDivParser) Close(node ast.Node, reader text.Reader, pc parser.Context) {
	// nothing to do
}

func (p *fencedDivParser) CanInterruptParagraph() bool { return true }
func (p *fencedDivParser) CanAcceptIndentedLine() bool { return false }

// Renderer

type fencedDivRenderer struct {
	StyleMap map[string]string // name -> CSS class
}

func (r *fencedDivRenderer) renderFencedDiv(writer io.Writer, source []byte, node ast.Node, entering bool, rc renderer.Context) (ast.WalkStatus, error) {
	w := writer.(util.BufWriter)
	fd := node.(*FencedDiv)
	if entering {
		// Callout: render with inline styles from attrs
		if fd.Name == "callout" {
			r.renderCallout(w, fd)
		} else {
			class := fd.Name // fallback: use name as class
			if r.StyleMap != nil {
				if c, ok := r.StyleMap[fd.Name]; ok {
					class = c
				}
			}
			if class != "" {
				_, _ = w.WriteString(`<div class="`)
				_, _ = w.Write(util.EscapeHTML([]byte(class)))
				_, _ = w.WriteString(`">`)
			} else {
				_, _ = w.WriteString("<div>")
			}
		}
		_, _ = w.WriteString("\n")
	} else {
		_, _ = w.WriteString("</div>\n")
	}
	return ast.WalkContinue, nil
}

// sanitizeBgImagePath validates a background image path.
// Only allows paths starting with /medias/ and containing safe characters.
var bgImagePathRe = regexp.MustCompile(`^/medias/[\w.\-/]+$`)

// calloutGradient converts the compact format "direction,color1,color2" to CSS.
// It returns "" if it is invalid.
func calloutGradient(value string) string {
	// Paren-aware split to preserve rgb(r, g, b) with internal commas.
	parts := splitRespectingParens(value, ',')
	if len(parts) != 3 {
		return ""
	}
	dir := strings.ReplaceAll(strings.TrimSpace(parts[0]), "-", " ")
	c1 := NormalizeCSSColor(strings.TrimSpace(parts[1]))
	c2 := NormalizeCSSColor(strings.TrimSpace(parts[2]))
	if c1 == "" || c2 == "" {
		return ""
	}
	return "linear-gradient(" + dir + ", " + c1 + ", " + c2 + ")"
}

// CalloutAttrs are the attributes of a callout. Each function tells if a value
// is valid; the others are ignored by the renderer.
var CalloutAttrs = map[string]func(value string) bool{
	"bg":       isColor,
	"text":     isColor,
	"border":   isColor,
	"gradient": func(v string) bool { return calloutGradient(v) != "" },
	"bgimage":  bgImagePathRe.MatchString,
}

func isColor(v string) bool { return NormalizeCSSColor(v) != "" }

func (r *fencedDivRenderer) renderCallout(w util.BufWriter, fd *FencedDiv) {
	var styles []string
	// NormalizeCSSColor accepte hex + rgb/rgba + named et renvoie toujours #rrggbb
	// (ou "" si invalide). Les rgb() legacy se soignent donc au rendu.
	if v := NormalizeCSSColor(fd.Attrs["bg"]); v != "" {
		styles = append(styles, "background-color: "+v)
	}
	textColor := NormalizeCSSColor(fd.Attrs["text"])
	if textColor != "" {
		styles = append(styles, "color: "+textColor)
	}
	if v := NormalizeCSSColor(fd.Attrs["border"]); v != "" {
		styles = append(styles, "border-left: 3px solid "+v)
	}
	// Background image and gradient
	var bgImages []string
	if g := calloutGradient(fd.Attrs["gradient"]); g != "" {
		bgImages = append(bgImages, g)
	}
	if v := fd.Attrs["bgimage"]; bgImagePathRe.MatchString(v) {
		bgImages = append(bgImages, "url("+v+")")
		styles = append(styles, "background-size: cover")
		styles = append(styles, "background-position: center")
	}
	if len(bgImages) > 0 {
		styles = append(styles, "background-image: "+strings.Join(bgImages, ", "))
	}
	styles = append(styles, "padding: 1em")
	_, _ = w.WriteString(`<div class="callout" style="`)
	_, _ = w.WriteString(strings.Join(styles, "; "))
	_, _ = w.WriteString(`">`)
	if textColor != "" {
		_, _ = w.WriteString(`<style>.callout p,.callout li,.callout h1,.callout h2,.callout h3{color:inherit}</style>`)
	}
}

// NewFencedDivExtension creates the extension for :::name blocks.
// styleMap maps their names (e.g. "highlight") to CSS classes (e.g. "bloc-highlight").
func NewFencedDivExtension(styleMap map[string]string) Extension {
	return Extension{
		parser: []parser.Option{
			parser.WithBlockParsers(util.Prioritized(NewFencedDivParser(), 50)),
		},
		html: []html.Option{
			html.WithNodeRenderer(KindFencedDiv, html.NodeRendererFunc((&fencedDivRenderer{styleMap}).renderFencedDiv)),
		},
	}
}
