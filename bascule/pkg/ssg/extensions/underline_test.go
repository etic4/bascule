package extensions

import (
	"bytes"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
)

func TestUnderline(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(NewUnderlineExtension()))

	tests := []struct {
		name     string
		input    string
		contains []string
	}{
		{
			name:     "basic underline",
			input:    "Un ++texte souligné++ ici.\n",
			contains: []string{"<u>texte souligné</u>"},
		},
		{
			name:     "underline with bold inside",
			input:    "++**gras** souligné++\n",
			contains: []string{"<u>", "<strong>gras</strong>", "</u>"},
		},
		{
			name:     "underline whole word",
			input:    "++mot++\n",
			contains: []string{"<u>mot</u>"},
		},
		{
			name:     "three signs",
			input:    "+++mot+++\n",
			contains: []string{"<p>+<u>mot</u>+</p>"},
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
