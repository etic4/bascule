package ssg

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the expected results of testdata/")

// TestRender compares the HTML of the texts in testdata/render with the expected
// one, byte for byte. In these files, a text follows "@@@ its name", and its HTML
// "@@@ html". Then come the variants whose HTML is not the same, if any.
//
// After a deliberate change: go test ./pkg/ssg ./pkg/validate -update, then read
// the differences.
func TestRender(t *testing.T) {
	config := &SiteConfig{BlockStyles: []BlockStyle{{Name: "note", Class: "bloc-note"}}}
	sameTab := *config
	sameTab.Build.ExternalLinksTargetBlank = new(bool)

	variants := []struct {
		name   string
		render func(source string) string
	}{
		{"html, external_links_target_blank = false", func(s string) string { return RenderMarkdownString(s, &sameTab) }},
		{"html, sans fin de ligne", func(s string) string { return RenderMarkdownString(strings.TrimSuffix(s, "\n"), config) }},
		{"html, fins de ligne CRLF", func(s string) string {
			return strings.ReplaceAll(RenderMarkdownString(strings.ReplaceAll(s, "\n", "\r\n"), config), "\r\n", "\n")
		}},
	}

	files, _ := filepath.Glob("testdata/render/*.txt")
	if len(files) == 0 {
		t.Fatal("no file in testdata/render")
	}
	for _, file := range files {
		t.Run(strings.TrimSuffix(filepath.Base(file), ".txt"), func(t *testing.T) {
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			var result strings.Builder
			for _, c := range strings.Split("\n"+strings.TrimSuffix(string(data), "\n"), "\n@@@ ")[1:] {
				name, source, _ := strings.Cut(c, "\n")
				if name == "html" || strings.HasPrefix(name, "html, ") {
					continue
				}
				source += "\n"
				html := RenderMarkdownString(source, config)
				got := "@@@ " + name + "\n" + source + "@@@ html\n" + html
				for _, v := range variants {
					if other := v.render(source); other != html {
						got += "@@@ " + v.name + "\n" + other
					}
				}
				if !strings.HasSuffix(got, "\n") {
					got += "\n"
				}
				result.WriteString(got)
				if !*update && !strings.Contains("\n"+string(data), "\n"+got) {
					t.Errorf("another result than in %s:\n%s", file, got)
				}
			}
			if *update {
				if err := os.WriteFile(file, []byte(result.String()), 0644); err != nil {
					t.Fatal(err)
				}
			} else if result.String() != string(data) && !t.Failed() {
				t.Errorf("%s has results that do not belong to a text", file)
			}
		})
	}
}
