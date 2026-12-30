package extensions

import (
	"bytes"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
)

func TestInternalLink(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(NewInternalLinkExtension()))

	tests := []struct {
		name     string
		input    string
		contains string
	}{
		{
			name:     "internal link to section",
			input:    "Voir [a propos](@/a-propos).",
			contains: `href="/a-propos/"`,
		},
		{
			name:     "internal link to page",
			input:    "Lire [cet article](@/blog/mon-article).",
			contains: `href="/blog/mon-article/"`,
		},
		{
			name:     "internal link to the home page",
			input:    "Retour à [l'accueil](@/).",
			contains: `href="/"`,
		},
		{
			name:     "external link unchanged",
			input:    "Voir [Google](https://google.com).",
			contains: `href="https://google.com"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := md.Convert([]byte(tt.input), &buf)
			if err != nil {
				t.Fatalf("error: %v", err)
			}
			if !strings.Contains(buf.String(), tt.contains) {
				t.Errorf("output %q does not contain %q", buf.String(), tt.contains)
			}
		})
	}
}
