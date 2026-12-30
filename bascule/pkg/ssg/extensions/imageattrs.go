package extensions

import (
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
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
			node    ast.Node
			segment text.Segment
		}
		var parts []textPart
		var fullContent string
		for next := node.NextSibling(); next != nil; next = next.NextSibling() {
			tn, ok := next.(*ast.Text)
			if !ok {
				break
			}
			seg := tn.Segment
			parts = append(parts, textPart{next, seg})
			fullContent += string(src[seg.Start:seg.Stop])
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
			node.SetAttribute([]byte(pair[1]), []byte(pair[2]))
		}

		// Remove consumed text nodes; adjust the last one if partially consumed
		consumed := len(match)
		parent := node.Parent()
		for _, p := range parts {
			partLen := p.segment.Stop - p.segment.Start
			t := p.node.(*ast.Text)
			if consumed == partLen && (t.SoftLineBreak() || t.HardLineBreak()) {
				t.Segment = t.Segment.WithStart(t.Segment.Stop) // keep the line break
				consumed = 0
			} else if consumed >= partLen {
				parent.RemoveChild(parent, p.node)
				consumed -= partLen
			} else if consumed > 0 {
				t.Segment = text.NewSegment(p.segment.Start+consumed, p.segment.Stop)
				consumed = 0
			}
			if consumed <= 0 {
				break
			}
		}

		if align := imageAlign(node); align != "" && isAloneInParagraph(node) {
			parent.SetAttributeString("style", []byte("text-align: "+align))
		}
		return ast.WalkContinue, nil
	})
}

// imageAlign returns the alignment of an image, or "" if there is none.
func imageAlign(image ast.Node) string {
	if v, ok := image.AttributeString("align"); ok {
		switch align := string(v.([]byte)); align {
		case "left", "center", "right":
			return align
		}
	}
	return ""
}

// isAloneInParagraph tells if a paragraph contains only this image: it is then
// the paragraph that is aligned.
func isAloneInParagraph(image ast.Node) bool {
	return image.Parent().Kind() == ast.KindParagraph && image.Parent().ChildCount() == 1
}

// imageAttrsRenderer renders images with style attributes from parsed attrs.
type imageAttrsRenderer struct{}

func (r *imageAttrsRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindImage, r.renderImage)
}

func (r *imageAttrsRenderer) renderImage(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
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
	writeAddress(w, ResolveAddress(img.Destination))
	_, _ = w.WriteString(`"`)

	_, _ = w.WriteString(` alt="`)
	_, _ = w.Write(util.EscapeHTML(altText(img, source)))
	_, _ = w.WriteString(`"`)

	if img.Title != nil {
		_, _ = w.WriteString(` title="`)
		writeText(w, img.Title)
		_, _ = w.WriteString(`"`)
	}

	// Build style from custom attributes (sanitized)
	var styleParts []string
	if v, ok := img.AttributeString("width"); ok {
		if s := SanitizeCSSLength(string(v.([]byte))); s != "" {
			styleParts = append(styleParts, "width: "+s)
		}
	}
	if v, ok := img.AttributeString("filter"); ok {
		if s := SanitizeCSSValue(string(v.([]byte))); s != "" {
			styleParts = append(styleParts, "filter: "+s)
		}
	}
	if v, ok := img.AttributeString("transform"); ok {
		if s := SanitizeCSSValue(string(v.([]byte))); s != "" {
			styleParts = append(styleParts, "transform: "+s)
		}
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

type imageAttrsExtension struct{}

// NewImageAttrsExtension creates a goldmark extension that parses
// {width="..." filter="..." transform="..."} after images and renders them as style attributes.
func NewImageAttrsExtension() goldmark.Extender {
	return &imageAttrsExtension{}
}

func (e *imageAttrsExtension) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(
		parser.WithASTTransformers(
			util.Prioritized(&imageAttrsTransformer{}, 100),
		),
	)
	m.Renderer().AddOptions(
		renderer.WithNodeRenderers(
			util.Prioritized(&imageAttrsRenderer{}, 50),
		),
	)
}
