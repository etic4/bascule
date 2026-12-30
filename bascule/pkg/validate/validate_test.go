package validate

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bascule/pkg/ssg"
	"bascule/pkg/starter"
)

// newSite creates a site without mistakes, then changes some of its files. A
// file whose content is "-" is removed.
func newSite(t *testing.T, changes map[string]string) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"site.toml":                "title = \"Site\"\nbase_url = \"https://example.com\"\n\n[[block_styles]]\nname = \"note\"\nclass = \"bloc-note\"\n",
		"content/_index.md":        "+++\ntitle = \"Accueil\"\n+++\n",
		"content/blog/_index.md":   "+++\ntitle = \"Blog\"\n+++\n",
		"content/blog/un.md":       "+++\ntitle = \"Un\"\n+++\n\nTexte\n",
		"content/blog/cache.md":    "+++\ntitle = \"Caché\"\ndraft = true\n+++\n",
		"content/docs/_index.md":   "+++\ntitle = \"Docs\"\n+++\n",
		"content/docs/a/_index.md": "+++\ntitle = \"A\"\n+++\n",
		"content/docs/a/guide.md":  "+++\ntitle = \"Guide\"\n+++\n",
		"templates/index.html":     "{{ page.content|safe }}",
		"templates/section.html":   "{{ section.title }}",
		"templates/page.html":      "{{ page.title }}",
		"static/plan.pdf":          "x",
	}
	for name, content := range changes {
		files[name] = content
	}
	for name, content := range files {
		if content == "-" {
			continue
		}
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(root, "medias"), 0755); err != nil {
		t.Fatal(err)
	}
	photo, err := os.Create(filepath.Join(root, "medias", "photo.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer photo.Close()
	if err := png.Encode(photo, image.NewRGBA(image.Rect(0, 0, 400, 10))); err != nil {
		t.Fatal(err)
	}
	return root
}

// describe writes a problem on one line: "! " marks the errors.
func describe(p Problem) string {
	mark := "! "
	if p.Warning {
		mark = "? "
	}
	return fmt.Sprintf("%s%s:%d %s → %s", mark, p.File, p.Line, p.Message, p.Fix)
}

// expect checks that a site has exactly these problems, in this order. Each one
// is described by its start, "…" and a text found after.
func expect(t *testing.T, root string, want ...string) {
	t.Helper()
	var got []string
	for _, p := range Site(root) {
		if p.Fix == "" {
			t.Errorf("sans correction proposée : %+v", p)
		}
		got = append(got, describe(p))
	}
	ok := len(got) == len(want)
	for i := 0; ok && i < len(got); i++ {
		start, rest, _ := strings.Cut(want[i], "…")
		ok = strings.HasPrefix(got[i], start) && strings.Contains(got[i], rest)
	}
	if !ok {
		t.Errorf("problèmes :\n%s\nattendus :\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestValidSites(t *testing.T) {
	expect(t, newSite(t, nil))
	for _, name := range starter.AvailableTemplates() {
		root := filepath.Join(t.TempDir(), name)
		if err := starter.InitProject(name, root); err != nil {
			t.Fatal(err)
		}
		expect(t, root)
	}
}

func TestWritesNothing(t *testing.T) {
	root := newSite(t, nil)
	list := func() (files []string) {
		filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			files = append(files, path)
			return err
		})
		return files
	}
	before := list()
	Site(root)
	if after := list(); len(after) != len(before) {
		t.Errorf("fichiers créés : %v", after)
	}
}

func TestConfig(t *testing.T) {
	expect(t, t.TempDir(), "! site.toml:0 fichier introuvable…--root")
	expect(t, newSite(t, map[string]string{"site.toml": "title = \"Site\"\nbase_url = https\n"}), "! site.toml:2 TOML illisible")
	expect(t, newSite(t, map[string]string{"site.toml": `titre = "Site"
base_url = "example.com"

[build]
output_dir = "content/public"
max_sections = 3

[medias]
jpeg_quality = 120

[[block_styles]]
name = "note"
class = "a"

[[block_styles]]
name = "note"
class = "b"

[autre]
cle = 1
`}),
		"? site.toml:0 le site n'a pas de titre",
		"? site.toml:1 réglage inconnu : titre…« title »",
		"? site.toml:2 base_url",
		"! site.toml:5 output_dir invalide",
		"? site.toml:6 réglage inconnu : build.max_sections…sous [menu]",
		"! site.toml:9 medias.jpeg_quality",
		"! site.toml:15 le bloc « note » est défini deux fois",
		"? site.toml:19 réglage inconnu : autre…supprimer")
}

func TestStructure(t *testing.T) {
	expect(t, newSite(t, map[string]string{
		"site.toml":               "title = \"Site\"\nbase_url = \"https://example.com\"\n[menu]\nmax_sections = 2\n",
		"content/perdue.md":       "+++\ntitle = \"Perdue\"\n+++\n",
		"content/Admin/_index.md": "+++\ntitle = \"Admin\"\n+++\n",
		"content/blog/un/x.md":    "+++\ntitle = \"X\"\n+++\n",
		"content/blog/vu.MD":      "x",
		"content/blog/photo.jpg":  "x",
	}),
		"! content:0 …3 sections, pour 2 au plus",
		"! content/Admin:0 le nom 'Admin' est réservé",
		"? content/blog/photo.jpg:0 fichier ignoré…medias/",
		"? content/blog/un:0 section sans _index.md",
		"! content/blog/un.md:0 la page et la sous-section « un »",
		"! content/blog/vu.MD:0 page ignorée…vu.md",
		"! content/perdue.md:0 page ignorée…content/perdue/_index.md",
	)
	root := newSite(t, nil)
	for _, section := range []string{"blog", "docs"} {
		os.RemoveAll(filepath.Join(root, "content", section))
	}
	expect(t, root, "! content:0 "+ssg.ErrLastSection.Error())
}

func TestRootFiles(t *testing.T) {
	expect(t, newSite(t, map[string]string{
		"racine/robots.txt":  "User-agent: *",
		"racine/docs/a.txt":  "a",
		"racine/feed.xml":    "allowed: this site has no feed",
		"racine/index.html":  "x",
		"templates/404.html": "{{ page.title|unknown }}",
		"content/blog/un.md": "+++\ntitle = \"Un\"\n+++\n\n[a](/robots.txt) [b](/robots2.txt)\n",
	}),
		"! content/blog/un.md:5 lien cassé : /robots2.txt",
		"! racine/docs:0 le build produit déjà « docs »",
		"! racine/index.html:0 le build produit déjà",
		"! templates/404.html:1 template illisible",
	)
}

func TestFrontMatter(t *testing.T) {
	expect(t, newSite(t, map[string]string{
		"content/blog/_index.md": "+++\ntitle = \"Blog\"\nsort_by = \"date\"\ndraft = true\npaginate_by = \"10\"\n+++\n",
		"content/blog/a.md":      "\n+++\ntitle = \"A\"\nauteur = Eve\n+++\n",
		"content/blog/b.md":      "+++\ntitle = \"B\"\n",
		"content/blog/c.md":      "---\ntitle: C\n---\n",
		"content/blog/un.md":     "+++\ntitle = \"Un\"\ndate = \"hier\"\nweight = \"3\"\ndraft = \"true\"\ntags = \"x\"\n+++\n",
		"content/blog/cache.md":  "-",
	}),
		"? content/blog/_index.md:4 draft est sans effet",
		"! content/blog/_index.md:5 paginate_by",
		"! content/blog/a.md:4 page ignorée : TOML illisible",
		"! content/blog/b.md:1 page ignorée : le front matter n'est pas fermé",
		"? content/blog/c.md:0 pas de titre",
		"? content/blog/c.md:0 pas de date",
		"! content/blog/c.md:1 front matter en YAML",
		"! content/blog/un.md:3 date",
		"! content/blog/un.md:4 weight",
		"! content/blog/un.md:5 draft",
		"! content/blog/un.md:6 tags",
	)
}

func TestContentSource(t *testing.T) {
	page := func(source string) string { return "+++\ntitle = \"X\"\ncontent_source = \"" + source + "\"\n+++\n" }
	expect(t, newSite(t, map[string]string{
		"content/blog/a.md": page("blog/b"),
		"content/blog/b.md": page("blog/a"),
		"content/blog/c.md": page("blog/a"), // the mistake is in the others
		"content/blog/d.md": page("guide"),
		"content/blog/e.md": page("blog/cache"),
		"content/blog/f.md": page("_index"),
	}),
		"! content/blog/a.md:3 content_source : le contenu renvoie à lui-même",
		"! content/blog/b.md:3 content_source : le contenu renvoie à lui-même",
		`! content/blog/d.md:3 …"docs/a/guide"`,
		"! content/blog/e.md:3 …brouillon",
	)
}

func TestSchema(t *testing.T) {
	expect(t, newSite(t, map[string]string{
		"content/blog/_schema.toml": `[fields.image]
type = "image"
required = true

[fields.genre]
type = "select"
options = [{ value = "essai", label = "Essai" }, { value = "roman", label = "Roman" }]
default = "essais"

[fields.note]
type = "nombre"
requird = true

[fields.vu]
type = "boolean"
required = true
`,
		"content/blog/un.md":          "+++\ntitle = \"Un\"\ngenre = \"romans\"\nvu = \"oui\"\n+++\n",
		"content/blog/deux.md":        "+++\ntitle = \"Deux\"\nimage = \"foto.png\"\n+++\n",
		"content/blog/trois.md":       "+++\ntitle = \"Trois\"\nimage = \"photo.png\"\ngenre = \"essai\"\nvu = false\n+++\n",
		"content/docs/a/_schema.toml": "",
	}),
		"! content/blog/_schema.toml:8 valeur par défaut…essai",
		"! content/blog/_schema.toml:11 type inconnu : \"nombre\"",
		"? content/blog/_schema.toml:12 propriété inconnue : fields.note.requird…« required »",
		"? content/blog/cache.md:0 le champ « image » est obligatoire",
		`! content/blog/deux.md:3 « image »…"photo.png"`,
		"! content/blog/un.md:0 le champ « image » est obligatoire",
		`! content/blog/un.md:3 « genre »…"roman"`,
		"! content/blog/un.md:4 « vu » n'est pas un booléen",
		"? content/docs/a/_schema.toml:0 fichier ignoré…content/docs/_schema.toml",
	)
}

func TestLinks(t *testing.T) {
	valid := `
[a](@/) [b](@/blog/un) [c](/docs/a/guide/) [d](../../docs/) [e](#titre) [f](https://example.org) [g](/static/plan.pdf)
[h](mailto:a@example.org) [i](/medias/photo.png) ![j](/medias/photo-320w.png) ![k](/medias/photo-thumb.png) [l](/blog/un/#titre)

` + "```\n[x](@/rien) <div>\n:::\n```\n\n`<b>` <https://example.org> <!-- note -->\n"
	expect(t, newSite(t, map[string]string{"content/blog/un.md": "+++\ntitle = \"Un\"\n+++\n" + valid}))

	expect(t, newSite(t, map[string]string{"content/blog/un.md": `+++
title = "Un"
+++

Un [lien](@/blog/une),
[déplacé](@/guide) et [caché](@/blog/cache).

[titre](@/docs/a/guide#fin) [fichier](../docs/a/guide.md) [vide]()

![image](foto.png) ![autre](/medias/rien.png)

[pdf](/static/plans.pdf) [flux](/feed.xml)
`}),
		"! content/blog/un.md:5 lien cassé : @/blog/une…écrire @/blog/un",
		"! content/blog/un.md:6 lien cassé : @/guide…écrire @/docs/a/guide",
		"! content/blog/un.md:6 lien cassé : @/blog/cache est un brouillon",
		"! content/blog/un.md:8 lien cassé : @/docs/a/guide#fin…écrire /docs/a/guide/#fin",
		"! content/blog/un.md:8 lien cassé : ../docs/a/guide.md…écrire @/docs/a/guide",
		"! content/blog/un.md:8 lien sans adresse",
		"! content/blog/un.md:10 image introuvable : foto.png…écrire /medias/photo.png",
		"! content/blog/un.md:10 image introuvable : /medias/rien.png",
		"! content/blog/un.md:12 fichier introuvable : /static/plans.pdf",
		"! content/blog/un.md:12 lien cassé : /feed.xml",
	)
}

func TestAddresses(t *testing.T) {
	expect(t, newSite(t, map[string]string{
		"medias/a_b&c.png": "",
		"content/blog/un.md": `+++
title = "Un"
+++

[a](javascript:x) [b](javascript&colon;x)

<javascript:y> ![c](data:text/html,x) ![d](data:image/png;base64,AA==)

![e](/medias/a\_b&amp;c.png) [f](https://example.org?a=1&amp;b=2)
`}),
		"! content/blog/un.md:5 adresse retirée du site, par sécurité : javascript:x…https://",
		"! content/blog/un.md:5 adresse retirée du site, par sécurité : javascript:x…https://",
		"! content/blog/un.md:7 adresse retirée du site, par sécurité : javascript:y",
		"! content/blog/un.md:7 adresse retirée du site, par sécurité : data:text/html,x",
	)
}

func TestListPages(t *testing.T) {
	expect(t, newSite(t, map[string]string{
		"content/blog/_index.md": "+++\ntitle = \"Blog\"\npaginate_by = 1\n+++\n\n[2](/blog/page/2/) [3](/blog/page/3/)\n",
		"content/blog/deux.md":   "+++\ntitle = \"Deux\"\n+++\n",
	}), "! content/blog/_index.md:6 lien cassé : /blog/page/3/")
}

func TestMarkup(t *testing.T) {
	expect(t, newSite(t, map[string]string{"content/blog/un.md": `+++
title = "Un"
+++

::: note
Un
::: nota
Deux
:::
Trois
:::

a<br>b <!-- note --> <b>c</b>

<p style="text-align: center">jamais fermé

<p style="text-align: center">bien</p>

:::callout bg=bleu txt=#fff border=#123456
Encadré
:::

![x](/medias/photo.png){width="300" align="milieu"}
![x](/medias/photo.png){width="50%" align="center"}

::: note
Pas fermé
`}),
		"! content/blog/un.md:7 le bloc « nota » est dans le bloc « note »",
		"! content/blog/un.md:7 le bloc « nota » n'est pas défini…écrire ::: note",
		"! content/blog/un.md:11 ce ::: ne ferme aucun bloc",
		"! content/blog/un.md:13 HTML retiré du site : <br>",
		"! content/blog/un.md:13 HTML retiré du site : <b>…**texte**",
		"! content/blog/un.md:15 ce texte aligné",
		"! content/blog/un.md:19 encadré : bg=bleu est ignoré",
		"! content/blog/un.md:19 encadré : l'attribut « txt »…écrire text",
		`! content/blog/un.md:23 image : width="300"…300px`,
		`! content/blog/un.md:23 image : align="milieu"`,
		"! content/blog/un.md:26 le bloc « note » n'est pas fermé",
	)
}

func TestTemplates(t *testing.T) {
	expect(t, newSite(t, map[string]string{
		"templates/index.html": "-",
		"templates/base.html":  "a\n{% if x %}\n",
		"templates/blog.html":  "{% extends \"base.html\" %}",
		"templates/docs.html":  "{{ section.title|inconnu }}",
	}),
		"! templates/base.html:…template illisible",
		"! templates/docs.html:1 template illisible",
		"! templates/index.html:0 template introuvable, nécessaire pour la page d'accueil",
	)
	// The mistake only appears when a page is rendered, and is reported once.
	expect(t, newSite(t, map[string]string{
		"templates/page.html": "x\n{% include page.modele %}",
	}), "! templates/page.html:0 échec du rendu de /blog/un/")
}
