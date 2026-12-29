package ssg

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// createPreviewSite makes a site whose templates show where they come from.
func createPreviewSite(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range map[string]string{
		"site.toml":                   "title = \"Site\"\nbase_url = \"https://test.fr\"\n",
		"content/_index.md":           "+++\ntitle = \"Accueil\"\n+++\nBienvenue",
		"content/a-propos/_index.md":  "+++\ntitle = \"À propos\"\nweight = 1\n+++\nQui sommes-nous",
		"content/blog/_index.md":      "+++\ntitle = \"Blog\"\nweight = 2\npaginate_by = 1\n+++\n",
		"content/blog/un.md":          "+++\ntitle = \"Un\"\nweight = 1\ntags = [\"go\"]\n+++\nPremier",
		"content/blog/deux.md":        "+++\ntitle = \"Deux\"\nweight = 2\n+++\nSecond",
		"content/blog/secret.md":      "+++\ntitle = \"Secret\"\nweight = 3\ndraft = true\n+++\nCaché",
		"content/blog/2026/_index.md": "+++\ntitle = \"2026\"\n+++\n",
		"content/blog/2026/fin.md":    "+++\ntitle = \"Fin\"\n+++\nBilan",
		"content/vide/_index.md":      "+++\ntitle = \"Vide\"\nweight = 3\npaginate_by = 5\n+++\n",
		"templates/vide.html":         "VIDE {{ paginator.pages|length }} {{ paginator.current_index }}/{{ paginator.total_pages }}",
		"content/perdu.md":            "+++\ntitle = \"Perdu\"\n+++\n",
		"templates/index.html":        "INDEX {{ page.title }} {{ page.content|safe }}",
		"templates/section.html":      "SECTION {{ section.title }} {{ section.content|safe }}",
		"templates/page.html":         "PAGE {{ section.title }} {{ page.title }} {{ page.content|safe }}",
		"templates/blog.html":         "BLOG {% for p in paginator.pages %}[{{ p.title }}]{% endfor %} {{ paginator.current_index }}/{{ paginator.total_pages }}",
		"templates/blog-page.html":    "BLOGPAGE {{ page.title }} {{ page.url }} {{ page.weight }} tags={{ site.tags|join:\",\" }} {% for p in section.pages %}[{{ p.title }}]{% endfor %} {{ page.content|safe }}",
	} {
		file := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestRenderPreview(t *testing.T) {
	dir := createPreviewSite(t)
	for _, tt := range []struct{ name, path, raw, want string }{
		{"accueil", "_index.md", "+++\ntitle = \"Neuf\"\n+++\nSalut", "INDEX Neuf <p>Salut</p>"},
		{"section", "a-propos/_index.md", "+++\ntitle = \"Nous\"\n+++\nIci", "SECTION Nous <p>Ici</p>"},
		{"section paginée", "blog/_index.md", "+++\ntitle = \"Blog\"\npaginate_by = 1\n+++\n", "BLOG [Un] 1/2"},
		{"section paginée vide", "vide/_index.md", "+++\ntitle = \"Vide\"\npaginate_by = 5\n+++\n", "VIDE 0 1/1"},
		{"page", "blog/un.md", "+++\ntitle = \"Neuf\"\nweight = 1\ntags = [\"css\"]\n+++\nTexte",
			"BLOGPAGE Neuf /blog/un/ 1 tags=css [Neuf][Deux] <p>Texte</p>"},
		{"brouillon", "blog/secret.md", "+++\ntitle = \"Secret\"\nweight = 3\ndraft = true\n+++\nBientôt",
			"BLOGPAGE Secret /blog/secret/ 3 tags=go [Un][Deux][Secret] <p>Bientôt</p>"},
		{"sous-section", "blog/2026/fin.md", "+++\ntitle = \"Fin\"\n+++\nBilan", "PAGE 2026 Fin <p>Bilan</p>"},
		{"contenu repris", "blog/un.md", "+++\ntitle = \"Un\"\nweight = 1\ncontent_source = \"a-propos\"\n+++\n",
			"BLOGPAGE Un /blog/un/ 1 tags= [Un][Deux] <p>Qui sommes-nous</p>"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RenderPreview(dir, tt.path, tt.raw)
			if err != nil {
				t.Fatal(err)
			}
			if got = strings.TrimSpace(got); got != tt.want {
				t.Errorf("aperçu = %q, attendu %q", got, tt.want)
			}
		})
	}
}

// The preview of an unchanged page is what the build publishes.
func TestRenderPreviewMatchesBuild(t *testing.T) {
	dir := createPreviewSite(t)
	if err := Build(dir); err != nil {
		t.Fatal(err)
	}
	for source, output := range map[string]string{
		"_index.md":          "index.html",
		"a-propos/_index.md": "a-propos/index.html",
		"blog/_index.md":     "blog/index.html",
		"blog/un.md":         "blog/un/index.html",
		"vide/_index.md":     "vide/index.html",
		"blog/2026/fin.md":   "blog/2026/fin/index.html",
	} {
		got, err := RenderPreview(dir, source, readFileStr(t, filepath.Join(dir, "content", source)))
		if err != nil {
			t.Fatalf("%s : %v", source, err)
		}
		if want := readFileStr(t, filepath.Join(dir, "public", output)); collapseBlankLines(got) != want {
			t.Errorf("%s : aperçu = %q, publié = %q", source, got, want)
		}
	}
}

func TestRenderPreviewErrors(t *testing.T) {
	dir := createPreviewSite(t)
	for _, name := range []string{"", "perdu.md", "blog/absent.md", "absente/_index.md", "blog/2026/fin", "../site.toml", "../../x.md"} {
		if _, err := RenderPreview(dir, name, "texte"); !errors.Is(err, ErrNotAPage) {
			t.Errorf("%q : erreur = %v, attendu ErrNotAPage", name, err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "templates", "blog-page.html"), []byte("{% if %}"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "templates", "page.html")); err != nil {
		t.Fatal(err)
	}
	if _, err := RenderPreview(dir, "blog/un.md", "texte"); err == nil || errors.Is(err, ErrNotAPage) {
		t.Errorf("un template invalide doit être signalé, erreur = %v", err)
	}
}
