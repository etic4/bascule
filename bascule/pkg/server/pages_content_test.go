package server

import (
	"slices"
	"strings"
	"testing"

	"bascule/pkg/editor"
)

func (c *apiClient) weight(path string) any {
	c.t.Helper()
	file, err := editor.ReadFile(c.dir, path)
	if err != nil {
		c.t.Fatal(err)
	}
	return file.FrontMatter["weight"]
}

func TestCreateContent(t *testing.T) {
	c := newAPIClient(t)
	c.writePage("blog/article.md", "+++\ntitle = \"Article\"\nweight = 30\n+++\n")
	c.writePage("blog/2026/_index.md", "+++\ntitle = \"Année\"\nweight = 70\n+++\n")

	// The answer is the tree, and the new page is the last one of its section.
	html := string(c.call("POST", "/admin/content", "type=page&parent=blog&title=+L'été+<b>+", 200))
	contains(t, html, `data-path="blog/lete-b.md"`, "L&#39;été &lt;b&gt;")
	if strings.Contains(html, "<html") {
		t.Error("la réponse doit être une partie de page")
	}
	if got := c.weight("blog/lete-b.md"); got != int64(40) {
		t.Errorf("poids de la page : %v", got)
	}
	c.call("POST", "/admin/content", "type=subsection&parent=blog&title=Archives&slug=vieux", 200)
	if got := c.weight("blog/vieux/_index.md"); got != int64(80) {
		t.Errorf("poids de la sous-section : %v", got)
	}
	c.call("POST", "/admin/content", "type=page&parent=blog/vieux&title=Une", 200)
	c.readSite("content/blog/vieux/une.md")

	for form, want := range map[string]int{
		"type=page&parent=blog&title=Article":            409,
		"type=page&parent=blog&title=Vieux":              409, // a subsection has this address
		"type=subsection&parent=blog&title=Article":      409,
		"type=page&parent=blog&title=+":                  400,
		"type=page&parent=blog&title=%3F":                400, // no address
		"type=page&title=Perdue":                         400,
		"type=autre&parent=blog&title=X":                 400,
		"type=page&parent=inconnue&title=X":              500,
		"type=page&parent=..&title=X":                    500,
		"type=page&parent=blog&title=X&slug=../../evade": 500,
		"type=subsection&title=Admin":                    500, // reserved
	} {
		if message := string(c.call("POST", "/admin/content", form, want)); message == "" || strings.Contains(message, "<") {
			t.Errorf("%s : message %q", form, message)
		}
	}
}

func TestReorderContent(t *testing.T) {
	c := newSnapshotClient(t, manualTiming)
	c.writePage("_index.md", "+++\ntitle = \"Accueil\"\n+++\n")
	c.writePage("blog/_index.md", "+++\ntitle = \"Blog\"\nweight = 1\n+++\n")
	c.writePage("docs/_index.md", "+++\ntitle = \"Docs\"\nweight = 10\n+++\n\nTexte\n")
	c.writePage("sans-index/page.md", "")
	docs := c.readSite("content/docs/_index.md")

	order := func(paths ...string) string {
		return "path=" + strings.Join(paths, "&path=")
	}
	html := string(c.call("POST", "/admin/content/reorder", order("docs/_index.md", "sans-index/_index.md", "blog/_index.md"), 200))
	if strings.Index(html, `data-path="docs/_index.md"`) > strings.Index(html, `data-path="blog/_index.md"`) {
		t.Errorf("l'arbre ne suit pas le nouvel ordre :\n%s", html)
	}
	if got := c.weight("blog/_index.md"); got != int64(30) {
		t.Errorf("poids : %v", got)
	}
	if got := c.readSite("content/docs/_index.md"); got != docs {
		t.Errorf("une section qui garde son poids ne doit pas être réécrite : %q", got)
	}
	if got := c.activity()[0]; got.Message != "Nouvel ordre des sections" {
		t.Errorf("journal : %+v", got)
	}

	// Pages: the text is kept, even after several changes.
	c.writePage("blog/article.md", "+++\ntitle = \"Un\"\nweight = 10\nauteur = \"Eve\"\n+++\n\nTexte\n")
	c.writePage("blog/deux.md", "+++\n+++\nTexte\n")
	for range 3 {
		c.call("POST", "/admin/content/reorder", order("blog/deux.md", "blog/article.md"), 200)
		c.call("POST", "/admin/content/reorder", order("blog/article.md", "blog/deux.md"), 200)
	}
	if got := c.readSite("content/blog/article.md"); !strings.HasSuffix(got, "+++\n\nTexte\n") || !strings.Contains(got, `auteur = "Eve"`) {
		t.Errorf("contenu modifié : %q", got)
	}
	if got := c.activity()[0]; got.Message != "Nouvel ordre dans blog" || !slices.Equal(got.Files, []string{"content/blog/article.md", "content/blog/deux.md"}) {
		t.Errorf("journal : %+v", got)
	}

	// Nothing is written if a file is unreadable.
	c.writePage("blog/deux.md", "+++\ntitle = \n+++\n")
	before := c.readSite("content/blog/article.md")
	c.call("POST", "/admin/content/reorder", order("blog/deux.md", "blog/article.md"), 500)
	if got := c.readSite("content/blog/article.md"); got != before {
		t.Errorf("page écrite malgré l'erreur : %q", got)
	}
	c.call("POST", "/admin/content/reorder", "", 400)
	c.call("POST", "/admin/content/reorder", order("../site.toml"), 500)
}

func TestRootSections(t *testing.T) {
	c := newAPIClient(t)
	// The test site has a single section.
	page := string(c.call("GET", "/admin/edit?path=blog/_index.md", "", 200))
	contains(t, page, "sidebar-new-section", `disabled title="Un site doit garder au moins une section"`)
	if body := string(c.call("DELETE", "/api/content/blog/", "", 409)); !strings.Contains(body, "au moins une section") {
		t.Errorf("message : %s", body)
	}
	c.readSite("content/blog/article.md")

	c.call("POST", "/admin/content", "type=subsection&title=Docs", 200)
	if page := string(c.call("GET", "/admin/edit?path=blog/_index.md", "", 200)); strings.Contains(page, "disabled title=") {
		t.Error("la section peut être supprimée : ce n'est plus la seule")
	}

	c.writePage("../site.toml", c.readSite("site.toml")+"\n[menu]\nmax_sections = 3\n")
	if html := string(c.call("POST", "/admin/content", "type=subsection&title=Agenda", 200)); !strings.Contains(html, "limité à 3 sections") {
		t.Errorf("le menu est plein :\n%s", html)
	}
	c.call("POST", "/admin/content", "type=subsection&title=Encore", 409)
	c.call("POST", "/admin/content", "type=subsection&parent=docs&title=Encore", 200)
	if html := string(c.call("GET", "/admin/edit/state?path=docs/_index.md", "", 200)); !strings.Contains(html, "limité à 3 sections") {
		t.Error("la limite disparaît quand l'éditeur met l'arbre à jour")
	}
	c.call("DELETE", "/api/content/blog/", "", 200)
	c.call("POST", "/admin/content", "type=subsection&title=Encore", 200)
}
