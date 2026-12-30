package ssg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writePages(t *testing.T, dir string, pages map[string]string) {
	t.Helper()
	for name, frontMatter := range pages {
		path := filepath.Join(dir, "content", name)
		os.MkdirAll(filepath.Dir(path), 0755)
		if err := os.WriteFile(path, []byte("+++\n"+frontMatter+"\n+++\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func pageNames(pages []Page) string {
	var names []string
	for _, p := range pages {
		names = append(names, p.Name)
	}
	return strings.Join(names, " ")
}

func TestSortByDate(t *testing.T) {
	pages := map[string]string{
		"ancien.md":  "weight = 40\ndate = \"2025-01-01\"",
		"recent.md":  "weight = 10\ndate = 2026-03-01",
		"soir.md":    "weight = 30\ndate = \"2026-02-01\"",
		"matin.md":   "weight = 20\ndate = \"2026-02-01\"",
		"sans.md":    "weight = 5",
		"erronee.md": "weight = 6\ndate = \"hier\"",
	}
	for index, want := range map[string]string{
		`sort_by = "date"`:   "recent matin soir ancien sans erronee",
		`sort_by = "weight"`: "sans erronee recent matin soir ancien",
		"":                   "sans erronee recent matin soir ancien",
	} {
		dir := t.TempDir()
		all := map[string]string{"blog/_index.md": index}
		for name, fm := range pages {
			all["blog/"+name] = fm
		}
		writePages(t, dir, all)
		sections, err := LoadContent(dir, &SiteConfig{}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := pageNames(sections[0].Pages); got != want {
			t.Errorf("%q : %s, attendu %s", index, got, want)
		}
	}
}

func TestFeedKeepsTheMostRecentPages(t *testing.T) {
	dir := t.TempDir()
	date := func(d string) map[string]any { return map[string]any{"date": d} }
	sections := []Section{
		{Name: "pages", Pages: []Page{{Title: "Sans date"}, {Title: "Ancienne", FrontMatter: date("2024-05-01")}}},
		{Name: "blog", Pages: []Page{{Title: "Moyenne", FrontMatter: date("2025-05-01")}, {Title: "Recente", FrontMatter: date("2026-05-01")}}},
	}
	config := &SiteConfig{BaseURL: "https://example.com", Build: BuildConfig{FeedLimit: 3}}
	if err := generateFeed(dir, config, sections); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "feed.xml"))
	feed := string(data)
	a, b, c := strings.Index(feed, "Recente"), strings.Index(feed, "Moyenne"), strings.Index(feed, "Ancienne")
	if a < 0 || b < a || c < b || strings.Contains(feed, "Sans date") {
		t.Errorf("ordre du flux : %s", feed)
	}
	if !strings.Contains(feed, "<updated>2026-05-01T00:00:00Z</updated>") {
		t.Errorf("date de la page absente : %s", feed)
	}
}
