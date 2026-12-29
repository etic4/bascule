package server

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"

	"bascule/pkg/editor"
	"bascule/pkg/snapshot"
	"bascule/pkg/ssg"
)

const (
	defaultSnapshotLimit = 100
	maxSnapshotLimit     = 1000
)

// requireHistory rejects requests when the history could not be opened.
func (s *Server) requireHistory(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		if s.snapshots == nil {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": "historique indisponible"})
		}
		return next(c)
	}
}

var errUnreadablePage = errors.New("page illisible")

func snapshotError(c echo.Context, err error) error {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, snapshot.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, errUnreadablePage):
		status = http.StatusUnprocessableEntity
	}
	return c.JSON(status, map[string]string{"error": err.Error()})
}

// snapshotID reads the :id parameter. An invalid one designates no snapshot.
func snapshotID(c echo.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return 0, snapshot.ErrNotFound
	}
	return id, nil
}

// isPage tells if a file of the site is a page.
func isPage(path string) bool {
	return strings.HasPrefix(path, "content/") && strings.HasSuffix(path, ".md")
}

// snapshotPage returns the page "path" as it was in the snapshot :id.
func (s *Server) snapshotPage(c echo.Context) (editor.FileContent, error) {
	id, err := snapshotID(c)
	if err != nil {
		return editor.FileContent{}, err
	}
	data, err := s.snapshots.store.ReadFile(id, c.QueryParam("path"))
	if err != nil {
		return editor.FileContent{}, err
	}
	fm, body, err := ssg.ParseFrontMatter(string(data))
	if err != nil {
		return editor.FileContent{}, fmt.Errorf("%w : %w", errUnreadablePage, err)
	}
	return editor.FileContent{FrontMatter: fm, Body: body, Hash: fmt.Sprintf("%x", sha256.Sum256(data))}, nil
}

// mayRestore tells who can restore a file: editors restore what they can edit,
// not the templates or the settings.
func mayRestore(role, path string) bool {
	return role == "admin" || strings.HasPrefix(path, "content/") || strings.HasPrefix(path, "medias/")
}

// HandleRestoreFile — POST /api/snapshots/:id/restore-file
func (s *Server) HandleRestoreFile(c echo.Context) error {
	var req struct {
		Path string `json:"path"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "JSON invalide"})
	}
	if req.Path == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "chemin requis"})
	}
	role, _ := c.Get("role").(string)
	if !mayRestore(role, req.Path) {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "accès interdit"})
	}
	id, err := snapshotID(c)
	if err != nil {
		return snapshotError(c, err)
	}
	username, _ := c.Get("username").(string)
	snap, err := s.restore(id, username, "Restauration "+strings.TrimPrefix(req.Path, "content/"), []string{req.Path},
		func(id int64, author string) (*snapshot.Snapshot, error) {
			return s.snapshots.store.RestoreFile(id, req.Path, author)
		})
	if err != nil {
		return snapshotError(c, err)
	}
	return c.JSON(http.StatusOK, snap)
}

// restore puts files back as they were in a snapshot. The state it replaces is
// recorded first.
func (s *Server) restore(id int64, username, message string, paths []string, restoreFn func(int64, string) (*snapshot.Snapshot, error)) (*snapshot.Snapshot, error) {
	var snap *snapshot.Snapshot
	writeFn := func() error {
		// Recorded here, pending changes keep their own authors.
		if _, _, err := s.snapshots.takeLocked(snapshot.KindBeforeRestore, "", username); err != nil {
			return err
		}
		var err error
		snap, err = restoreFn(id, username)
		return err
	}
	if err := s.mutate(username, writeFn, fmt.Sprintf("%s (snapshot %d)", message, id), paths); err != nil {
		return nil, err
	}
	// The templates may have changed.
	if err := s.InitSchema(); err != nil {
		log.Printf("schéma après restauration : %v", err)
	}
	return snap, nil
}
