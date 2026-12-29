package server

import (
	"fmt"
	"strings"
	"testing"
)

func TestHistoryPage(t *testing.T) {
	c := newSnapshotClient(t, manualTiming)
	c.save("un")
	post := func(form, message string) string {
		t.Helper()
		req := authedRequest("POST", "/admin/history", form, c.token)
		rec := c.record(req, 303)
		html := c.get(rec.Header().Get("Location"), "", 200).Body.String()
		contains(t, html, message)
		return html
	}
	html := post("name=+avant+<b>+", "Snapshot enregistré")
	contains(t, html, "avant &lt;b&gt;", "Remettre tout le site dans l&#39;état du")
	post("name=", "Rien de nouveau")

	if html := c.asEditor().get("/admin/history", "", 200).Body.String(); strings.Contains(html, "/admin/history/restore") {
		t.Error("un éditeur ne restaure pas le site")
	}
}

func TestHistoryMessagesOnlyMentionWhatExists(t *testing.T) {
	c := newSnapshotClient(t, manualTiming)
	id := c.snapshotList()[0].ID
	contains(t, c.get("/admin/history?ok=history_file_restored&path=content/blog/article.md", "", 200).Body.String(), "content/blog/article.md restauré")
	contains(t, c.get(fmt.Sprintf("/admin/history?ok=history_site_restored&snapshot=%d", id), "", 200).Body.String(), "Site remis dans")
	for _, query := range []string{"ok=history_file_restored&path=Appelez+le+0800", "ok=history_site_restored&snapshot=999", "ok=login_error", "ok=Bonjour"} {
		if html := c.get("/admin/history?"+query, "", 200).Body.String(); strings.Contains(html, "snapshot-message") {
			t.Errorf("message affiché pour %s", query)
		}
	}
}

func TestHistoryShowsMore(t *testing.T) {
	c := newSnapshotClient(t, manualTiming)
	c.snapshot("un", 201)
	c.snapshot("deux", 201)
	list := c.snapshotList()
	contains(t, c.get("/admin/history?limit=2", "", 200).Body.String(),
		fmt.Sprintf(`href="/admin/history?limit=102#snapshot-%d"`, list[1].ID))
	if html := c.get("/admin/history", "", 200).Body.String(); strings.Contains(html, "snapshot-more") {
		t.Error("il n'y a rien de plus à voir")
	}
}

func TestHistoryReportsFailures(t *testing.T) {
	c := newSnapshotClient(t, manualTiming)
	contains(t, string(c.call("POST", "/admin/history/restore", "id=999", 500)), "introuvable")
	contains(t, newAPIClient(t).get("/admin/history", "", 503).Body.String(), "Historique indisponible")
}

func TestActivityPage(t *testing.T) {
	c := newSnapshotClient(t, manualTiming)
	for i := range 12 {
		c.save(fmt.Sprint(i))
	}
	count := func(path string) int {
		return strings.Count(c.get(path, "", 200).Body.String(), `class="activity-entry"`)
	}
	if first, all := count("/admin/activity"), count("/admin/activity?all"); first != 10 || all != 12 {
		t.Errorf("%d puis %d entrées", first, all)
	}
}
