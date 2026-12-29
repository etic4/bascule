package server

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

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

func snapshotError(c echo.Context, err error) error {
	status := http.StatusInternalServerError
	if errors.Is(err, snapshot.ErrNotFound) {
		status = http.StatusNotFound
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

// HandleListSnapshots — GET /api/snapshots?limit=N or ?path=X
// With a path, lists the snapshots in which this file changed.
func (s *Server) HandleListSnapshots(c echo.Context) error {
	limit := defaultSnapshotLimit
	if v := c.QueryParam("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "paramètre 'limit' invalide"})
		}
		limit = min(n, maxSnapshotLimit)
	}
	var list []snapshot.Snapshot
	var err error
	if path := c.QueryParam("path"); path != "" {
		list, err = s.snapshots.store.FileHistory(path)
		list = list[:min(limit, len(list))]
	} else {
		list, err = s.snapshots.store.List(limit)
	}
	if err != nil {
		return snapshotError(c, err)
	}
	return c.JSON(http.StatusOK, list)
}

// HandleSnapshotStatus — GET /api/snapshots/status
// Returns the last snapshot and, if the last attempt failed, the reason.
func (s *Server) HandleSnapshotStatus(c echo.Context) error {
	list, err := s.snapshots.store.List(1)
	if err != nil {
		return snapshotError(c, err)
	}
	status := struct {
		Last    *snapshot.Snapshot `json:"last"`
		Error   string             `json:"error"`
		ErrorAt *time.Time         `json:"error_at"`
	}{}
	if len(list) > 0 {
		status.Last = &list[0]
	}
	if reason, at := s.snapshots.failure(); reason != "" {
		status.Error, status.ErrorAt = reason, &at
	}
	return c.JSON(http.StatusOK, status)
}

// HandleCreateSnapshot — POST /api/snapshots
// Without a name, returns the last snapshot if nothing changed since.
func (s *Server) HandleCreateSnapshot(c echo.Context) error {
	var req struct {
		Name string `json:"name"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "JSON invalide"})
	}
	username, _ := c.Get("username").(string)
	snap, created, err := s.snapshots.take(snapshot.KindManual, strings.TrimSpace(req.Name), username)
	if err != nil {
		return snapshotError(c, err)
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	return c.JSON(status, snap)
}

// HandleSnapshotChanges — GET /api/snapshots/:id/changes
func (s *Server) HandleSnapshotChanges(c echo.Context) error {
	id, err := snapshotID(c)
	if err != nil {
		return snapshotError(c, err)
	}
	changes, err := s.snapshots.store.Changes(id)
	if err != nil {
		return snapshotError(c, err)
	}
	return c.JSON(http.StatusOK, changes)
}

// HandleSnapshotPage — GET /api/snapshots/:id/page?path=content/X.md
// Reads a page as it was in a snapshot, without restoring it.
func (s *Server) HandleSnapshotPage(c echo.Context) error {
	id, err := snapshotID(c)
	if err != nil {
		return snapshotError(c, err)
	}
	// Any user may read this: only pages, not the templates or the settings.
	path := c.QueryParam("path")
	if !strings.HasPrefix(path, "content/") || !strings.HasSuffix(path, ".md") {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "le chemin doit désigner une page de content/"})
	}
	data, err := s.snapshots.store.ReadFile(id, path)
	if err != nil {
		return snapshotError(c, err)
	}
	fm, body, err := ssg.ParseFrontMatter(string(data))
	if err != nil {
		return c.JSON(http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, editor.FileContent{
		FrontMatter: fm, Body: body, Hash: fmt.Sprintf("%x", sha256.Sum256(data)),
	})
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
	// Editors restore what they can edit, not the templates or the settings.
	role, _ := c.Get("role").(string)
	if role != "admin" && !strings.HasPrefix(req.Path, "content/") && !strings.HasPrefix(req.Path, "medias/") {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "accès interdit"})
	}
	return s.restore(c, "Restauration "+strings.TrimPrefix(req.Path, "content/"), []string{req.Path},
		func(id int64, author string) (*snapshot.Snapshot, error) {
			return s.snapshots.store.RestoreFile(id, req.Path, author)
		})
}

// HandleRestoreSite — POST /api/snapshots/:id/restore-site (admin only)
func (s *Server) HandleRestoreSite(c echo.Context) error {
	return s.restore(c, "Restauration du site", nil, s.snapshots.store.RestoreSite)
}

func (s *Server) restore(c echo.Context, message string, paths []string, restoreFn func(int64, string) (*snapshot.Snapshot, error)) error {
	id, err := snapshotID(c)
	if err != nil {
		return snapshotError(c, err)
	}
	username, _ := c.Get("username").(string)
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
		return snapshotError(c, err)
	}
	// The templates may have changed.
	if err := s.InitSchema(); err != nil {
		log.Printf("schéma après restauration : %v", err)
	}
	return c.JSON(http.StatusOK, snap)
}

// HandleBackup — GET /api/backup (admin only)
// Downloads a copy of the history, current state included.
func (s *Server) HandleBackup(c echo.Context) error {
	username, _ := c.Get("username").(string)
	if _, _, err := s.snapshots.take(snapshot.KindAuto, "", username); err != nil {
		return snapshotError(c, err)
	}
	dir, err := os.MkdirTemp(filepath.Join(s.ProjectRoot, ".bascule"), "backup-")
	if err != nil {
		return snapshotError(c, err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "snapshots.db")
	if err := s.snapshots.store.Backup(path); err != nil {
		return snapshotError(c, err)
	}
	return c.Attachment(path, "bascule-"+time.Now().Format("2006-01-02-150405")+".db")
}
