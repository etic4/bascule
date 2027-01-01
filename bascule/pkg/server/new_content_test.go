package server

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"bascule/pkg/editor"
	"bascule/pkg/schema"
)

func newContentSite(t *testing.T) *apiClient {
	c := newAPIClient(t)
	c.srv.Schema = &schema.SiteSchema{Sections: map[string]schema.SectionSchema{"blog": {
		PageFields: []schema.FieldDef{
			{Name: "title", Type: "text", Required: true},
			{Name: "auteur", Type: "text"},
			{Name: "lieu", Type: "text", Required: true},
			{Name: "modele", Type: "text", Default: "a", Hidden: true},
			{Name: "niveau", Type: "select", Default: "facile", Options: []schema.SelectOption{{Value: "facile", Label: "Facile"}, {Value: "dur", Label: "Dur"}}},
		},
		SectionFields: []schema.FieldDef{{Name: "resume", Type: "text"}},
	}}}
	return c
}

func (c *apiClient) frontMatter(path string) map[string]any {
	c.t.Helper()
	file, err := editor.ReadFile(c.dir, path)
	if err != nil {
		c.t.Fatal(err)
	}
	return file.FrontMatter
}

func TestNewContentForm(t *testing.T) {
	c := newContentSite(t)
	form := c.srv.newContentForm(false, "blog")
	var got []string
	for _, field := range form.Fields {
		state := ""
		if field.Shown {
			state = "+"
		}
		if field.Fixed {
			state = "!"
		}
		got = append(got, field.Name+state)
	}
	if list := strings.Join(got, " "); list != "lieu! niveau+ auteur date tags draft" {
		t.Errorf("champs : %s", list)
	}
	html := c.get("/admin/content/fields?type=page&parent=blog", c.token, 200).Body.String()
	contains(t, html, `data-add-field="auteur"`, `<option value="dur">Dur</option>`, `"niveau":"facile"`)
	if strings.Contains(html, "modele") || strings.Contains(html, `data-remove-field="lieu"`) {
		t.Errorf("champ caché proposé, ou champ obligatoire à retirer :\n%s", html)
	}
	contains(t, c.get("/admin/content/fields?type=subsection&parent=", c.token, 200).Body.String(), `data-add-field="resume"`, `<option value="date">De la plus récente`)

	// Toutes les pages d'une section triée par date en ont une.
	c.write("content/blog/_index.md", "+++\ntitle = \"Blog\"\nsort_by = \"date\"\n+++\n")
	if form := c.srv.newContentForm(false, "blog"); form.Values["date"] != time.Now().Format(time.DateOnly) {
		t.Errorf("valeurs : %v", form.Values)
	}
}

func TestCreateWithFields(t *testing.T) {
	c := newContentSite(t)
	create := func(query, fields string, status int) {
		t.Helper()
		if fields != "" {
			query += "&fields=" + url.QueryEscape(fields)
		}
		c.call("POST", "/admin/content", query, status)
	}
	create("type=page&parent=blog&title=Un", `{"niveau":"dur","tags":["a","b"],"draft":true}`, 200)
	if fm := c.frontMatter("blog/un.md"); fm["niveau"] != "dur" || fm["draft"] != true || len(fm["tags"].([]any)) != 2 || fm["modele"] != "a" || fm["title"] != "Un" {
		t.Errorf("%v", fm)
	}
	// Un champ retiré n'a pas sa valeur par défaut, sauf si rien n'est précisé.
	create("type=page&parent=blog&title=Deux", `{}`, 200)
	if fm := c.frontMatter("blog/deux.md"); fm["niveau"] != nil || fm["modele"] != "a" {
		t.Errorf("%v", fm)
	}
	create("type=page&parent=blog&title=Trois", "", 200)
	if fm := c.frontMatter("blog/trois.md"); fm["niveau"] != "facile" {
		t.Errorf("%v", fm)
	}
	create("type=subsection&title=Docs", `{"sort_by":"date","paginate_by":5,"resume":"Ici"}`, 200)
	if fm := c.frontMatter("docs/_index.md"); fm["sort_by"] != "date" || fm["paginate_by"] != int64(5) || fm["resume"] != "Ici" {
		t.Errorf("%v", fm)
	}
	create("type=subsection&parent=docs&title=Guide", `{"sort_by":"weight"}`, 200)
	if fm := c.frontMatter("docs/guide/_index.md"); fm["sort_by"] != "weight" {
		t.Errorf("%v", fm)
	}

	for _, fields := range []string{`{"title":"Autre"}`, `{"weight":1}`, `{"modele":"b"}`, `{"inconnu":1}`, `[]`, `{`} {
		create("type=page&parent=blog&title=Refus", fields, 400)
	}
	if c.exists("content/blog/refus.md") {
		t.Error("page créée malgré l'erreur")
	}
}
