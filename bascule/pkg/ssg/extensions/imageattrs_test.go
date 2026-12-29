package extensions

import (
	"bytes"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
)

func TestImageAttrs(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(NewImageAttrsExtension()))

	tests := []struct {
		name     string
		input    string
		contains []string
	}{
		{
			name:  "image without attrs unchanged",
			input: "![photo](/medias/chat.jpg)",
			contains: []string{
				`<img src="/medias/chat.jpg"`,
				`alt="photo"`,
			},
		},
		{
			name:  "image with width",
			input: `![photo](/medias/chat.jpg){width="400px"}`,
			contains: []string{
				`style="width: 400px"`,
				`src="/medias/chat.jpg"`,
			},
		},
		{
			name:  "image with filter",
			input: `![photo](/medias/chat.jpg){filter="brightness(1.2) contrast(0.9)"}`,
			contains: []string{
				`style="filter: brightness(1.2) contrast(0.9)"`,
			},
		},
		{
			name:  "image with multiple attrs",
			input: `![photo](/medias/chat.jpg){width="50%" filter="brightness(1.2)" transform="rotate(90deg)"}`,
			contains: []string{
				`width: 50%`,
				`filter: brightness(1.2)`,
				`transform: rotate(90deg)`,
			},
		},
		{
			name:  "image with text after attrs",
			input: `![photo](/medias/chat.jpg){width="400px"} some text`,
			contains: []string{
				`style="width: 400px"`,
				`some text`,
			},
		},
		{
			name:  "image with align center",
			input: `![photo](/medias/chat.jpg){width="597px" align="center"}`,
			contains: []string{
				`<p style="text-align: center">`,
				`style="width: 597px"`,
				`</p>`,
			},
		},
		{
			name:  "image with align only",
			input: `![photo](/medias/chat.jpg){align="center"}`,
			contains: []string{
				`<p style="text-align: center">`,
				`src="/medias/chat.jpg"`,
				`</p>`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := md.Convert([]byte(tt.input), &buf)
			if err != nil {
				t.Fatalf("error: %v", err)
			}
			output := buf.String()
			for _, s := range tt.contains {
				if !strings.Contains(output, s) {
					t.Errorf("output %q does not contain %q", output, s)
				}
			}
		})
	}
}

// TestImageAttrsWithAllExtensions tests image attrs when ALL extensions are
// registered together (same combo as newMarkdown in content.go).
func TestImageAttrsWithAllExtensions(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(
		NewImageAttrsExtension(),
		NewFencedDivExtension(nil),
		NewHighlightExtension(),
		NewUnderlineExtension(),
		NewTextAlignExtension(),
	))

	tests := []struct {
		name     string
		input    string
		contains []string
	}{
		{
			name:  "width and align with all extensions",
			input: `![sketch](/medias/sketch.jpeg){width="479px" align="center"}`,
			contains: []string{
				`<p style="text-align: center">`,
				`style="width: 479px"`,
				`src="/medias/sketch.jpeg"`,
				`</p>`,
			},
		},
		{
			name:  "width only with all extensions",
			input: `![photo](/medias/chat.jpg){width="400px"}`,
			contains: []string{
				`style="width: 400px"`,
			},
		},
		{
			name:  "image in paragraph with text",
			input: "Some text.\n\n" + `![photo](/medias/chat.jpg){width="400px"}` + "\n\nMore text.",
			contains: []string{
				`style="width: 400px"`,
				`Some text.`,
				`More text.`,
			},
		},
		{
			name:  "image attrs and highlight coexist",
			input: `![photo](/medias/chat.jpg){width="400px"} et ==surligné==`,
			contains: []string{
				`style="width: 400px"`,
				`<mark style="background-color: #fef08a">surligné</mark>`,
			},
		},
		{
			name:  "highlight before image attrs",
			input: `==important== ![photo](/medias/chat.jpg){width="400px"}`,
			contains: []string{
				`<mark style="background-color: #fef08a">important</mark>`,
				`style="width: 400px"`,
			},
		},
		{
			name:  "multiple images with attrs",
			input: `![a](/a.jpg){width="100px"}` + "\n\n" + `![b](/b.jpg){width="200px" align="center"}`,
			contains: []string{
				`style="width: 100px"`,
				`style="width: 200px"`,
				`<p style="text-align: center">`,
			},
		},
		{
			name:  "image with underline after attrs",
			input: `![photo](/medias/chat.jpg){width="400px"} et ++souligné++`,
			contains: []string{
				`style="width: 400px"`,
				`<u>souligné</u>`,
			},
		},
		{
			name:  "image without attrs not affected",
			input: `![photo](/medias/chat.jpg) texte normal`,
			contains: []string{
				`src="/medias/chat.jpg"`,
				`texte normal`,
			},
		},
		{
			name:  "image with many = in attrs",
			input: `![photo](/medias/chat.jpg){width="50%" filter="brightness(1.2)" transform="rotate(5deg)" align="center"}`,
			contains: []string{
				`width: 50%`,
				`filter: brightness(1.2)`,
				`transform: rotate(5deg)`,
				`<p style="text-align: center">`,
			},
		},
		{
			name:  "text preserved after attrs with all extensions",
			input: `![photo](/medias/chat.jpg){width="400px"} suite du texte`,
			contains: []string{
				`style="width: 400px"`,
				`suite du texte`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := md.Convert([]byte(tt.input), &buf)
			if err != nil {
				t.Fatalf("error: %v", err)
			}
			output := buf.String()
			for _, s := range tt.contains {
				if !strings.Contains(output, s) {
					t.Errorf("output %q does not contain %q", output, s)
				}
			}
		})
	}
}

func TestImageAttrsXSS(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(NewImageAttrsExtension()))

	tests := []struct {
		name        string
		input       string
		mustNotHave []string
	}{
		{
			name:        "width css injection",
			input:       `![alt](/img.jpg){width="100px;background:url(evil)"}`,
			mustNotHave: []string{"background"},
		},
		{
			name:        "filter script injection",
			input:       `![alt](/img.jpg){filter="brightness(1)\"><script>alert(1)</script>"}`,
			mustNotHave: []string{"<script>"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := md.Convert([]byte(tt.input), &buf); err != nil {
				t.Fatalf("error: %v", err)
			}
			for _, s := range tt.mustNotHave {
				if strings.Contains(buf.String(), s) {
					t.Errorf("output should NOT contain %q, got: %s", s, buf.String())
				}
			}
		})
	}
}
