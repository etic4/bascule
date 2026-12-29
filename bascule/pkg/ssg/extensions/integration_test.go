package extensions

import (
	"bytes"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/parser"
)

// allExtensions creates a goldmark instance with all Bascule extensions active,
// reproducing the real pipeline from content.go (newMarkdown).
func renderWithFrenchIDs(md goldmark.Markdown, source string) string {
	ctx := parser.NewContext(parser.WithIDs(NewFrenchIDs()))
	var buf bytes.Buffer
	if err := md.Convert([]byte(source), &buf, parser.WithContext(ctx)); err != nil {
		return source
	}
	return buf.String()
}

func allExtensions() goldmark.Markdown {
	_, internalLinkExt := NewInternalLinkExtension(map[string]bool{
		"page-test": true,
	})
	return goldmark.New(
		goldmark.WithExtensions(
			NewImageAttrsExtension(),
			NewFencedDivExtension(map[string]string{"highlight": "bloc-highlight"}),
			NewHighlightExtension(),
			NewUnderlineExtension(),
			NewTextAlignExtension(),
			internalLinkExt,
			NewExternalLinkExtension(),
		),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	)
}

func TestIntegrationTextAlignWithInlineMarkdown(t *testing.T) {
	md := allExtensions()

	tests := []struct {
		name     string
		input    string
		contains []string
		excludes []string
	}{
		// --- Single-line format (ProseMirror default output) ---
		{
			name:  "single-line + bold/italic",
			input: "<p style=\"text-align: center\">**gras** et *italique*</p>\n",
			contains: []string{
				`<strong>gras</strong>`,
				`<em>italique</em>`,
				`text-align: center`,
			},
			excludes: []string{"**gras**", "*italique*"},
		},
		{
			name:  "single-line + image with attrs",
			input: "<h2 style=\"text-align: center\">![photo](/img/test.jpg){width=\"300px\"}</h2>\n",
			contains: []string{
				`<img src="/img/test.jpg"`,
				`width: 300px`,
				`text-align: center`,
			},
			excludes: []string{"![photo]", `{width=`},
		},
		{
			name:  "single-line + image with filter attrs (original bug report)",
			input: "<p style=\"text-align: center\">![sketch](/medias/sketch.jpeg){width=\"639px\" filter=\"brightness(0.99) contrast(1) saturate(1)\"}</p>\n",
			contains: []string{
				`<img src="/medias/sketch.jpeg"`,
				`width: 639px`,
				`filter: brightness(0.99) contrast(1) saturate(1)`,
				`text-align: center`,
			},
			excludes: []string{"![sketch]", `{width=`, `&quot;`},
		},
		{
			name:  "single-line + link",
			input: "<p style=\"text-align: center\">[lien](https://example.com)</p>\n",
			contains: []string{
				`<a href="https://example.com"`,
				`lien</a>`,
				`text-align: center`,
			},
			excludes: []string{"[lien]"},
		},
		{
			name:  "single-line + highlight",
			input: "<p style=\"text-align: center\">du texte ==surligné==</p>\n",
			contains: []string{
				`<mark style="background-color:`,
				`surligné</mark>`,
				`text-align: center`,
			},
			excludes: []string{"==surligné=="},
		},
		{
			name:  "single-line + underline",
			input: "<p style=\"text-align: center\">du texte ++souligné++</p>\n",
			contains: []string{
				`<u>souligné</u>`,
				`text-align: center`,
			},
			excludes: []string{"++souligné++"},
		},
		// --- Multi-line format ---
		{
			name:  "multi-line + bold/italic",
			input: "<p style=\"text-align: center\">\n**gras** et *italique*\n</p>\n",
			contains: []string{
				`<strong>gras</strong>`,
				`<em>italique</em>`,
				`text-align: center`,
			},
			excludes: []string{"**gras**", "*italique*"},
		},
		{
			name:  "multi-line + image with attrs",
			input: "<h2 style=\"text-align: center\">\n![photo](/img/test.jpg){width=\"300px\"}\n</h2>\n",
			contains: []string{
				`<img src="/img/test.jpg"`,
				`width: 300px`,
				`text-align: center`,
			},
			excludes: []string{"![photo]", `{width=`},
		},
		{
			name:  "multi-line + external link gets target blank",
			input: "<p style=\"text-align: center\">\n[ext](https://example.com)\n</p>\n",
			contains: []string{
				`target="_blank"`,
				`rel="noopener"`,
			},
		},
		{
			name:  "multi-line + internal link",
			input: "<p style=\"text-align: center\">\n[page](@/page-test)\n</p>\n",
			contains: []string{
				`<a href="/page-test/"`,
			},
			excludes: []string{"@/page-test"},
		},
		{
			name:  "multi-line + markdown",
			input: "<p style=\"text-align: center\">\n**gras** et [lien](https://x.com)\n</p>\n",
			contains: []string{
				`<strong>gras</strong>`,
				`<a href="https://x.com"`,
				`text-align: center`,
			},
			excludes: []string{"**gras**", "[lien]"},
		},
		{
			name:  "multi-line h1 with bold",
			input: "<h1 style=\"text-align: right\">\n**titre important**\n</h1>\n",
			contains: []string{
				`<strong>titre important</strong>`,
				`text-align: right`,
				`<h1`,
				`</h1>`,
			},
			excludes: []string{"**titre"},
		},
		// --- Content after TextAlign block ---
		{
			name:  "single-line then normal paragraph with bold",
			input: "<p style=\"text-align: center\">centré</p>\n\nParagraphe **normal**\n",
			contains: []string{
				`text-align: center`,
				`centré`,
				`<strong>normal</strong>`,
			},
		},
		{
			name:  "multi-line then normal paragraph with bold",
			input: "<p style=\"text-align: center\">\ncentré\n</p>\n\nParagraphe **normal**\n",
			contains: []string{
				`text-align: center`,
				`centré`,
				`<strong>normal</strong>`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := md.Convert([]byte(tt.input), &buf); err != nil {
				t.Fatalf("convert error: %v", err)
			}
			output := buf.String()
			for _, want := range tt.contains {
				if !strings.Contains(output, want) {
					t.Errorf("output missing %q\ngot: %s", want, output)
				}
			}
			for _, reject := range tt.excludes {
				if strings.Contains(output, reject) {
					t.Errorf("output should not contain %q\ngot: %s", reject, output)
				}
			}
		})
	}
}

func TestIntegrationFencedDivWithTextAlign(t *testing.T) {
	md := allExtensions()

	input := ":::highlight\n<p style=\"text-align: center\">\n**centré gras**\n</p>\n:::\n"
	var buf bytes.Buffer
	if err := md.Convert([]byte(input), &buf); err != nil {
		t.Fatalf("convert error: %v", err)
	}
	output := buf.String()

	wants := []string{
		`class="bloc-highlight"`,
		`text-align: center`,
		`<strong>centré gras</strong>`,
	}
	for _, w := range wants {
		if !strings.Contains(output, w) {
			t.Errorf("output missing %q\ngot: %s", w, output)
		}
	}
}

func TestIntegrationConsecutiveSameTypeBlocks(t *testing.T) {
	md := allExtensions()

	// Two <p> blocks with text-align — the </p> of the first must NOT
	// capture the content of the second.
	input := "<p style=\"text-align: center\">Premier</p>\n\n<p style=\"text-align: right\">Second</p>\n"
	var buf bytes.Buffer
	if err := md.Convert([]byte(input), &buf); err != nil {
		t.Fatalf("convert error: %v", err)
	}
	output := buf.String()

	wants := []string{
		`<p style="text-align: center">Premier</p>`,
		`<p style="text-align: right">Second</p>`,
	}
	for _, w := range wants {
		if !strings.Contains(output, w) {
			t.Errorf("output missing %q\ngot: %s", w, output)
		}
	}
}

func TestIntegrationConsecutiveMultilineBlocks(t *testing.T) {
	md := allExtensions()

	input := "<p style=\"text-align: center\">\nPremier\n</p>\n\n<p style=\"text-align: right\">\nSecond\n</p>\n"
	var buf bytes.Buffer
	if err := md.Convert([]byte(input), &buf); err != nil {
		t.Fatalf("convert error: %v", err)
	}
	output := buf.String()

	wants := []string{
		`<p style="text-align: center">Premier</p>`,
		`<p style="text-align: right">Second</p>`,
	}
	for _, w := range wants {
		if !strings.Contains(output, w) {
			t.Errorf("output missing %q\ngot: %s", w, output)
		}
	}
}

func TestIntegrationHeadingIDs(t *testing.T) {
	md := allExtensions()

	source := "## Déploiement\n\n## À propos\n\n## Déploiement\n"
	output := renderWithFrenchIDs(md, source)

	wants := []string{
		`<h2 id="deploiement">Déploiement</h2>`,
		`<h2 id="a-propos">À propos</h2>`,
		`<h2 id="deploiement-1">Déploiement</h2>`,
	}
	for _, w := range wants {
		if !strings.Contains(output, w) {
			t.Errorf("output missing %q\ngot: %s", w, output)
		}
	}
}

func TestIntegrationHeadingIDsWithAnchorLink(t *testing.T) {
	md := allExtensions()

	source := "## Introduction\n\nVoir la [section](#introduction).\n"
	output := renderWithFrenchIDs(md, source)

	if !strings.Contains(output, `id="introduction"`) {
		t.Errorf("heading missing id attribute\ngot: %s", output)
	}
	if !strings.Contains(output, `href="#introduction"`) {
		t.Errorf("anchor link missing\ngot: %s", output)
	}
}
