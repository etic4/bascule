package server

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"bascule/pkg/auth"
	"bascule/pkg/editor"
	"bascule/pkg/media"
	"bascule/pkg/ssg"
)

// --- Auth handlers ---

// HandlePing — POST /api/ping
// Heartbeat client : prolonge la TTL de la session courante.
// Demander une page la prolonge aussi ; RequireAuth ne la touche pas.
func (s *Server) HandlePing(c echo.Context) error {
	token := auth.SessionToken(c)
	if !s.Sessions.Touch(token) {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "session expirée"})
	}
	return c.NoContent(http.StatusNoContent)
}

// HandleChangePassword — PUT /api/me/password (authenticated)
func (s *Server) HandleChangePassword(c echo.Context) error {
	var req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "JSON invalide"})
	}
	if req.NewPassword == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "nouveau mot de passe requis"})
	}

	username, _ := c.Get("username").(string)
	user := s.Users.FindUser(username)
	if user == nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "utilisateur introuvable"})
	}

	// Not 401, which means that the session is closed.
	if !auth.VerifyPassword(user.Hash, req.CurrentPassword) {
		return c.JSON(http.StatusUnprocessableEntity, map[string]string{"error": "mot de passe actuel incorrect"})
	}

	err := s.Users.ChangePassword(username, req.NewPassword)
	if errors.Is(err, auth.ErrPasswordTooLong) {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

// --- Content handlers ---

type writeFileRequest struct {
	Path        string         `json:"path"`
	FrontMatter map[string]any `json:"front_matter"`
	Body        string         `json:"body"`
	// Of the file when it was opened, empty if it did not exist. Without it, the
	// file is written whatever it contains.
	ExpectedHash *string `json:"expected_hash"`
}

// HandleWriteFile — POST /api/content/write
func (s *Server) HandleWriteFile(c echo.Context) error {
	var req writeFileRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "JSON invalide"})
	}
	username, _ := c.Get("username").(string)

	writeFn := func() error {
		switch {
		case req.ExpectedHash == nil:
			return editor.WriteFile(s.ProjectRoot, req.Path, req.FrontMatter, req.Body)
		case *req.ExpectedHash == "":
			return editor.WriteNewFile(s.ProjectRoot, req.Path, req.FrontMatter, req.Body)
		}
		return editor.WriteFileChecked(s.ProjectRoot, req.Path, *req.ExpectedHash, req.FrontMatter, req.Body)
	}
	err := s.mutate(username, writeFn, fmt.Sprintf("Modification %s", req.Path),
		[]string{filepath.Join("content", req.Path)})
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": errPageGone})
		}
		if errors.Is(err, editor.ErrConflict) {
			return c.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	newHash, _ := editor.ComputeFileHash(s.ProjectRoot, req.Path)
	return c.JSON(http.StatusOK, map[string]string{"status": "ok", "hash": newHash})
}

// HandleCheckSlug — GET /api/content/check-slug?section=X&slug=Y
func (s *Server) HandleCheckSlug(c echo.Context) error {
	section := c.QueryParam("section")
	slug := c.QueryParam("slug")
	exists := editor.CheckSlugExists(s.ProjectRoot, section, slug)
	return c.JSON(http.StatusOK, map[string]bool{"exists": exists})
}

// HandleDeleteContent — DELETE /api/content/*
func (s *Server) HandleDeleteContent(c echo.Context) error {
	path := c.Param("*")
	if path == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "chemin requis"})
	}
	username, _ := c.Get("username").(string)

	writeFn := func() error {
		return editor.DeleteContent(s.ProjectRoot, path)
	}
	err := s.mutate(username, writeFn, fmt.Sprintf("Suppression %s", path),
		[]string{filepath.Join("content", path)})
	if errors.Is(err, ssg.ErrLastSection) {
		return c.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
	}
	if errors.Is(err, fs.ErrNotExist) {
		return c.JSON(http.StatusNotFound, map[string]string{"error": errPageGone})
	}
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

// HandleBuild — POST /api/build (in-process, no subprocess)
func (s *Server) HandleBuild(c echo.Context) error {
	username, _ := c.Get("username").(string)
	s.snapshots.beforePublish(username)
	if err := ssg.Build(s.ProjectRoot); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	// Refresh schema after build
	s.InitSchema()
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

// pendingPage is a page changed since the last publication.
type pendingPage struct {
	Path    string // in content/
	ModTime time.Time
}

// pendingPages returns the time of the last publication, zero if there was
// none, and the pages changed since. The youngest .html of the output directory
// marks the last publication, because each one writes all of them again. Drafts
// are left out: publishing would change nothing for them.
func (s *Server) pendingPages() (lastPublish time.Time, pages []pendingPage, err error) {
	config, err := ssg.ReadSiteConfig(s.ProjectRoot)
	if err != nil {
		return time.Time{}, nil, err
	}
	outputDir := filepath.Join(s.ProjectRoot, config.Build.OutputDir)
	contentDir := filepath.Join(s.ProjectRoot, "content")

	filepath.WalkDir(outputDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".html") {
			return nil
		}
		if info, err := d.Info(); err == nil && info.ModTime().After(lastPublish) {
			lastPublish = info.ModTime()
		}
		return nil
	})

	filepath.WalkDir(contentDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".md") {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		mtime := info.ModTime()
		if !lastPublish.IsZero() && !mtime.After(lastPublish) {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		fm, _, err := ssg.ParseFrontMatter(string(raw))
		if err == nil {
			if draft, ok := fm["draft"].(bool); ok && draft {
				return nil
			}
		}
		rel, _ := filepath.Rel(contentDir, path)
		pages = append(pages, pendingPage{Path: filepath.ToSlash(rel), ModTime: mtime})
		return nil
	})

	return lastPublish, pages, nil
}

type previewRequest struct {
	Path        string         `json:"path"`
	FrontMatter map[string]any `json:"front_matter"`
	Markdown    string         `json:"markdown"`
}

// HandlePreview — POST /api/preview (in-memory render)
func (s *Server) HandlePreview(c echo.Context) error {
	var req previewRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "JSON invalide"})
	}

	raw, err := ssg.SerializeFrontMatter(req.FrontMatter, req.Markdown)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	html, err := ssg.RenderPreview(s.ProjectRoot, req.Path, raw)
	if errors.Is(err, ssg.ErrNotAPage) {
		return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	}
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.HTML(http.StatusOK, html)
}

// --- Media handlers ---

// HandleListMedias — GET /api/medias
func (s *Server) HandleListMedias(c echo.Context) error {
	medias, err := media.ListMedias(s.ProjectRoot)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, medias)
}

// HandleUploadMedia — POST /api/medias (multipart upload)
func (s *Server) HandleUploadMedia(c echo.Context) error {
	file, err := c.FormFile("file")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "fichier requis"})
	}
	username, _ := c.Get("username").(string)
	info, err := s.saveMedia(username, file)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, info)
}

// HandleEditMedia — POST /api/medias/:filename/edit
func (s *Server) HandleEditMedia(c echo.Context) error {
	filename := c.Param("filename")
	if !validMediaName(filename) {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "nom de fichier invalide"})
	}

	var req media.EditRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "requête invalide"})
	}

	mediaConfig, published, err := s.loadMediaConfig()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	username, _ := c.Get("username").(string)
	info, err := s.writeMedia(username, "Édition média", func() (*media.MediaInfo, error) {
		return media.EditImage(s.ProjectRoot, published, filename, req, mediaConfig)
	})
	if errors.Is(err, media.ErrImpossibleEdit) {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	if errors.Is(err, fs.ErrNotExist) {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "fichier introuvable"})
	}
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, info)
}

// --- Helpers ---

// errPageGone tells that a page was deleted since it was opened.
const errPageGone = "cette page n'existe plus"

// loadMediaConfig returns the media settings, and the directory where the
// variants are published.
func (s *Server) loadMediaConfig() (config media.Config, published string, err error) {
	site, err := ssg.ReadSiteConfig(s.ProjectRoot)
	if err != nil {
		return media.Config{}, "", err
	}
	// The variants must not be written over the sources.
	if err := ssg.CheckOutputDir(s.ProjectRoot, site); err != nil {
		return media.Config{}, "", err
	}
	return site.MediaConfig(), filepath.Join(s.ProjectRoot, site.Build.OutputDir, "medias"), nil
}

// mutate runs a write operation on the site files, one at a time, records it
// in the activity log and schedules a snapshot.
func (s *Server) mutate(username string, writeFn func() error, message string, paths []string) error {
	return s.mutateNamed(username, func() (string, []string, error) { return message, paths, writeFn() })
}

// mutateNamed is mutate when the operation itself decides what to record.
func (s *Server) mutateNamed(username string, writeFn func() (message string, paths []string, err error)) error {
	s.filesMu.Lock()
	defer s.filesMu.Unlock()
	// Even on error, something may have been written.
	defer s.snapshots.changed(username)
	message, paths, err := writeFn()
	if err == nil {
		s.snapshots.record(username, message, paths)
	}
	return err
}
