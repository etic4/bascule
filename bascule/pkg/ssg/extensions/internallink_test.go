package extensions

import (
	"bytes"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
)

func TestInternalLink(t *testing.T) {
	knownPaths := map[string]bool{
		"a-propos":         true,
		"blog/mon-article": true,
	}
	transformer, ext := NewInternalLinkExtension(knownPaths)
	md := goldmark.New(goldmark.WithExtensions(ext))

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
			transformer.Warnings = nil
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

func TestInternalLinkBrokenWarning(t *testing.T) {
	knownPaths := map[string]bool{
		"a-propos": true,
	}
	transformer, ext := NewInternalLinkExtension(knownPaths)
	md := goldmark.New(goldmark.WithExtensions(ext))

	transformer.CurrentSource = "blog/mon-article.md"
	var buf bytes.Buffer
	err := md.Convert([]byte("Voir [page](@/inexistant)."), &buf)
	if err != nil {
		t.Fatalf("error: %v", err)
	}

	if len(transformer.Warnings) != 1 {
		t.Fatalf("expected 1 warning, got %d", len(transformer.Warnings))
	}
	if !strings.Contains(transformer.Warnings[0], "inexistant") {
		t.Errorf("warning = %q, expected it to mention 'inexistant'", transformer.Warnings[0])
	}
	if !strings.Contains(transformer.Warnings[0], "blog/mon-article.md") {
		t.Errorf("warning = %q, expected it to mention source file", transformer.Warnings[0])
	}
}
