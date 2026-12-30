package extensions

import (
	"bytes"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
)

func TestHighlight(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(NewHighlightExtension()))

	tests := []struct {
		name     string
		input    string
		contains []string
	}{
		{
			name:  "basic highlight",
			input: "Un ==texte surligné== ici.\n",
			contains: []string{
				`<mark style="background-color: #fef08a">texte surligné</mark>`,
			},
		},
		{
			name:  "highlight with custom color",
			input: "Un ==texte=={#ff0000} coloré.\n",
			contains: []string{
				`<mark style="background-color: #ff0000">texte</mark>`,
			},
		},
		{
			name:  "highlight with default color no suffix",
			input: "==mot==\n",
			contains: []string{
				`<mark style="background-color: #fef08a">mot</mark>`,
			},
		},
		{
			name:  "highlight with bold inside",
			input: "==**gras** surligné==\n",
			contains: []string{
				`<mark style="background-color: #fef08a">`,
				`<strong>gras</strong>`,
				`</mark>`,
			},
		},
		{
			name:  "highlight with underline inside (requires both extensions)",
			input: "==++souligné++ surligné==\n",
			contains: []string{
				`<mark style="background-color: #fef08a">`,
				`surligné`,
				`</mark>`,
			},
		},
		{
			name:     "three signs",
			input:    "===mot===\n",
			contains: []string{`<p>=<mark style="background-color: #fef08a">mot</mark>=</p>`},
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
}
