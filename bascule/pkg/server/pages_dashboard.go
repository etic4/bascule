package server

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"bascule/pkg/editor"
	"bascule/pkg/snapshot"
)

// activityLog is the data of the "activity" template.
type activityLog struct {
	Entries     []activityEntry
	Unavailable bool
}

type activityEntry struct {
	snapshot.Activity
	Shown []activityFile // the first ones
	More  int            // number of files not shown
}

type activityFile struct {
	Name string
	URL  string // editor of the page, if it is one
}

// recentActivity returns the last changes, newest first.
func (s *Server) recentActivity(limit int) activityLog {
	if s.snapshots == nil {
		return activityLog{Unavailable: true}
	}
	list, err := s.snapshots.store.RecentActivity(limit)
	if err != nil {
		return activityLog{Unavailable: true}
	}
	const shown = 3
	var log activityLog
	for _, activity := range list {
		entry := activityEntry{Activity: activity, More: max(0, len(activity.Files)-shown)}
		for _, name := range activity.Files[:min(shown, len(activity.Files))] {
			file := activityFile{Name: name}
			if page, ok := strings.CutPrefix(name, "content/"); ok && strings.HasSuffix(name, ".md") {
				file = activityFile{Name: page, URL: editURL(page)}
			}
			entry.Shown = append(entry.Shown, file)
		}
		log.Entries = append(log.Entries, entry)
	}
	return log
}

// pageDashboard — GET /admin/
func (s *Server) pageDashboard(c echo.Context) error {
	data := struct {
		Sections, Pages int
		Activity        activityLog
	}{Activity: s.recentActivity(3)}
	// An unreadable content is reported by the sidebar.
	content, _ := editor.ListContent(s.ProjectRoot)
	data.Sections, data.Pages = countContent(content)
	return s.renderPage(c, http.StatusOK, "dashboard", data)
}

// countContent counts the sub-sections as sections, and leaves out the home page.
func countContent(nodes []editor.ContentNode) (sections, pages int) {
	for _, node := range nodes {
		switch {
		case node.IsSection:
			inside, pagesInside := countContent(node.Children)
			sections += 1 + inside
			pages += pagesInside
		case node.Path != "_index.md":
			pages++
		}
	}
	return sections, pages
}

// pageActivity — GET /admin/activity
func (s *Server) pageActivity(c echo.Context) error {
	const shown = 10
	data := struct {
		Activity activityLog
		More     bool
	}{Activity: s.recentActivity(20)}
	if len(data.Activity.Entries) > shown && !c.QueryParams().Has("all") {
		data.Activity.Entries = data.Activity.Entries[:shown]
		data.More = true
	}
	return s.renderPage(c, http.StatusOK, "activity", data)
}
