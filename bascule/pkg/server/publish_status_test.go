package server

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// pending returns the pages to publish, by their path.
func (c *apiClient) pending() []string {
	c.t.Helper()
	_, pages, err := c.srv.pendingPages()
	if err != nil {
		c.t.Fatal(err)
	}
	var paths []string
	for _, page := range pages {
		paths = append(paths, page.Path)
	}
	return paths
}

// touch sets when a file of the site was modified.
func (c *apiClient) touch(path string, at time.Time) {
	c.t.Helper()
	if err := os.Chtimes(filepath.Join(c.dir, path), at, at); err != nil {
		c.t.Fatal(err)
	}
}

func TestPendingPagesNeverPublished(t *testing.T) {
	c := newAPIClient(t)
	lastPublish, _, err := c.srv.pendingPages()
	if err != nil || !lastPublish.IsZero() {
		t.Errorf("jamais publié : %v, %v", lastPublish, err)
	}
	if got := c.pending(); len(got) != 2 {
		t.Errorf("toutes les pages sont à publier : %v", got)
	}
}

func TestPendingPagesSincePublication(t *testing.T) {
	c := newAPIClient(t)
	c.writePage("blog/secret.md", "+++\ntitle = \"Secret\"\ndraft = true\n+++\nCaché.")
	c.call("POST", "/api/build", "", 200)
	if got := c.pending(); len(got) != 0 {
		t.Errorf("tout vient d'être publié : %v", got)
	}

	future := time.Now().Add(time.Hour)
	c.touch("content/blog/secret.md", future)
	if got := c.pending(); len(got) != 0 {
		t.Errorf("un brouillon n'est pas à publier : %v", got)
	}
	c.touch("content/blog/article.md", future)
	if got := c.pending(); len(got) != 1 || got[0] != "blog/article.md" {
		t.Errorf("seule la page modifiée est à publier : %v", got)
	}
}

func TestLastPublicationIsTheYoungestPage(t *testing.T) {
	c := newAPIClient(t)
	c.call("POST", "/api/build", "", 200)
	past := time.Now().Add(-3 * time.Hour)
	for _, path := range []string{"public/blog/index.html", "public/blog/article/index.html"} {
		c.touch(path, past)
	}
	latest := time.Now().Add(time.Hour).Truncate(time.Second)
	c.touch("public/index.html", latest)
	if got, _, err := c.srv.pendingPages(); err != nil || !got.Equal(latest) {
		t.Errorf("dernière publication : %v, attendu %v (%v)", got, latest, err)
	}
}
