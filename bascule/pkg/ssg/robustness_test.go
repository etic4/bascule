package ssg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func site(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	all := map[string]string{
		"site.toml":              "title = \"Site\"\nbase_url = \"https://example.com\"\n",
		"content/blog/_index.md": "+++\ntitle = \"Blog\"\n+++\n",
		"templates/index.html":   "{% for s in nav.sections %}[{{ s.name }}]{% endfor %}",
		"templates/section.html": "section {{ section.title }}{% for p in section.pages %} ({{ p.name }}){% endfor %}",
		"templates/page.html":    "page {{ page.title }} {{ page.content|safe }}",
	}
	for name, text := range files {
		all[name] = text
	}
	for name, text := range all {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func built(t *testing.T, root, file string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "public", file))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestPlusSignsInFrontMatter(t *testing.T) {
	for _, title := range []string{"C+++", "+++", "a +++ b", "ligne\n+++\nligne"} {
		text, err := SerializeFrontMatter(map[string]any{"title": title}, "Texte\n\n+++\n\nfin")
		if err != nil {
			t.Fatal(err)
		}
		fm, body, err := ParseFrontMatter(text)
		if err != nil || fm["title"] != title || body != "Texte\n\n+++\n\nfin\n" {
			t.Errorf("%q relu : %v, %q, %v", title, fm, body, err)
		}
	}
}

func TestFrontMatterFromOtherEditors(t *testing.T) {
	for name, text := range map[string]string{
		"BOM":             "\ufeff+++\ntitle = \"T\"\n+++\nTexte",
		"Windows":         "+++\r\ntitle = \"T\"\r\n+++\r\n\r\nTexte",
		"BOM et Windows":  "\ufeff+++\r\ntitle = \"T\"\r\n+++\r\nTexte",
		"espaces":         "+++ \ntitle = \"T\"\n  +++  \nTexte",
		"sur une ligne":   "+++ title = \"T\" +++\nTexte",
		"vide puis texte": "\n\n+++\ntitle = \"T\"\n+++\n\n\nTexte",
	} {
		fm, body, err := ParseFrontMatter(text)
		if err != nil || fm["title"] != "T" || strings.TrimLeft(body, " ") != "Texte" {
			t.Errorf("%s : %v, %q, %v", name, fm, body, err)
		}
	}
	for _, text := range []string{"+++\ntitle = \"T\"\n", "+++", "+++\ntitle = \"a+++b\"\n"} {
		if _, _, err := ParseFrontMatter(text); err == nil {
			t.Errorf("%q doit être refusé", text)
		}
	}
	if fm, body, err := ParseFrontMatter("\ufeffTexte"); err != nil || len(fm) != 0 || body != "Texte" {
		t.Errorf("sans front matter : %v, %q, %v", fm, body, err)
	}
}

// Les fichiers cachés viennent du système ou d'un éditeur (.obsidian/, ._page.md).
func TestHiddenContentIsNotPublished(t *testing.T) {
	root := site(t, map[string]string{
		"content/.obsidian/app.md":  "Réglages",
		"content/blog/._article.md": "Copie de macOS",
		"content/blog/.git/x.md":    "x",
		"content/blog/article.md":   "+++\ntitle = \"Article\"\n+++\n",
	})
	if err := Build(root); err != nil {
		t.Fatal(err)
	}
	if home := built(t, root, "index.html"); home != "[blog]" {
		t.Errorf("sections = %s", home)
	}
	if list := built(t, root, "blog/index.html"); list != "section Blog (article)" {
		t.Errorf("pages = %s", list)
	}
	if names, err := SectionNames(root); err != nil || len(names) != 1 {
		t.Errorf("SectionNames = %v, %v", names, err)
	}
}

// Une section nommée comme un template du site ne doit pas le prendre.
func TestSectionNamedLikeATemplate(t *testing.T) {
	root := site(t, map[string]string{
		"content/page/_index.md":  "+++\ntitle = \"P\"\n+++\n",
		"content/index/_index.md": "+++\ntitle = \"I\"\n+++\n",
		"content/404/_index.md":   "+++\ntitle = \"N\"\n+++\n",
		"templates/404.html":      "introuvable",
	})
	if err := Build(root); err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{"page/index.html": "section P", "index/index.html": "section I", "404/index.html": "section N"} {
		if got := built(t, root, file); got != want {
			t.Errorf("%s = %q", file, got)
		}
	}
}

func TestSectionsWithTheSameWeightKeepTheirOrder(t *testing.T) {
	files, want := map[string]string{"content/blog/_index.md": ""}, ""
	for c := 'a'; c <= 'z'; c++ {
		files["content/"+string(c)+"/_index.md"] = ""
		want += "[" + string(c) + "]"
		if c == 'b' {
			want += "[blog]"
		}
	}
	root := site(t, files)
	if err := Build(root); err != nil {
		t.Fatal(err)
	}
	if got := built(t, root, "index.html"); got != want {
		t.Errorf("ordre = %s", got)
	}
}

func TestThumbURL(t *testing.T) {
	root := site(t, map[string]string{"templates/index.html": `{{ "a.JPG"|thumb_url }} {{ "/medias/a.jpg"|thumb_url }} {{ "/static/a.jpg"|thumb_url }} {{ "a.jpg"|media_url }} {{ "/static/a.jpg"|media_url }}`})
	if err := Build(root); err != nil {
		t.Fatal(err)
	}
	if got, want := built(t, root, "index.html"), "/medias/a-thumb.jpg /medias/a-thumb.jpg /static/a.jpg /medias/a.jpg /static/a.jpg"; got != want {
		t.Errorf("%s\nattendu %s", got, want)
	}
}

// Un flux Atom a un auteur, et pas de contenu vide (RFC 4287).
func TestFeedIsValid(t *testing.T) {
	root := site(t, map[string]string{
		"site.toml":             "title = \"Site\"\nbase_url = \"https://example.com\"\n[build]\ngenerate_feed = true\n",
		"content/blog/vide.md":  "+++\ntitle = \"Vide\"\n+++\n",
		"content/blog/plein.md": "+++\ntitle = \"Plein\"\n+++\nTexte",
	})
	if err := Build(root); err != nil {
		t.Fatal(err)
	}
	feed := built(t, root, "feed.xml")
	if !strings.Contains(feed, "<author>") || strings.Count(feed, "<content") != 1 {
		t.Errorf("flux :\n%s", feed)
	}
}

// Un dossier de publication qui est un lien reste un lien.
func TestOutputDirCanBeALink(t *testing.T) {
	root := site(t, nil)
	target := filepath.Join(t.TempDir(), "www")
	os.Mkdir(target, 0755)
	if err := os.Symlink(target, filepath.Join(root, "public")); err != nil {
		t.Skip(err)
	}
	for range 2 {
		if err := Build(root); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(target, "index.html")); err != nil {
		t.Errorf("le dossier désigné n'est pas mis à jour : %v", err)
	}
	// Un lien vers les sources est refusé comme les sources elles-mêmes.
	os.Remove(filepath.Join(root, "public"))
	os.Symlink(filepath.Join(root, "content"), filepath.Join(root, "public"))
	if err := Build(root); err == nil {
		t.Error("le build remplacerait content/")
	}
}
