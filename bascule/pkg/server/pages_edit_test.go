package server

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bascule/pkg/schema"
)

func TestEditPage(t *testing.T) {
	c := newAPIClient(t)
	c.writePage("blog/titre.md", "+++\ntitle = \"</script><script>alert(1)</script>\"\nlayout = \"large\"\n+++\n</script><b>texte</b>\n")
	html := c.get("/admin/edit?path=blog%2Ftitre.md", "", 200).Body.String()
	contains(t, html, `id="toolbar"`, "large")
	if strings.Contains(html, "<script>alert") || strings.Contains(html, "</script><b>") {
		t.Error("le contenu de la page doit être échappé")
	}

	c.get("/admin/edit", "", 200)
	c.get("/admin/edit?path=blog%2Fabsente.md", "", 404)
	if html := c.get("/admin/edit?path=..%2Fsite.toml", "", 500).Body.String(); strings.Contains(html, "test.fr") {
		t.Error("un fichier hors de content/ ne doit pas être lu")
	}
	if html := c.get("/admin/edit?path=blog%2Ftitre.md&ok=n%27importe+quoi", "", 200).Body.String(); strings.Contains(html, "importe quoi") {
		t.Error("l'adresse ne choisit pas le texte du message")
	}

	anonymous := *c
	anonymous.token = "invalide"
	anonymous.get("/admin/edit?path=blog%2Farticle.md", "", 303)
	for _, part := range []string{"links", "source?of=blog/article", "state?path=blog/article.md"} {
		anonymous.get("/admin/edit/"+part, "", 401)
	}
}

func TestEditForm(t *testing.T) {
	c := newAPIClient(t)
	c.srv.Schema = &schema.SiteSchema{Sections: map[string]schema.SectionSchema{"blog": {
		PageFields: []schema.FieldDef{
			{Name: "title", Type: "text", Label: "Nom"},
			{Name: "draft", Type: "bool"},
			{Name: "layout", Type: "text", Hidden: true},
			{Name: "content_source", Type: "select", Options: []schema.SelectOption{{Value: "blog/article"}, {Value: "blog/autre"}}},
		},
		SectionFields: []schema.FieldDef{{Name: "sort_by", Type: "text"}},
	}}}

	form := c.srv.editForm("blog/article.md", nil)
	if form.TitleLabel != "Nom" || !form.HasDraft || len(form.Fields) != 1 {
		t.Fatalf("champs de la page : %+v", form)
	}
	if options := form.Fields[0].Options; len(options) != 1 || options[0].Value != "blog/autre" {
		t.Errorf("une page ne reprend pas son propre texte : %+v", options)
	}
	if again := c.srv.editForm("blog/autre.md", nil).Fields[0].Options; len(again) != 1 || again[0].Value != "blog/article" {
		t.Errorf("le schéma ne doit pas être modifié : %+v", again)
	}
	if form := c.srv.editForm("blog/_index.md", nil); form.HasDraft || len(form.Fields) != 2 || form.Fields[0].Name != "sort_by" || form.Fields[0].Type != "select" {
		t.Errorf("champs de la section : %+v", form)
	}
	if images := (editForm{Fields: []schema.FieldDef{{Name: "date", Type: "date"}, {Name: "photo", Type: "image"}}}).Images(); len(images) != 1 || images[0].Name != "photo" {
		t.Errorf("images de la page : %+v", images)
	}
	if form := c.srv.editForm("_index.md", nil); len(form.Fields) != 0 {
		t.Errorf("champs de l'accueil : %+v", form)
	}
	if form := c.srv.editForm("neuve/_index.md", nil); len(form.Fields) != 2 {
		t.Errorf("champs d'une nouvelle section : %+v", form)
	}
}

func TestContentSource(t *testing.T) {
	c := newAPIClient(t)
	source := decode[map[string]string](t, c.call("GET", "/admin/edit/source?of=blog/article", "", 200))
	if source["title"] != "Article" || source["url"] != "/admin/edit?path=blog%2Farticle.md" || strings.TrimSpace(source["body"]) != "Contenu" {
		t.Errorf("page : %v", source)
	}
	if section := decode[map[string]string](t, c.call("GET", "/admin/edit/source?of=blog", "", 200)); section["title"] != "Blog" {
		t.Errorf("section : %v", section)
	}
	c.call("GET", "/admin/edit/source?of=blog/absente", "", 404)
}

func TestEditState(t *testing.T) {
	c := newAPIClient(t)
	state := func() string { return c.srv.publishState("blog/article.md").Page }
	if got := state(); got != "never" {
		t.Errorf("avant la première publication : %q", got)
	}
	c.call("POST", "/api/build", "", 200)
	if got := state(); got != "published" {
		t.Errorf("après la publication : %q", got)
	}
	future := time.Now().Add(time.Hour)
	if err := os.Chtimes(filepath.Join(c.dir, "content", "blog", "article.md"), future, future); err != nil {
		t.Fatal(err)
	}
	if got := state(); got != "modified" {
		t.Errorf("après une modification : %q", got)
	}
	if got := c.srv.publishState("blog/_index.md").Page; got != "published" {
		t.Errorf("les autres pages ne changent pas : %q", got)
	}
	html := string(c.call("GET", "/admin/edit/state?path=blog/article.md&saved=1", "", 200))
	contains(t, html, "sidebar-page-dot")
	if strings.Contains(html, "<html") {
		t.Error("seule une partie de la page est attendue")
	}
}

func TestLinkTargets(t *testing.T) {
	c := newAPIClient(t)
	c.writePage("_index.md", "+++\ntitle = \"Accueil\"\n+++\n")
	contains(t, string(c.call("GET", "/admin/edit/links", "", 200)), `"@/blog"`, `"@/blog/article"`, "Article")
	for path, want := range map[string]string{"_index.md": "@/", "blog/_index.md": "@/blog", "blog/a.md": "@/blog/a"} {
		if got := (treeNode{Path: path}).LinkTarget(); got != want {
			t.Errorf("%s : %q, attendu %q", path, got, want)
		}
	}
}

func TestVersions(t *testing.T) {
	c := newSnapshotClient(t, manualTiming)
	c.save("ancien <b>texte</b>")
	old := c.snapshot("avant")
	c.save("nouveau")
	c.snapshot("")

	editor := c.asEditor()
	html := string(editor.call("GET", "/admin/history/versions?path=content/blog/article.md", "", 200))
	contains(t, html, fmt.Sprintf(`data-id="%d"`, old.ID), "avant", "data-confirm=")
	contains(t, string(editor.call("GET", "/admin/history/versions?path=content/absente.md", "", 200)), "history-empty")

	settings := "/admin/history/versions?path=site.toml"
	contains(t, string(c.call("GET", settings, "", 200)), "data-confirm=")
	if strings.Contains(string(editor.call("GET", settings, "", 200)), "data-confirm=") {
		t.Error("un éditeur ne restaure pas les réglages")
	}

	version := fmt.Sprintf("/admin/snapshots/%d/version?path=", old.ID)
	contains(t, string(editor.call("GET", version+"content/blog/article.md", "", 200)), "Article", "ancien &lt;b&gt;texte")
	if html := string(editor.call("GET", version+"site.toml", "", 200)); strings.Contains(html, "test.fr") {
		t.Error("les réglages ne sont pas affichés")
	}
	c.call("GET", version+"content/absente.md", "", 404)
	c.call("GET", version+"content/../site.toml.md", "", 404)
	c.call("GET", "/admin/snapshots/999/version?path=content/blog/article.md", "", 404)
	c.writePage("blog/article.md", "+++\ntitle =")
	c.call("GET", fmt.Sprintf("/admin/snapshots/%d/version?path=content/blog/article.md", c.snapshot("").ID), "", 422)
	newAPIClient(t).call("GET", settings, "", 503)
}

// Deleting a section deletes its directory, but never the whole content.
func TestDeleteButton(t *testing.T) {
	c := newAPIClient(t)
	c.call("POST", "/admin/content", "type=subsection&parent=blog&slug=2026&title=2026", 200)
	if err := os.WriteFile(filepath.Join(c.dir, "content", "_index.md"), []byte("+++\n+++\n"), 0644); err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{
		"blog/article.md":     `data-target="blog/article.md"`,
		"blog/_index.md":      `data-target="blog/"`,
		"blog/2026/_index.md": `data-target="blog/2026/"`,
		"_index.md":           `data-target="_index.md"`,
	} {
		contains(t, c.get("/admin/edit?path="+file, "", 200).Body.String(), want)
	}
}

// A section may have no _index.md: it is opened anyway, and saving creates it.
func TestSectionWithoutIndex(t *testing.T) {
	c := newAPIClient(t)
	index := filepath.Join(c.dir, "content", "blog", "_index.md")
	if err := os.Remove(index); err != nil {
		t.Fatal(err)
	}
	contains(t, c.get("/admin/edit?path=blog/_index.md", "", 200).Body.String(), `value="blog"`, `data-target="blog/"`)
	if _, err := os.Stat(index); err == nil {
		t.Error("ouvrir la section ne doit rien écrire")
	}
	c.call("POST", "/api/content/write", `{"path":"blog/_index.md","front_matter":{"title":"Journal"},"body":"","expected_hash":""}`, 200)
	contains(t, c.readSite("content/blog/_index.md"), "Journal")

	c.get("/admin/edit?path=inconnue/_index.md", "", 404)
	c.get("/admin/edit?path=../medias/_index.md", "", 500)
}

func TestEditPageShowsBlockStyles(t *testing.T) {
	c := newAPIClient(t)
	if html := c.get("/admin/edit?path=blog%2Farticle.md", "", 200).Body.String(); strings.Contains(html, "data-style=") {
		t.Error("aucun style n'est défini")
	}
	site := c.readSite("site.toml") + "\n[[block_styles]]\nname = \"note\"\nlabel = \"À noter\"\nclass = \"bloc-note\"\n"
	if err := os.WriteFile(filepath.Join(c.dir, "site.toml"), []byte(site), 0644); err != nil {
		t.Fatal(err)
	}
	contains(t, c.get("/admin/edit?path=blog%2Farticle.md", "", 200).Body.String(), `data-style="note">À noter`)
}

func TestEditPageShowsFieldTypes(t *testing.T) {
	c := newAPIClient(t)
	c.srv.Schema = &schema.SiteSchema{Sections: map[string]schema.SectionSchema{"blog": {PageFields: []schema.FieldDef{
		{Name: "photo", Type: "image", Help: "En haut de la page"}, {Name: "date", Type: "date"}, {Name: "auteur", Type: "text", Placeholder: "Prénom Nom"},
	}}}}
	contains(t, c.get("/admin/edit?path=blog%2Farticle.md", "", 200).Body.String(),
		`data-pick="photo"`, "En haut de la page", `type="date" data-field="date"`, `placeholder="Prénom Nom"`)
}

func TestNewPageHasTheDefaultValues(t *testing.T) {
	c := newAPIClient(t)
	c.srv.Schema = &schema.SiteSchema{Sections: map[string]schema.SectionSchema{"blog": {PageFields: []schema.FieldDef{
		{Name: "title", Default: "Sans titre"}, {Name: "draft", Default: false}, {Name: "auteur", Default: "Camille"},
		{Name: "tags", Default: []any{"a", "b"}}, {Name: "rang", Default: int64(3)}, {Name: "vide"},
	}}}}
	c.call("POST", "/admin/content", "type=page&parent=blog&title=Neuve", 200)
	page := c.readSite("content/blog/neuve.md")
	contains(t, page, `title = "Neuve"`, `auteur = "Camille"`, `tags = ["a", "b"]`, "rang = 3")
	if strings.Contains(page, "draft") || strings.Contains(page, "vide") {
		t.Errorf("champs inutiles : %s", page)
	}
}

func TestProblems(t *testing.T) {
	c := newAPIClient(t)
	problems := func() string { return strings.TrimSpace(string(c.call("GET", "/admin/edit/problems", "", 200))) }
	c.writePage("../templates/page.html", "{{ page.title }}")
	if got := problems(); got != "" {
		t.Errorf("aucune erreur attendue : %s", got)
	}
	c.writePage("blog/perdue.md", "+++\ntitle = <b>\n+++\n")
	c.writePage("blog/sans-titre.md", "Texte\n") // only a warning
	c.call("POST", "/api/build", "", 200)
	got := problems()
	contains(t, got, `href="/admin/edit?path=blog%2Fperdue.md"`, "content/blog/perdue.md", "ligne 2", "page ignorée")
	if strings.Contains(got, "<html") || strings.Contains(got, "sans-titre") || strings.Contains(got, "<b>") {
		t.Errorf("réponse inattendue : %s", got)
	}
}
