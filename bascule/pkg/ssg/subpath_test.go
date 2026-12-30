package ssg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSubpath(t *testing.T) {
	for base, want := range map[string]string{
		"https://test.fr":             "",
		"https://test.fr/":            "",
		"https://test.fr/projet":      "/projet",
		"https://test.fr/projet/":     "/projet",
		"https://test.fr/a/b/":        "/a/b",
		"https://test.fr/été/":        "/%C3%A9t%C3%A9",
		"https://test.fr/projet?x=/y": "/projet",
		"":                            "",
	} {
		if got := (&SiteConfig{BaseURL: base}).Subpath(); got != want {
			t.Errorf("%s: %q, want %q", base, got, want)
		}
	}
}

func TestAddSubpath(t *testing.T) {
	for page, want := range map[string]string{
		`<a href="/">Accueil</a>`:                       `<a href="/p/">Accueil</a>`,
		`<a class=x href='/blog/#fin'>`:                 `<a class=x href='/p/blog/#fin'>`,
		`<A HREF = /blog/ >`:                            `<A HREF = /p/blog/ >`,
		`<img src="/medias/a.jpg" alt="b"/>`:            `<img src="/p/medias/a.jpg" alt="b"/>`,
		`<object data="/a.pdf" type="b">`:               `<object data="/p/a.pdf" type="b">`,
		`<a href="/p/">une section qui s'appelle p</a>`: `<a href="/p/p/">une section qui s'appelle p</a>`,
		`<img srcset="/a-320w.jpg 320w,
 /a.jpg 640w, https://b.fr/c.jpg 2x">`: `<img srcset="/p/a-320w.jpg 320w,
 /p/a.jpg 640w, https://b.fr/c.jpg 2x">`,
		`<img srcset="/a,/b.jpg 1x,/c.jpg 2x">`:            `<img srcset="/p/a,/b.jpg 1x,/p/c.jpg 2x">`,
		`<div style="background:url(/medias/a.jpg)">`:      `<div style="background:url(/p/medias/a.jpg)">`,
		`<div style="background:url(&quot;/a.jpg&quot;)">`: `<div style="background:url(&quot;/p/a.jpg&quot;)">`,
		`<style>a{b:url('/c.png')}</style><p>url(/d)</p>`:  `<style>a{b:url('/p/c.png')}</style><p>url(/d)</p>`,
		`<style>@import "/css/a.css";</style>`:             `<style>@import "/p/css/a.css";</style>`,
	} {
		if got := addSubpath(page, "/p"); got != want {
			t.Errorf("%s\n got %s\nwant %s", page, got, want)
		}
		if got := addSubpath(page, ""); got != page {
			t.Errorf("without a directory, %s became %s", page, got)
		}
	}
}

func TestAddSubpathLeavesTheRest(t *testing.T) {
	for _, page := range []string{
		`<a href="https://test.fr/">`, `<a href="//test.fr/">`, `<a href="#a">`, `<a href="b/">`, `<a href="">`,
		`<a href="mailto:a@b.fr">`, `<img src="data:image/png;base64,/9j/">`,
		`<p title="un exemple : href=/blog/ src='/a'">href="/blog/"</p>`,
		`<pre><code>&lt;a href="/blog/"&gt;</code></pre>`,
		`<!-- <a href="/blog/"> -->`,
		`<script>const a = '<a href="/blog/">';</script>`,
		`<textarea><a href="/blog/"></textarea>`,
		`<div style="background:url(//test.fr/a.jpg)">`,
		`<!DOCTYPE html><P>&eacute; & <br/>` + "\r\n\t<b  class = x >fin", `<a href="/coupé`,
	} {
		if got := addSubpath(page, "/p"); got != page {
			t.Errorf("%q became %q", page, got)
		}
	}
}

func TestBuildInSubpath(t *testing.T) {
	dir := createFullTestSite(t)
	write := func(name, content string) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("site.toml", `title = "Test"
base_url = "https://test.fr/projet/"
[build]
generate_feed = true
`)
	write("css/fond.css", `a { background: url("/medias/fond.png") }`)
	write("static/theme/b.css", `b { background: url(/static/b.png) }`)
	write("static/code.js", `fetch("/medias/a.json")`)
	write("content/blog/lien.md", "+++\ntitle = \"Lien\"\n+++\n\n[Article](@/blog/article) ![](/medias/a.png)\n")
	if err := Build(dir); err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{
		"index.html":           `href="/projet/css/style.css"`,
		"blog/lien/index.html": `href="/projet/blog/article/"`,
		"css/fond.css":         `url("/projet/medias/fond.png")`,
		"static/theme/b.css":   `url(/projet/static/b.png)`,
		"static/code.js":       `fetch("/medias/a.json")`,
		"sitemap.xml":          `<loc>https://test.fr/projet/blog/article/</loc>`,
		"feed.xml":             `src=&#34;/projet/medias/a.png&#34;`,
	} {
		if got := readFileStr(t, filepath.Join(dir, "public", file)); !strings.Contains(got, want) {
			t.Errorf("%s: %s not found in\n%s", file, want, got)
		}
	}
	// The preview is displayed by the admin, at the root of its address.
	page, err := RenderPreview(dir, "blog/article.md", "+++\ntitle = \"A\"\n+++\n")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(page, "/projet/css/") {
		t.Error("the preview must keep the addresses of the admin")
	}
}
