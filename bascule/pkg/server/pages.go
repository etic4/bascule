package server

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"bascule/pkg/auth"
	"bascule/pkg/editor"
	"bascule/pkg/snapshot"
	"bascule/pkg/ssg"
)

// registerPages registers the pages of the admin, rendered by the server.
func (s *Server) registerPages(e *echo.Echo) {
	e.GET("/admin", func(c echo.Context) error { return c.Redirect(http.StatusSeeOther, "/admin/") })
	g := e.Group("/admin")
	g.GET("/static/*", func(c echo.Context) error {
		s.UI.Static(c.Response(), c.Request(), c.Param("*"))
		return nil
	})
	g.GET("/*", echo.NotFoundHandler)
	g.GET("/login", s.pageLogin)
	g.POST("/login", s.login)
	g.POST("/logout", s.logout)
	g.GET("/setup", s.pageSetup)
	g.POST("/setup", s.setup)

	pages := g.Group("", s.requireLogin)
	pages.GET("/", s.pageDashboard)
	pages.GET("/edit", s.pageEdit)
	pages.GET("/activity", s.pageActivity)
	pages.GET("/history", s.pageHistory)
	pages.POST("/history", s.takeNamedSnapshot)
	pages.GET("/medias", s.pageMedias)
	pages.GET("/preferences", s.pagePreferences)
	pages.POST("/preferences", s.savePreferences)

	admin := pages.Group("", auth.RequireRole("admin"))
	admin.POST("/history/restore", s.restoreSite)
	admin.GET("/users", s.pageUsers)
	admin.POST("/users", s.createUser)
	admin.POST("/users/delete", s.deleteUser)

	// Parts of pages, asked by the scripts
	parts := g.Group("", auth.RequireAuth(s.Sessions))
	parts.POST("/content", s.createContent)
	parts.POST("/content/reorder", s.reorderContent)
	parts.GET("/edit/links", s.partLinkTargets)
	parts.GET("/content/fields", s.partNewFields)
	parts.GET("/edit/source", s.contentSource)
	parts.GET("/edit/state", s.partEditState)
	parts.GET("/edit/problems", s.partProblems)
	parts.GET("/medias/list", s.partMedias)
	parts.POST("/medias", s.uploadMedias)
	parts.POST("/medias/delete", s.deleteMedia)
	parts.GET("/snapshot-status", s.partSnapshotStatus)
	parts.POST("/snapshots", s.partTakeSnapshot)
	parts.GET("/snapshots/:id/changes", s.partSnapshotChanges, s.requireHistory)
	parts.GET("/snapshots/:id/version", s.partVersion, s.requireHistory)
	parts.GET("/history/versions", s.partVersions, s.requireHistory)
}

// requireLogin sends visitors without a session to the login screen. Asking
// for a page extends the session.
func (s *Server) requireLogin(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		token := auth.SessionToken(c)
		session := s.Sessions.Validate(token)
		if session == nil || !s.Sessions.Touch(token) {
			return c.Redirect(http.StatusSeeOther, "/admin/login")
		}
		c.Set("username", session.Username)
		c.Set("role", session.Role)
		return next(c)
	}
}

// page is the data of the layout, common to all pages.
type page struct {
	Active   string // current entry of the menu
	Username string
	IsAdmin  bool
	contentMenu
	Snapshot snapshotStatus
	Data     any // data of the page itself
}

func (s *Server) renderPage(c echo.Context, status int, name string, data any) error {
	username, _ := c.Get("username").(string)
	role, _ := c.Get("role").(string)
	p := page{Active: name, Username: username, IsAdmin: role == "admin", Snapshot: s.snapshotStatus(), Data: data}
	current := ""
	if name == "editor" {
		current = c.QueryParam("path")
	}
	p.contentMenu = s.contentMenu(current)
	return s.UI.Render(c.Response(), c.Request(), status, name, p)
}

// --- Content tree of the sidebar ---

// contentMenu is the data of the "content-tree" template.
type contentMenu struct {
	Tree        []treeNode
	TreeErr     error
	MaxSections int // limit of the main menu when it is reached, otherwise 0
}

// contentMenu returns the content of the site; current is the file being edited.
func (s *Server) contentMenu(current string) contentMenu {
	var menu contentMenu
	menu.Tree, menu.TreeErr = s.contentTree(current)
	names, err := ssg.SectionNames(s.ProjectRoot)
	config, configErr := ssg.ReadSiteConfig(s.ProjectRoot)
	if err == nil && configErr == nil && config.MenuIsFull(len(names)) {
		menu.MaxSections = config.Menu.MaxSections
	}
	return menu
}

// treeNode is a section or a page in the sidebar.
type treeNode struct {
	Key      string // identifies the section when it is unfolded: "blog/2026"
	Title    string
	Path     string // file to edit, in content/
	Home     bool
	Draft    bool
	Active   bool
	Count    int // pages of the section
	Pending  int // pages changed since the last publication, itself included
	Pages    []treeNode
	Sections []treeNode
}

// EditURL is the address of the editor for this page.
func (n treeNode) EditURL() string { return editURL(n.Path) }

func editURL(path string) string { return "/admin/edit?path=" + url.QueryEscape(path) }

// contentTree returns the content of the site; current is the file being edited.
func (s *Server) contentTree(current string) ([]treeNode, error) {
	content, err := editor.ListContent(s.ProjectRoot)
	if err != nil {
		return nil, err
	}
	_, changed, err := s.pendingPages()
	if err != nil {
		return nil, err
	}
	pending := map[string]bool{}
	for _, page := range changed {
		pending[page.Path] = true
	}

	var convert func(node editor.ContentNode, parent string) treeNode
	convert = func(node editor.ContentNode, parent string) treeNode {
		n := treeNode{
			Key: parent + node.Name, Title: node.Title, Path: node.Path,
			Home: node.Path == "_index.md", Draft: node.Draft,
		}
		if n.Title == "" {
			n.Title = node.Name
		}
		if node.IsSection && !n.Home {
			n.Path = strings.TrimSuffix(node.Path, "/") + "/_index.md"
			n.Active = strings.HasPrefix(current, n.Key+"/")
		} else {
			n.Active = current == n.Path
		}
		if pending[n.Path] {
			n.Pending = 1
		}
		for _, child := range node.Children {
			c := convert(child, n.Key+"/")
			n.Pending += c.Pending
			if child.IsSection {
				n.Sections = append(n.Sections, c)
			} else {
				n.Pages = append(n.Pages, c)
			}
		}
		n.Count = len(n.Pages)
		return n
	}
	tree := make([]treeNode, 0, len(content))
	for _, node := range content {
		tree = append(tree, convert(node, ""))
	}
	return tree, nil
}

// --- Snapshots, at the bottom of the sidebar ---

type snapshotStatus struct {
	Unavailable bool // the history could not be opened
	Last        *snapshot.Snapshot
	Error       string // why the last attempt failed
	ErrorAt     time.Time
	Message     string // key of a message about what the user just asked
}

func (s *Server) snapshotStatus() snapshotStatus {
	if s.snapshots == nil {
		return snapshotStatus{Unavailable: true}
	}
	var status snapshotStatus
	status.Error, status.ErrorAt = s.snapshots.failure()
	list, err := s.snapshots.store.List(1)
	if err != nil {
		status.Error, status.ErrorAt = err.Error(), time.Now()
	}
	if len(list) > 0 {
		status.Last = &list[0]
	}
	return status
}

func (s *Server) partSnapshotStatus(c echo.Context) error {
	return s.UI.RenderPart(c.Response(), c.Request(), http.StatusOK, "dashboard", "snapshot-status", s.snapshotStatus())
}

func (s *Server) partTakeSnapshot(c echo.Context) error {
	message := ""
	if s.snapshots != nil {
		username, _ := c.Get("username").(string)
		// A failure is part of the status.
		if _, created, err := s.snapshots.take(snapshot.KindManual, "", username); created {
			message = "snapshot_taken"
		} else if err == nil {
			message = "snapshot_nothing_new"
		}
	}
	status := s.snapshotStatus()
	status.Message = message
	return s.UI.RenderPart(c.Response(), c.Request(), http.StatusOK, "dashboard", "snapshot-status", status)
}
