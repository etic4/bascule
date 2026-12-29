package extensions

import (
	"bytes"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
)

func TestTextAlign(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(NewTextAlignExtension()))

	tests := []struct {
		name     string
		input    string
		contains []string
		excludes []string
	}{
		// --- Single-line format (ProseMirror default) ---
		{
			name:     "single-line centered paragraph",
			input:    "<p style=\"text-align: center\">Texte centré</p>\n",
			contains: []string{`<p style="text-align: center">Texte centré</p>`},
		},
		{
			name:     "single-line right-aligned heading",
			input:    "<h2 style=\"text-align: right\">Titre</h2>\n",
			contains: []string{`<h2 style="text-align: right">Titre</h2>`},
		},
		{
			name:     "single-line empty paragraph",
			input:    "<p style=\"text-align: center\"></p>\n",
			contains: []string{`<p style="text-align: center">`, `</p>`},
		},
		// --- Multi-line format ---
		{
			name:     "multi-line centered paragraph",
			input:    "<p style=\"text-align: center\">\nTexte centré\n</p>\n",
			contains: []string{`<p style="text-align: center">Texte centré</p>`},
		},
		{
			name:  "multi-line two content lines",
			input: "<p style=\"text-align: center\">\nPremière ligne\nDeuxième ligne\n</p>\n",
			contains: []string{
				`text-align: center`,
				`Première ligne`,
				`Deuxième ligne`,
			},
		},
		{
			name:     "multi-line empty content",
			input:    "<p style=\"text-align: center\">\n</p>\n",
			contains: []string{`<p style="text-align: center">`, `</p>`},
		},
		{
			name:     "multi-line empty heading",
			input:    "<h2 style=\"text-align: center\">\n</h2>\n",
			contains: []string{`<h2 style="text-align: center">`, `</h2>`},
		},
		// --- Content after the block ---
		{
			name:  "content after single-line block is preserved",
			input: "<p style=\"text-align: center\">centré</p>\n\nParagraphe normal\n",
			contains: []string{
				`text-align: center`,
				`centré`,
				`<p>Paragraphe normal</p>`,
			},
		},
		{
			name:  "content after multi-line block is preserved",
			input: "<p style=\"text-align: center\">\ncentré\n</p>\n\nParagraphe normal\n",
			contains: []string{
				`text-align: center`,
				`centré`,
				`<p>Paragraphe normal</p>`,
			},
		},
		// --- Line breaks inside the block (Shift+Enter in the editor) ---
		{
			name:  "line break",
			input: "<p style=\"text-align: center\">un\\\ndeux **trois**</p>\n\nfin\n",
			contains: []string{
				"<p style=\"text-align: center\">un<br>\ndeux <strong>trois</strong></p>\n<p>fin</p>",
			},
		},
		{
			name:     "several line breaks",
			input:    "<h2 style=\"text-align: right\">un\\\n\\\ndeux\\\ntrois</h2>\n",
			contains: []string{"<h2 style=\"text-align: right\">un<br>\n<br>\ndeux<br>\ntrois</h2>"},
		},
		{
			name:     "emphasis across lines",
			input:    "<p style=\"text-align: center\">*un\\\ndeux*</p>\n",
			contains: []string{"<em>un<br>\ndeux</em></p>"},
		},
		{
			name:     "closing tag on its own line",
			input:    "<p style=\"text-align: center\">un\ndeux\n</p>\n\nfin\n",
			contains: []string{"un\ndeux", "</p>\n<p>fin</p>"},
		},
		// --- No blank line after the block ---
		{
			name:     "text right after a single-line block",
			input:    "<p style=\"text-align: center\">centré</p>\nsuite\n\nfin\n",
			contains: []string{"centré</p>\n<p>suite</p>\n<p>fin</p>"},
		},
		{
			name:     "text right after a multi-line block",
			input:    "<p style=\"text-align: center\">\ncentré\n</p>\nsuite\n",
			contains: []string{"centré</p>\n<p>suite</p>"},
		},
		// --- Consecutive blocks of same type ---
		{
			name:  "two consecutive p blocks",
			input: "<p style=\"text-align: center\">\nPremier\n</p>\n\n<p style=\"text-align: right\">\nSecond\n</p>\n",
			contains: []string{
				`<p style="text-align: center">Premier</p>`,
				`<p style="text-align: right">Second</p>`,
			},
		},
		{
			name:  "two consecutive single-line p blocks",
			input: "<p style=\"text-align: center\">Premier</p>\n\n<p style=\"text-align: right\">Second</p>\n",
			contains: []string{
				`<p style="text-align: center">Premier</p>`,
				`<p style="text-align: right">Second</p>`,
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

func TestTextAlignRejectsArbitraryHTML(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(NewTextAlignExtension()))
	var buf bytes.Buffer
	input := "<script>alert('xss')</script>\n"
	if err := md.Convert([]byte(input), &buf); err != nil {
		t.Fatalf("convert error: %v", err)
	}
	if strings.Contains(buf.String(), "<script>") {
		t.Errorf("arbitrary HTML should be escaped, got: %s", buf.String())
	}
}

func TestTextAlignDistantClosingTag(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(NewTextAlignExtension()))

	// A </p> far away (60 lines later) should NOT be captured as the closing tag.
	var input strings.Builder
	input.WriteString("<p style=\"text-align: center\">\n")
	for i := 0; i < 60; i++ {
		input.WriteString("ligne de contenu\n")
	}
	input.WriteString("</p>\n")

	var buf bytes.Buffer
	if err := md.Convert([]byte(input.String()), &buf); err != nil {
		t.Fatalf("convert error: %v", err)
	}
	output := buf.String()
	if strings.Contains(output, "text-align: center") {
		t.Errorf("should not match distant closing tag (60 lines away)\ngot: %s", output[:200])
	}
}

func TestTextAlignNearbyClosingTag(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(NewTextAlignExtension()))

	var input strings.Builder
	input.WriteString("<p style=\"text-align: center\">\n")
	for i := 0; i < 5; i++ {
		input.WriteString("ligne de contenu\n")
	}
	input.WriteString("</p>\n")

	var buf bytes.Buffer
	if err := md.Convert([]byte(input.String()), &buf); err != nil {
		t.Fatalf("convert error: %v", err)
	}
	output := buf.String()
	if !strings.Contains(output, "text-align: center") {
		t.Errorf("should match nearby closing tag\ngot: %s", output)
	}
}
