package extensions

import (
	"bytes"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
)

func TestFencedDiv(t *testing.T) {
	styleMap := map[string]string{
		"highlight": "bloc-highlight",
		"alerte":    "bloc-alerte",
	}
	md := goldmark.New(goldmark.WithExtensions(NewFencedDivExtension(styleMap)))

	tests := []struct {
		name     string
		input    string
		contains string
	}{
		{
			name:     "basic fenced div",
			input:    "::: highlight\nContenu mis en avant.\n:::\n",
			contains: `<div class="bloc-highlight">`,
		},
		{
			name:     "fenced div with unknown style",
			input:    "::: unknown\nContenu.\n:::\n",
			contains: `<div class="unknown">`,
		},
		{
			name:     "fenced div with multiple paragraphs",
			input:    "::: alerte\nParagraphe 1.\n\nParagraphe 2.\n:::\n",
			contains: `<div class="bloc-alerte">`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := md.Convert([]byte(tt.input), &buf)
			if err != nil {
				t.Fatalf("convert error: %v", err)
			}
			if !strings.Contains(buf.String(), tt.contains) {
				t.Errorf("output %q does not contain %q", buf.String(), tt.contains)
			}
			if !strings.Contains(buf.String(), "</div>") {
				t.Errorf("output %q missing closing </div>", buf.String())
			}
		})
	}
}

func TestFencedDivCallout(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(NewFencedDivExtension(nil)))

	tests := []struct {
		name     string
		input    string
		contains []string
	}{
		{
			name:  "callout with all attrs",
			input: ":::callout bg=#f0f4f8 text=#333 border=#3b82f6\nTexte encadré.\n:::\n",
			contains: []string{
				`<div class="callout"`,
				`background-color: #f0f4f8`,
				`color: #333`,
				`border-left: 3px solid #3b82f6`,
				`padding: 1em`,
			},
		},
		{
			name:  "callout with bg only",
			input: ":::callout bg=#fff3cd\nAvertissement.\n:::\n",
			contains: []string{
				`<div class="callout"`,
				`background-color: #fff3cd`,
				`padding: 1em`,
			},
		},
		{
			name:  "callout with markdown content",
			input: ":::callout bg=#f0f4f8\n**Gras** et *italique*.\n:::\n",
			contains: []string{
				`<div class="callout"`,
				`<strong>Gras</strong>`,
				`<em>italique</em>`,
			},
		},
		{
			name:     "callout without attrs",
			input:    ":::callout\nSimple.\n:::\n",
			contains: []string{`<div class="callout"`, `padding: 1em`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := md.Convert([]byte(tt.input), &buf); err != nil {
				t.Fatalf("convert error: %v", err)
			}
			out := buf.String()
			for _, s := range tt.contains {
				if !strings.Contains(out, s) {
					t.Errorf("output %q does not contain %q", out, s)
				}
			}
			if !strings.Contains(out, "</div>") {
				t.Errorf("output %q missing closing </div>", out)
			}
		})
	}
}

func TestFencedDivCalloutBgImageAndGradient(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(NewFencedDivExtension(nil)))

	tests := []struct {
		name     string
		input    string
		contains []string
	}{
		{
			name:  "callout with bgimage",
			input: ":::callout bg=#f0f4f8 bgimage=/medias/photo.jpg\nTexte.\n:::\n",
			contains: []string{
				`background-image: url(/medias/photo.jpg)`,
				`background-size: cover`,
				`background-position: center`,
				`background-color: #f0f4f8`,
			},
		},
		{
			name:  "callout with gradient",
			input: ":::callout gradient=to-right,#ff0000,#0000ff\nTexte.\n:::\n",
			contains: []string{
				`background-image: linear-gradient(to right, #ff0000, #0000ff)`,
			},
		},
		{
			name:  "callout with gradient and bgimage",
			input: ":::callout bgimage=/medias/bg.jpg gradient=to-bottom,#000000,#ffffff\nTexte.\n:::\n",
			contains: []string{
				`linear-gradient(to bottom, #000000, #ffffff), url(/medias/bg.jpg)`,
				`background-size: cover`,
			},
		},
		{
			name:  "callout with invalid bgimage path",
			input: ":::callout bgimage=javascript:alert(1)\nTexte.\n:::\n",
			contains: []string{
				`<div class="callout"`,
			},
		},
		{
			name:  "callout with invalid gradient colors",
			input: ":::callout gradient=to-right,notacolor,#0000ff\nTexte.\n:::\n",
			contains: []string{
				`<div class="callout"`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := md.Convert([]byte(tt.input), &buf); err != nil {
				t.Fatalf("convert error: %v", err)
			}
			out := buf.String()
			for _, s := range tt.contains {
				if !strings.Contains(out, s) {
					t.Errorf("output %q does not contain %q", out, s)
				}
			}
		})
	}

	// Negative tests: invalid paths should NOT appear in output
	t.Run("invalid bgimage not in output", func(t *testing.T) {
		var buf bytes.Buffer
		md.Convert([]byte(":::callout bgimage=javascript:alert(1)\nTexte.\n:::\n"), &buf)
		if strings.Contains(buf.String(), "javascript:") {
			t.Errorf("output should NOT contain javascript: protocol, got: %s", buf.String())
		}
	})

	t.Run("invalid gradient colors not in output", func(t *testing.T) {
		var buf bytes.Buffer
		md.Convert([]byte(":::callout gradient=to-right,notacolor,#0000ff\nTexte.\n:::\n"), &buf)
		if strings.Contains(buf.String(), "linear-gradient") {
			t.Errorf("output should NOT contain linear-gradient with invalid colors, got: %s", buf.String())
		}
	})
}

func TestFencedDivCalloutXSS(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(NewFencedDivExtension(nil)))

	tests := []struct {
		name       string
		input      string
		mustNotHave []string
	}{
		{
			name:  "script injection in bg",
			input: ":::callout bg=#f0f4f8\"><script>alert(1)</script>\nContent.\n:::\n",
			mustNotHave: []string{"<script>"},
		},
		{
			name:  "css injection in text",
			input: ":::callout text=#000;color:red\nContent.\n:::\n",
			mustNotHave: []string{"color:red"},
		},
		{
			name:  "invalid color ignored",
			input: ":::callout bg=notacolor\nContent.\n:::\n",
			mustNotHave: []string{"background-color: notacolor"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := md.Convert([]byte(tt.input), &buf); err != nil {
				t.Fatalf("convert error: %v", err)
			}
			out := buf.String()
			for _, s := range tt.mustNotHave {
				if strings.Contains(out, s) {
					t.Errorf("output should NOT contain %q, got: %s", s, out)
				}
			}
		})
	}
}

func TestFencedDivExistingStylesUnchanged(t *testing.T) {
	styleMap := map[string]string{"highlight": "bloc-highlight"}
	md := goldmark.New(goldmark.WithExtensions(NewFencedDivExtension(styleMap)))
	var buf bytes.Buffer
	if err := md.Convert([]byte("::: highlight\nContent.\n:::\n"), &buf); err != nil {
		t.Fatalf("error: %v", err)
	}
	if !strings.Contains(buf.String(), `<div class="bloc-highlight">`) {
		t.Errorf("existing style broken, got: %s", buf.String())
	}
}

func TestFencedDivNilStyleMap(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(NewFencedDivExtension(nil)))
	var buf bytes.Buffer
	err := md.Convert([]byte("::: test\nContent.\n:::\n"), &buf)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if !strings.Contains(buf.String(), `<div class="test">`) {
		t.Errorf("expected div with name as class, got: %s", buf.String())
	}
}

func TestFencedDivWithoutBlankLines(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(NewFencedDivExtension(nil), NewTextAlignExtension()))
	for input, want := range map[string]string{
		":::note\na\n:::\nsuite\n\nfin\n":                              "<div class=\"note\">\n<p>a</p>\n</div>\n<p>suite</p>\n<p>fin</p>\n",
		":::note\n:::\nsuite\n":                                        "<div class=\"note\">\n</div>\n<p>suite</p>\n",
		":::note\na\n:::\n:::note\nb\n:::\n":                           "<div class=\"note\">\n<p>a</p>\n</div>\n<div class=\"note\">\n<p>b</p>\n</div>\n",
		":::note\r\na\r\n:::\r\nsuite\r\n":                             "<div class=\"note\">\n<p>a</p>\n</div>\n<p>suite</p>\n",
		":::note\n<p style=\"text-align: center\">a</p>\n:::\nsuite\n": "<div class=\"note\">\n<p style=\"text-align: center\">a</p>\n</div>\n<p>suite</p>\n",
	} {
		var buf bytes.Buffer
		if err := md.Convert([]byte(input), &buf); err != nil {
			t.Fatal(err)
		}
		if buf.String() != want {
			t.Errorf("%q :\n%s\nattendu :\n%s", input, buf.String(), want)
		}
	}
}
