package server

import (
	"reflect"
	"slices"
	"testing"

	"bascule/pkg/snapshot"
)

func (c *apiClient) activity() []snapshot.Activity {
	c.t.Helper()
	return decode[[]snapshot.Activity](c.t, c.call("GET", "/api/activity", "", 200))
}

func TestActivityFollowsChanges(t *testing.T) {
	c := newSnapshotClient(t, snapshotTiming{quiet: never, max: never, check: never, prune: never})
	c.call("POST", "/api/content/section", `{"slug":"docs","title":"Docs","weight":2}`, 200)
	c.call("POST", "/api/content/section", `{"slug":"guide","title":"Guide","weight":1,"parent":"docs"}`, 200)
	c.call("POST", "/api/content/page", `{"section":"docs","slug":"debut","title":"Début","weight":1}`, 200)
	c.call("POST", "/api/content/page", `{"section":"docs","slug":"debut","title":"Doublon","weight":1}`, 500)
	c.save("un")
	c.upload("ma photo.png", pngBytes(t, 40, 20))
	c.call("POST", "/api/medias/ma-photo.png/edit", `{"rotate":90}`, 200)
	c.call("POST", "/api/medias/ma-photo.png/edit", `{"rotate":90,"save_as":"ma copie.png"}`, 200)
	c.call("DELETE", "/api/medias/ma-photo.png", "", 200)
	c.call("DELETE", "/api/medias/ma-photo.png", "", 404)
	c.call("DELETE", "/api/content/docs/", "", 200)

	want := [][2]string{
		{"Création section docs", "content/docs/_index.md"},
		{"Création sous-section docs/guide", "content/docs/guide/_index.md"},
		{"Création page docs/debut", "content/docs/debut.md"},
		{"Modification blog/article.md", "content/blog/article.md"},
		{"Upload média ma-photo.png", "medias/ma-photo.png"},
		{"Édition média ma-photo.png", "medias/ma-photo.png"},
		{"Édition média ma-copie.png", "medias/ma-copie.png"},
		{"Suppression média ma-photo.png", "medias/ma-photo.png"},
		{"Suppression docs/", "content/docs"},
	}
	var got [][2]string
	for _, a := range c.activity() {
		if a.Author != "admin" || a.Date.IsZero() || len(a.Files) != 1 {
			t.Fatalf("entrée inattendue : %+v", a)
		}
		got = append(got, [2]string{a.Message, a.Files[0]})
	}
	slices.Reverse(got)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("journal = %q\nattendu %q", got, want)
	}
}

func TestActivityUnavailableWithoutHistory(t *testing.T) {
	newAPIClient(t).call("GET", "/api/activity", "", 503)
}

func TestActivityOnGitSite(t *testing.T) {
	c := newSnapshotClient(t, snapshotTiming{quiet: never, max: never, check: never, prune: never})
	c.useGit()
	c.save("un")
	if got := c.git("log", "-1", "--format=%s"); got != "Modification blog/article.md par admin" {
		t.Errorf("le commit doit garder son auteur : %q", got)
	}
	if list := c.activity(); len(list) != 1 || list[0].Message != "Modification blog/article.md" {
		t.Errorf("journal inattendu : %+v", list)
	}
}
