package extensions

import (
	"bytes"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
)

func TestExternalLink(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(NewExternalLinkExtension()))

	tests := []struct {
		name        string
		input       string
		contains    string
		notContains string
	}{
		{
			name:     "external https link",
			input:    "[Google](https://google.com)",
			contains: `target="_blank" rel="noopener"`,
		},
		{
			name:     "external http link",
			input:    "[Site](http://example.com)",
			contains: `target="_blank" rel="noopener"`,
		},
		{
			name:        "internal link unchanged",
			input:       "[Page](/a-propos/)",
			notContains: `target="_blank"`,
		},
		{
			name:        "anchor link unchanged",
			input:       "[Section](#titre)",
			notContains: `target="_blank"`,
		},
		{
			name:     "autolink https",
			input:    "<https://example.com>",
			contains: `target="_blank" rel="noopener"`,
		},
		{
			name:     "autolink http",
			input:    "<http://example.com>",
			contains: `target="_blank" rel="noopener"`,
		},
		{
			name:        "autolink email no target blank",
			input:       "<user@example.com>",
			notContains: `target="_blank"`,
		},
		{
			name:     "autolink email has mailto",
			input:    "<user@example.com>",
			contains: `mailto:`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := md.Convert([]byte(tt.input), &buf)
			if err != nil {
				t.Fatalf("error: %v", err)
			}
			if tt.contains != "" && !strings.Contains(buf.String(), tt.contains) {
				t.Errorf("output %q does not contain %q", buf.String(), tt.contains)
			}
			if tt.notContains != "" && strings.Contains(buf.String(), tt.notContains) {
				t.Errorf("output %q should not contain %q", buf.String(), tt.notContains)
			}
		})
	}
}
