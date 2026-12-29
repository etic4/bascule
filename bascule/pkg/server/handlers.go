package server

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"bascule/pkg/auth"
	"bascule/pkg/editor"
	"bascule/pkg/git"
	"bascule/pkg/media"
	"bascule/pkg/ssg"
)

// --- Auth handlers ---

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// HandleLogin — POST /api/login
func (s *Server) HandleLogin(c echo.Context) error {
	var req loginRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "JSON invalide"})
	}
	if req.Username == "" || req.Password == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "identifiants requis"})
	}

	user := s.Users.FindUser(req.Username)
	if user == nil || !auth.VerifyPassword(user.Hash, req.Password) {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "identifiants invalides"})
	}

	// Single-session lock: refuse login if any session is already active.
	// Refus systématique, même pour le même user — l'ancienne session
	// expirera naturellement via heartbeat (≤ TTL sans ping).
	// loginMu sérialise check + create pour garantir l'atomicité sous
	// requêtes concurrentes. Unlock explicite avant le git pull (I/O
	// réseau potentiellement lente) pour ne pas bloquer les logins suivants.
	s.loginMu.Lock()
	if other, since, locked := s.Sessions.HasAnyActiveSession(); locked {
		s.loginMu.Unlock()
		return c.JSON(http.StatusLocked, map[string]any{
			"error": "session_occupee",
			"user":  other,
			"since": since.Format(time.RFC3339),
		})
	}
	token, err := s.Sessions.Create(user.Username, user.Role)
	s.loginMu.Unlock()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "erreur création session"})
	}

	// Git pull on login
	if s.GitOps != nil {
		if err := s.GitOps.Pull(); err != nil {
			log.Printf("git pull au login : %v", err)
		}
	}

	return c.JSON(http.StatusOK, map[string]string{
		"token":    token,
		"username": user.Username,
		"role":     user.Role,
	})
}

// HandleLogout — POST /api/logout
func (s *Server) HandleLogout(c echo.Context) error {
	token := auth.ExtractToken(c)
	if token != "" {
		s.Sessions.Delete(token)
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

// HandlePing — POST /api/ping
// Heartbeat client : prolonge la TTL de la session courante.
// Seule voie de prolongation — RequireAuth ne touche pas la session.
func (s *Server) HandlePing(c echo.Context) error {
	token := auth.ExtractToken(c)
	if !s.Sessions.Touch(token) {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "session expirée"})
	}
	return c.NoContent(http.StatusNoContent)
}

// HandleMe — GET /api/me
func (s *Server) HandleMe(c echo.Context) error {
	username, _ := c.Get("username").(string)
	role, _ := c.Get("role").(string)
	return c.JSON(http.StatusOK, map[string]string{
		"username": username,
		"role":     role,
	})
}

// HandleCreateUser — POST /api/users (admin only)
func (s *Server) HandleCreateUser(c echo.Context) error {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "JSON invalide"})
	}
	if req.Username == "" || req.Password == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "username et password requis"})
	}
	if req.Role == "" {
		req.Role = "editor"
	}
	if req.Role != "admin" && req.Role != "editor" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "rôle invalide (admin ou editor)"})
	}

	if err := s.Users.CreateUser(req.Username, req.Password, req.Role); err != nil {
		return c.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, map[string]string{"status": "ok"})
}

// HandleListUsers — GET /api/users (admin only)
func (s *Server) HandleListUsers(c echo.Context) error {
	return c.JSON(http.StatusOK, s.Users.ListUsers())
}

// HandleDeleteUser — DELETE /api/users/:username (admin only)
func (s *Server) HandleDeleteUser(c echo.Context) error {
	username := c.Param("username")
	if username == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "username requis"})
	}

	// Prevent deleting yourself
	currentUser, _ := c.Get("username").(string)
	if username == currentUser {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "impossible de supprimer votre propre compte"})
	}

	if err := s.Users.DeleteUser(username); err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

// --- Setup handlers ---

// HandleSetupStatus — GET /api/setup/status (public)
func (s *Server) HandleSetupStatus(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]bool{"setup_required": !s.Users.HasUsers()})
}

// HandleSetup — POST /api/setup (public, rate-limited)
func (s *Server) HandleSetup(c echo.Context) error {
	if s.Users.HasUsers() {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "setup déjà effectué"})
	}

	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "JSON invalide"})
	}
	if req.Username == "" || req.Password == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "username et password requis"})
	}

	if err := s.Users.CreateUser(req.Username, req.Password, "admin"); err != nil {
		return c.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
	}

	// Auto-login: create session for the new user
	token, err := s.Sessions.Create(req.Username, "admin")
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "erreur création session"})
	}

	return c.JSON(http.StatusCreated, map[string]string{
		"status":   "ok",
		"token":    token,
		"username": req.Username,
		"role":     "admin",
	})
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

	if !auth.VerifyPassword(user.Hash, req.CurrentPassword) {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "mot de passe actuel incorrect"})
	}

	if err := s.Users.ChangePassword(username, req.NewPassword); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

// --- Content handlers ---

// HandleSiteInfo — GET /api/site-info
func (s *Server) HandleSiteInfo(c echo.Context) error {
	if s.Schema == nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": "schema non initialisé"})
	}
	return c.JSON(http.StatusOK, s.Schema)
}

// HandleListContent — GET /api/content
func (s *Server) HandleListContent(c echo.Context) error {
	nodes, err := editor.ListContent(s.ProjectRoot)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, nodes)
}

// HandleReadFile — GET /api/content/read?path=X
func (s *Server) HandleReadFile(c echo.Context) error {
	path := c.QueryParam("path")
	if path == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "paramètre 'path' requis"})
	}
	fc, err := editor.ReadFile(s.ProjectRoot, path)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, fc)
}

type writeFileRequest struct {
	Path         string         `json:"path"`
	FrontMatter  map[string]any `json:"front_matter"`
	Body         string         `json:"body"`
	ExpectedHash string         `json:"expected_hash"`
}

// HandleWriteFile — POST /api/content/write
func (s *Server) HandleWriteFile(c echo.Context) error {
	var req writeFileRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "JSON invalide"})
	}
	username, _ := c.Get("username").(string)

	writeFn := func() error {
		if req.ExpectedHash != "" {
			return editor.WriteFileChecked(s.ProjectRoot, req.Path, req.ExpectedHash, req.FrontMatter, req.Body)
		}
		return editor.WriteFile(s.ProjectRoot, req.Path, req.FrontMatter, req.Body)
	}
	err := s.mutate(username, writeFn, fmt.Sprintf("Modification %s", req.Path),
		[]string{filepath.Join("content", req.Path)})
	if err != nil {
		if errors.Is(err, editor.ErrConflict) {
			return c.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	newHash, _ := editor.ComputeFileHash(s.ProjectRoot, req.Path)
	return c.JSON(http.StatusOK, map[string]string{"status": "ok", "hash": newHash})
}

type createSectionRequest struct {
	Slug   string `json:"slug"`
	Title  string `json:"title"`
	Weight int64  `json:"weight"`
	Parent string `json:"parent"`
}

// HandleCreateSection — POST /api/content/section
func (s *Server) HandleCreateSection(c echo.Context) error {
	var req createSectionRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "JSON invalide"})
	}
	username, _ := c.Get("username").(string)
	var writeFn func() error
	var message string
	var paths []string
	if req.Parent != "" {
		writeFn = func() error {
			return editor.CreateSubsection(s.ProjectRoot, req.Parent, req.Slug, req.Title, req.Weight)
		}
		message = fmt.Sprintf("Création sous-section %s/%s", req.Parent, req.Slug)
		paths = []string{filepath.Join("content", req.Parent, req.Slug, "_index.md")}
	} else {
		writeFn = func() error {
			return editor.CreateSection(s.ProjectRoot, req.Slug, req.Title, req.Weight)
		}
		message = fmt.Sprintf("Création section %s", req.Slug)
		paths = []string{filepath.Join("content", req.Slug, "_index.md")}
	}
	if err := s.mutate(username, writeFn, message, paths); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

// HandleCheckSlug — GET /api/content/check-slug?section=X&slug=Y
func (s *Server) HandleCheckSlug(c echo.Context) error {
	section := c.QueryParam("section")
	slug := c.QueryParam("slug")
	exists := editor.CheckSlugExists(s.ProjectRoot, section, slug)
	return c.JSON(http.StatusOK, map[string]bool{"exists": exists})
}

type createPageRequest struct {
	Section string `json:"section"`
	Slug    string `json:"slug"`
	Title   string `json:"title"`
	Weight  int64  `json:"weight"`
}

// HandleCreatePage — POST /api/content/page
func (s *Server) HandleCreatePage(c echo.Context) error {
	var req createPageRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "JSON invalide"})
	}
	username, _ := c.Get("username").(string)

	writeFn := func() error {
		return editor.CreatePage(s.ProjectRoot, req.Section, req.Slug, req.Title, req.Weight)
	}
	if err := s.mutate(username, writeFn, fmt.Sprintf("Création page %s/%s", req.Section, req.Slug),
		[]string{filepath.Join("content", req.Section, req.Slug+".md")}); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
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
	if err := s.mutate(username, writeFn, fmt.Sprintf("Suppression %s", path),
		[]string{filepath.Join("content", path)}); err != nil {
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

// HandlePublishStatus — GET /api/publish-status
//
// Derives the "last published" timestamp from the mtime of the freshest HTML
// file in the output directory (ssg.Build wipes and regenerates public/ at
// every run, so the youngest .html reliably marks the moment of last publish).
// Compares it to content/**/*.md mtimes to list pages modified since.
// Drafts are excluded since publishing wouldn't change anything for them.
func (s *Server) HandlePublishStatus(c echo.Context) error {
	config, err := ssg.ReadSiteConfig(s.ProjectRoot)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	outputDir := filepath.Join(s.ProjectRoot, config.Build.OutputDir)
	contentDir := filepath.Join(s.ProjectRoot, "content")

	var lastPublish time.Time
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

	type pending struct {
		Path    string    `json:"path"`
		ModTime time.Time `json:"mod_time"`
	}
	var pendingPaths []pending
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
		pendingPaths = append(pendingPaths, pending{Path: filepath.ToSlash(rel), ModTime: mtime})
		return nil
	})

	resp := map[string]any{
		"last_publish_at": nil,
		"pending_count":   len(pendingPaths),
		"pending_paths":   pendingPaths,
	}
	if !lastPublish.IsZero() {
		resp["last_publish_at"] = lastPublish.UTC().Format(time.RFC3339)
	}
	return c.JSON(http.StatusOK, resp)
}

type previewRequest struct {
	Path        string         `json:"path"`
	FrontMatter map[string]any `json:"front_matter"`
	Markdown    string         `json:"markdown"`
}

// HandlePreview — POST /api/preview (in-memory render)
func (s *Server) HandlePreview(c echo.Context) error {
	if err := git.CheckNoConflict(s.ProjectRoot); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	var req previewRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "JSON invalide"})
	}

	config, err := ssg.ReadSiteConfig(s.ProjectRoot)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	sections, err := ssg.LoadContent(s.ProjectRoot, config, ssg.BuildOptions{})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	tmplSet, err := ssg.NewTemplateSet(s.ProjectRoot, config)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Render markdown to HTML
	htmlContent := ssg.RenderMarkdownString(req.Markdown, config)

	page := ssg.Page{
		Name:    "preview",
		Title:   "Preview",
		Content: htmlContent,
		FrontMatter: req.FrontMatter,
	}
	if t, ok := req.FrontMatter["title"].(string); ok {
		page.Title = t
	}

	// Find parent section
	var parentSection ssg.Section
	if len(sections) > 0 {
		parentSection = sections[0]
	}

	result, err := tmplSet.RenderPage(page, parentSection, sections)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.HTML(http.StatusOK, result)
}

// HandlePreviewBuild — POST /api/preview-build
func (s *Server) HandlePreviewBuild(c echo.Context) error {
	var req struct {
		Path        string         `json:"path"`
		FrontMatter map[string]any `json:"front_matter"`
		Body        string         `json:"body"`
	}
	if c.Request().ContentLength > 0 {
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "JSON invalide"})
		}
	}

	var overrides map[string]string
	if req.Path != "" {
		raw, err := ssg.SerializeFrontMatter(req.FrontMatter, req.Body)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		overrides = map[string]string{req.Path: raw}
	}

	if err := ssg.BuildWithOptions(s.ProjectRoot, ssg.BuildOptions{
		OutputDir:        ".preview",
		ContentOverrides: overrides,
		IncludeDrafts:    true,
	}); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	s.InitSchema()
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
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

	src, err := file.Open()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "erreur ouverture fichier"})
	}
	defer src.Close()

	mediaConfig, err := s.loadMediaConfig()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	username, _ := c.Get("username").(string)
	filename := media.SanitizeFilename(file.Filename)
	var info *media.MediaInfo
	writeFn := func() error {
		var err error
		info, err = media.SaveUpload(s.ProjectRoot, filename, src, mediaConfig)
		return err
	}
	if err := s.mutate(username, writeFn, fmt.Sprintf("Upload média %s", filename),
		[]string{filepath.Join("medias", filename)}); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, info)
}

// HandleDeleteMedia — DELETE /api/medias/:filename
func (s *Server) HandleDeleteMedia(c echo.Context) error {
	filename := c.Param("filename")
	if filename == "" || filename == "." || filename == ".." || filename != filepath.Base(filename) {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "nom de fichier invalide"})
	}

	username, _ := c.Get("username").(string)
	writeFn := func() error {
		mediaPath := filepath.Join(media.MediaDir(s.ProjectRoot), filename)
		err := os.Remove(mediaPath)
		if os.IsNotExist(err) {
			return fmt.Errorf("fichier introuvable")
		}
		return err
	}
	if err := s.mutate(username, writeFn, fmt.Sprintf("Suppression média %s", filename),
		[]string{filepath.Join("medias", filename)}); err != nil {
		if err.Error() == "fichier introuvable" {
			return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

// HandleEditMedia — POST /api/medias/:filename/edit
func (s *Server) HandleEditMedia(c echo.Context) error {
	filename := c.Param("filename")
	if filename == "" || filename == "." || filename == ".." || filename != filepath.Base(filename) {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "nom de fichier invalide"})
	}

	var req media.EditRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "requête invalide"})
	}

	mediaConfig, err := s.loadMediaConfig()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	username, _ := c.Get("username").(string)
	saved := filename
	if req.SaveAs != "" {
		saved = media.SanitizeFilename(req.SaveAs)
	}
	var info *media.MediaInfo
	writeFn := func() error {
		var err error
		info, err = media.EditImage(s.ProjectRoot, filename, req, mediaConfig)
		return err
	}
	if err := s.mutate(username, writeFn, fmt.Sprintf("Édition média %s", saved),
		[]string{filepath.Join("medias", saved)}); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, info)
}

// --- Activity ---

// HandleActivity — GET /api/activity
func (s *Server) HandleActivity(c echo.Context) error {
	if s.snapshots == nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": "historique indisponible"})
	}
	entries, err := s.snapshots.store.RecentActivity(20)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, entries)
}

// HandleGitStatus — GET /api/git/status
func (s *Server) HandleGitStatus(c echo.Context) error {
	if s.GitOps == nil {
		return c.JSON(http.StatusOK, map[string]any{"enabled": false})
	}
	st := s.GitOps.ComputeState()
	return c.JSON(http.StatusOK, map[string]any{
		"enabled":          st.Enabled,
		"hasRemote":        st.HasRemote,
		"hasUpstream":      st.HasUpstream,
		"lastCommitAt":     nullableTime(st.LastCommitAt),
		"lastPushAt":       nullableTime(st.LastPushAt),
		"lastPushError":    st.LastPushError,
		"lastPushErrorAt":  nullableTime(st.LastPushErrorAt),
		"lastFetchError":   st.LastFetchError,
		"lastFetchErrorAt": nullableTime(st.LastFetchErrorAt),
		"ahead":            st.Ahead,
	})
}

func nullableTime(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t.Format(time.RFC3339)
}

// --- Helpers ---

// loadMediaConfig reads the site config and returns a media.Config.
func (s *Server) loadMediaConfig() (media.Config, error) {
	config, err := ssg.ReadSiteConfig(s.ProjectRoot)
	if err != nil {
		return media.Config{}, err
	}
	return config.MediaConfig(), nil
}

// mutate runs a write operation on the site files, one at a time, commits it
// if the site is a git repository, records it in the activity log and
// schedules a snapshot.
func (s *Server) mutate(username string, writeFn func() error, message string, paths []string) error {
	s.filesMu.Lock()
	defer s.filesMu.Unlock()
	// Even on error, something may have been written.
	defer s.snapshots.changed(username)
	var err error
	if s.GitOps != nil {
		err = s.GitOps.Do(writeFn, message+" par "+username, paths)
	} else {
		err = writeFn()
	}
	if err == nil {
		s.snapshots.record(username, message, paths)
	}
	return err
}
