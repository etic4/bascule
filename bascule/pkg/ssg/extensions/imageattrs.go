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

var attrBlockRegex = regexp.MustCompile(`^\{([^}]+)\}`)
var attrPairRegex = regexp.MustCompile(`([\w-]+)="([^"]*)"`)

// imageAttrsTransformer parses {key="value" ...} after image nodes and stores attrs.
type imageAttrsTransformer struct{}

func (t *imageAttrsTransformer) Transform(doc *ast.Document, reader text.Reader, pc parser.Context) {
	src := reader.Source()
	ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering || node.Kind() != ast.KindImage {
			return ast.WalkContinue, nil
		}

		// Collect text from consecutive Text siblings after the image.
		// Inline parsers (e.g. highlight triggering on '=') can fragment
		// a single {key="value"} block into multiple Text nodes.
		type textPart struct {
			node   *ast.Text
			length int
		}
		var parts []textPart
		var fullContent string
		for next := node.NextSibling(); next != nil; next = next.NextSibling() {
			tn, ok := next.(*ast.Text)
			if !ok {
				break
			}
			content := tn.Value.Str(src)
			parts = append(parts, textPart{tn, len(content)})
			fullContent += content
			if strings.Contains(fullContent, "}") {
				break
			}
		}
		if fullContent == "" {
			return ast.WalkContinue, nil
		}

		match := attrBlockRegex.FindString(fullContent)
		if match == "" {
			return ast.WalkContinue, nil
		}

		// Parse key="value" pairs
		pairs := attrPairRegex.FindAllStringSubmatch(match, -1)
		for _, pair := range pairs {
			setAttribute(node, pair[1], pair[2])
		}

		// Remove consumed text nodes; adjust the last one if partially consumed
		consumed := len(match)
		parent := node.Parent()
		for _, p := range parts {
			hasLineBreak := p.node.SoftLineBreak() || p.node.HardLineBreak()
			if consumed > p.length || consumed == p.length && !hasLineBreak {
				parent.RemoveChild(p.node)
				consumed -= p.length
			} else if consumed > 0 {
				cutText(p.node, consumed, reader.Decoder())
				consumed = 0
			}
			if consumed <= 0 {
				break
			}
		}

		if align := imageAlign(node); align != "" && isAloneInParagraph(node) {
			setAttribute(parent, "style", "text-align: "+align)
		}
		return ast.WalkContinue, nil
	})
}

// imageAlign returns the alignment of an image, or "" if there is none.
func imageAlign(image ast.Node) string {
	switch align := attribute(image, "align"); align {
	case "left", "center", "right":
		return align
	}
	return ""
}

// isAloneInParagraph tells if a paragraph contains only this image: it is then
// the paragraph that is aligned. The ones of a tight list have no <p>.
func isAloneInParagraph(image ast.Node) bool {
	parent := image.Parent()
	return parent.Kind() == ast.KindParagraph && parent.ChildCount() == 1 && !html.IsInTightBlock(parent)
}

// renderImage renders images with style attributes from parsed attrs.
func renderImage(writer io.Writer, source []byte, node ast.Node, entering bool, rc renderer.Context) (ast.WalkStatus, error) {
	w := writer.(util.BufWriter)
	if !entering {
		return ast.WalkContinue, nil
	}
	img := node.(*ast.Image)

	// An image inside a text is aligned on a line of its own. A <p> would not be
	// valid there.
	align := imageAlign(img)
	if isAloneInParagraph(img) {
		align = ""
	}
	if align != "" {
		_, _ = w.WriteString(`<span style="display: block; text-align: ` + align + `">`)
	}

	_, _ = w.WriteString(`<img src="`)
	writeAddress(rc, img.Destination.Value(source))
	_, _ = w.WriteString(`"`)

	_, _ = w.WriteString(` alt="`)
	_, _ = html.ContextTextWriter(rc).Write(altText(img, source))
	_, _ = w.WriteString(`"`)

	if !img.Title.IsEmpty() {
		_, _ = w.WriteString(` title="`)
		_, _ = img.Title.WriteTo(html.ContextTextWriter(rc), source)
		_, _ = w.WriteString(`"`)
	}

	// Build style from custom attributes (sanitized)
	var styleParts []string
	if s := SanitizeCSSLength(attribute(img, "width")); s != "" {
		styleParts = append(styleParts, "width: "+s)
	}
	if s := SanitizeCSSValue(attribute(img, "filter")); s != "" {
		styleParts = append(styleParts, "filter: "+s)
	}
	if s := SanitizeCSSValue(attribute(img, "transform")); s != "" {
		styleParts = append(styleParts, "transform: "+s)
	}
	if len(styleParts) > 0 {
		_, _ = w.WriteString(` style="`)
		_, _ = w.WriteString(strings.Join(styleParts, "; "))
		_, _ = w.WriteString(`"`)
	}

	_, _ = w.WriteString(" />")

	if align != "" {
		_, _ = w.WriteString("</span>")
	}

	return ast.WalkSkipChildren, nil
}

// NewImageAttrsExtension creates the extension that parses
// {width="..." filter="..." transform="..."} after images and renders them as style attributes.
func NewImageAttrsExtension() Extension {
	return Extension{
		parser: []parser.Option{
			parser.WithASTTransformers(util.Prioritized[parser.ASTTransformer](&imageAttrsTransformer{}, 100)),
		},
		html: []html.Option{
			html.WithNodeRenderer(ast.KindImage, html.NodeRendererFunc(renderImage)),
		},
	}
}
