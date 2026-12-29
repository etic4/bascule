package server

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"bascule/pkg/snapshot"
)

// historyPage is the data of the "history" page.
type historyPage struct {
	Unavailable bool
	Snapshots   []snapshot.Snapshot
	More        int    // number of snapshots to ask for to see more, 0 if there are no more
	Last        int64  // the oldest one displayed
	Error       string // from the history
	Message     string // key of a text, about what the user just did
	Date        time.Time
	Path        string
}

// pageHistory — GET /admin/history?limit=N
func (s *Server) pageHistory(c echo.Context) error {
	return s.renderHistory(c, http.StatusOK, nil)
}

func (s *Server) renderHistory(c echo.Context, status int, failure error) error {
	if s.snapshots == nil {
		return s.renderPage(c, http.StatusServiceUnavailable, "history", historyPage{Unavailable: true})
	}
	limit := defaultSnapshotLimit
	if n, err := strconv.Atoi(c.QueryParam("limit")); err == nil && n > 0 {
		limit = min(n, maxSnapshotLimit)
	}
	list, err := s.snapshots.store.List(limit)
	if err != nil {
		status, failure = http.StatusInternalServerError, err
	}
	data := historyPage{Snapshots: list}
	if len(list) == limit && limit < maxSnapshotLimit {
		data.More, data.Last = limit+defaultSnapshotLimit, list[limit-1].ID
	}
	if failure != nil {
		data.Error = failure.Error()
	} else {
		s.historyMessage(c, &data)
	}
	return s.renderPage(c, status, "history", data)
}

// historyMessage sets the message asked by the address: ?ok=<key>. What it
// mentions must exist, so that a link cannot display anything it likes.
func (s *Server) historyMessage(c echo.Context, data *historyPage) {
	switch key := c.QueryParam("ok"); key {
	case "snapshot_taken", "snapshot_nothing_new":
		data.Message = key
	case "history_site_restored":
		id, _ := strconv.ParseInt(c.QueryParam("snapshot"), 10, 64)
		if snap, err := s.snapshots.store.Get(id); err == nil {
			data.Message, data.Date = key, snap.CreatedAt
		}
	case "history_file_restored":
		path := c.QueryParam("path")
		if list, err := s.snapshots.store.FileHistory(path); err == nil && len(list) > 0 {
			data.Message, data.Path = key, path
		}
	}
}

// takeNamedSnapshot — POST /admin/history
func (s *Server) takeNamedSnapshot(c echo.Context) error {
	if s.snapshots == nil {
		return s.renderHistory(c, http.StatusServiceUnavailable, nil)
	}
	username, _ := c.Get("username").(string)
	_, created, err := s.snapshots.take(snapshot.KindManual, strings.TrimSpace(c.FormValue("name")), username)
	if err != nil {
		return s.renderHistory(c, http.StatusInternalServerError, err)
	}
	message := "snapshot_nothing_new"
	if created {
		message = "snapshot_taken"
	}
	return c.Redirect(http.StatusSeeOther, "/admin/history?ok="+message)
}

// restoreSite — POST /admin/history/restore (admin only)
func (s *Server) restoreSite(c echo.Context) error {
	if s.snapshots == nil {
		return s.renderHistory(c, http.StatusServiceUnavailable, nil)
	}
	id, _ := strconv.ParseInt(c.FormValue("id"), 10, 64)
	username, _ := c.Get("username").(string)
	if _, err := s.restore(id, username, "Restauration du site", nil, s.snapshots.store.RestoreSite); err != nil {
		return s.renderHistory(c, http.StatusInternalServerError, err)
	}
	return c.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/history?ok=history_site_restored&snapshot=%d", id))
}

// changedFile is a file changed by a snapshot, with the address of its versions.
type changedFile struct {
	snapshot.Change
	SnapshotID int64
}

// partSnapshotChanges — GET /admin/snapshots/:id/changes
func (s *Server) partSnapshotChanges(c echo.Context) error {
	id, err := snapshotID(c)
	if err != nil {
		return snapshotError(c, err)
	}
	changes, err := s.snapshots.store.Changes(id)
	if err != nil {
		return snapshotError(c, err)
	}
	files := make([]changedFile, len(changes))
	for i, change := range changes {
		files[i] = changedFile{change, id}
	}
	return s.UI.RenderPart(c.Response(), c.Request(), http.StatusOK, "history", "snapshot-changes", files)
}
