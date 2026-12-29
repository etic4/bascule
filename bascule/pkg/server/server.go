package server

import (
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"bascule/pkg/auth"
	"bascule/pkg/git"
	"bascule/pkg/schema"
)

// Server contains the Bascule server state.
type Server struct {
	ProjectRoot string
	Schema      *schema.SiteSchema
	Users       *auth.UserStore
	Sessions    *auth.SessionStore
	RateLimiter *auth.RateLimiter
	GitOps      *git.GitOps // nil if not a git repo
	// loginMu sérialise la section « vérifier qu'aucune session n'est active
	// puis créer la session » de HandleLogin — empêche deux requêtes
	// concurrentes de créer chacune leur session en voyant la store vide.
	loginMu sync.Mutex
	// filesMu serializes writes to the site files, so that a snapshot never
	// captures a half-written one.
	filesMu   sync.Mutex
	snapshots *autoSnapshots // nil until StartSnapshots
}

// NewServer creates a new Bascule server.
func NewServer(projectRoot string) *Server {
	os.MkdirAll(filepath.Join(projectRoot, ".bascule"), 0700)
	ensureGitignore(projectRoot)

	users := auth.NewUserStore(projectRoot)
	users.Load()

	// Rate limit par défaut : 5 logins/min par IP. Override via BASCULE_LOGIN_RATE_LIMIT
	// pour les environnements de test (E2E avec plusieurs dizaines de logins).
	rateLimit := 5
	if v := os.Getenv("BASCULE_LOGIN_RATE_LIMIT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			rateLimit = n
		}
	}

	s := &Server{
		ProjectRoot: projectRoot,
		Users:       users,
		Sessions:    auth.NewSessionStore(5 * time.Minute),
		RateLimiter: auth.NewRateLimiter(rateLimit, 1*time.Minute),
	}
	if git.IsGitRepo(projectRoot) {
		s.GitOps = git.NewGitOps(projectRoot)
	}
	return s
}

// requiredIgnores lists paths that must appear in the project .gitignore.
var requiredIgnores = []string{"public/", ".preview/", ".bascule/", "bascule.defaults.toml"}

// ensureGitignore creates or patches the project .gitignore so that
// sensitive and generated files are always ignored.
func ensureGitignore(projectRoot string) {
	gitignorePath := filepath.Join(projectRoot, ".gitignore")

	existing, _ := os.ReadFile(gitignorePath)
	lines := strings.Split(string(existing), "\n")

	present := make(map[string]bool)
	for _, line := range lines {
		present[strings.TrimSpace(line)] = true
	}

	var missing []string
	for _, entry := range requiredIgnores {
		if !present[entry] {
			missing = append(missing, entry)
		}
	}
	if len(missing) == 0 {
		return
	}

	f, err := os.OpenFile(gitignorePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Printf("gitignore : ouverture de %s : %v", gitignorePath, err)
		return
	}
	var added []string
	defer func() {
		if err := f.Close(); err != nil {
			log.Printf("gitignore : fermeture de %s : %v", gitignorePath, err)
		}
		if len(added) > 0 {
			log.Printf("gitignore : entrées ajoutées dans %s : %s", gitignorePath, strings.Join(added, ", "))
		}
	}()

	// Ensure we start on a new line if the file doesn't end with one.
	if len(existing) > 0 && existing[len(existing)-1] != '\n' {
		if _, err := f.WriteString("\n"); err != nil {
			log.Printf("gitignore : écriture dans %s : %v", gitignorePath, err)
			return
		}
	}
	for _, entry := range missing {
		if _, err := f.WriteString(entry + "\n"); err != nil {
			log.Printf("gitignore : écriture dans %s : %v", gitignorePath, err)
			return
		}
		added = append(added, entry)
	}
}

// InitSchema initializes the site schema by introspection + overrides.
func (s *Server) InitSchema() error {
	siteSchema, err := schema.BuildSiteSchema(s.ProjectRoot)
	if err != nil {
		return err
	}
	s.Schema = siteSchema
	return nil
}

// RegisterRoutes registers API routes on an Echo group.
func (s *Server) RegisterRoutes(g *echo.Group) {
	// Setup routes (public)
	g.GET("/setup/status", s.HandleSetupStatus)
	g.POST("/setup", s.HandleSetup, s.RateLimiter.RateLimitMiddleware())

	// Auth routes (public)
	g.POST("/login", s.HandleLogin, s.RateLimiter.RateLimitMiddleware())
	g.POST("/logout", s.HandleLogout)

	// Protected routes
	protected := g.Group("", auth.RequireAuth(s.Sessions, s.Users))

	protected.GET("/me", s.HandleMe)
	protected.PUT("/me/password", s.HandleChangePassword)
	protected.POST("/ping", s.HandlePing)
	protected.GET("/content", s.HandleListContent)
	protected.GET("/content/read", s.HandleReadFile)
	protected.POST("/content/write", s.HandleWriteFile)
	protected.GET("/content/check-slug", s.HandleCheckSlug)
	protected.POST("/content/section", s.HandleCreateSection)
	protected.POST("/content/page", s.HandleCreatePage)
	protected.DELETE("/content/*", s.HandleDeleteContent)
	protected.GET("/site-info", s.HandleSiteInfo)
	protected.POST("/build", s.HandleBuild)
	protected.GET("/publish-status", s.HandlePublishStatus)
	protected.POST("/preview", s.HandlePreview)
	protected.POST("/preview-build", s.HandlePreviewBuild)
	protected.GET("/medias", s.HandleListMedias)
	protected.POST("/medias", s.HandleUploadMedia)
	protected.DELETE("/medias/:filename", s.HandleDeleteMedia)
	protected.POST("/medias/:filename/edit", s.HandleEditMedia)
	protected.GET("/git/status", s.HandleGitStatus)

	// Admin-only routes
	admin := protected.Group("", auth.RequireRole("admin"))
	admin.GET("/users", s.HandleListUsers)
	admin.POST("/users", s.HandleCreateUser)
	admin.DELETE("/users/:username", s.HandleDeleteUser)

	// History
	protected.GET("/activity", s.HandleActivity, s.requireHistory)
	protected.GET("/snapshots", s.HandleListSnapshots, s.requireHistory)
	protected.POST("/snapshots", s.HandleCreateSnapshot, s.requireHistory)
	protected.GET("/snapshots/status", s.HandleSnapshotStatus, s.requireHistory)
	protected.GET("/snapshots/:id/page", s.HandleSnapshotPage, s.requireHistory)
	protected.GET("/snapshots/:id/changes", s.HandleSnapshotChanges, s.requireHistory)
	protected.POST("/snapshots/:id/restore-file", s.HandleRestoreFile, s.requireHistory)
	admin.POST("/snapshots/:id/restore-site", s.HandleRestoreSite, s.requireHistory)
	admin.GET("/backup", s.HandleBackup, s.requireHistory)
}

// NewEcho creates a configured Echo instance with optional SPA serving.
// If frontendDir is set, serves from the directory. Otherwise uses embeddedFS if non-nil.
func (s *Server) NewEcho(frontendDir string, embeddedFS fs.FS) *echo.Echo {
	e := echo.New()
	e.HideBanner = true

	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogStatus: true, LogURI: true, LogMethod: true, LogLatency: true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			log.Printf("%s %s %d %s", v.Method, v.URI, v.Status, v.Latency)
			return nil
		},
	}))
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOriginFunc: func(origin string) (bool, error) {
			return strings.HasPrefix(origin, "http://localhost:"), nil
		},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders: []string{"Content-Type", "Authorization"},
	}))

	api := e.Group("/api")
	s.RegisterRoutes(api)

	// Servir les fichiers statiques du projet (CSS, medias, static)
	absRoot, _ := filepath.Abs(s.ProjectRoot)
	// Créer medias/ s'il n'existe pas pour que la route statique soit toujours enregistrée
	os.MkdirAll(filepath.Join(absRoot, "medias"), 0755)
	for _, dir := range []string{"css", "static", "medias"} {
		absPath := filepath.Join(absRoot, dir)
		if info, err := os.Stat(absPath); err == nil && info.IsDir() {
			e.Static("/"+dir, absPath)
		}
	}

	// Serve preview build output with URL rewriting.
	// The preview is built with normal URLs (/a-propos/) identical to prod.
	// This handler rewrites href/src attributes to add /_preview/ prefix on the fly.
	previewDir := filepath.Join(absRoot, ".preview")

	previewHandler := func(c echo.Context) error {
		reqPath := strings.TrimPrefix(c.Request().URL.Path, "/_preview")
		if reqPath == "" || reqPath == "/" {
			reqPath = "/index.html"
		}
		filePath := filepath.Join(previewDir, reqPath)
		if info, err := os.Stat(filePath); err == nil && info.IsDir() {
			filePath = filepath.Join(filePath, "index.html")
		}

		c.Response().Header().Set("Cache-Control", "no-store")

		if !strings.HasSuffix(filePath, ".html") {
			return c.File(filePath)
		}

		data, err := os.ReadFile(filePath)
		if err != nil {
			return c.NoContent(404)
		}
		html := string(data)
		html = strings.ReplaceAll(html, `href="/`, `href="/_preview/`)
		html = strings.ReplaceAll(html, `src="/`, `src="/_preview/`)
		// Fix protocol-relative URLs that got incorrectly prefixed
		html = strings.ReplaceAll(html, `href="/_preview//`, `href="//`)
		html = strings.ReplaceAll(html, `src="/_preview//`, `src="//`)

		// Visual preview indicator
		banner := `<div style="position:fixed;bottom:0;left:0;right:0;` +
			`background:#f59e0b;color:#000;text-align:center;padding:4px;` +
			`font:bold 13px/1 sans-serif;z-index:9999">PREVIEW</div>`
		html = strings.Replace(html, "</body>", banner+"</body>", 1)

		return c.HTML(200, html)
	}
	e.GET("/_preview", previewHandler)
	e.GET("/_preview/*", previewHandler)

	if frontendDir != "" {
		absDir, _ := filepath.Abs(frontendDir)
		e.GET("/*", spaRouteHandler(absDir))
	} else if embeddedFS != nil {
		if _, err := embeddedFS.Open("index.html"); err == nil {
			e.GET("/*", spaRouteHandlerFS(embeddedFS))
		}
	}

	return e
}

// spaRouteHandler serves SPA files from a directory with fallback to index.html.
func spaRouteHandler(dir string) echo.HandlerFunc {
	return func(c echo.Context) error {
		p := c.Param("*")
		if p != "" {
			filePath := filepath.Join(dir, p)
			if info, err := os.Stat(filePath); err == nil && !info.IsDir() {
				return c.File(filePath)
			}
		}
		return c.File(filepath.Join(dir, "index.html"))
	}
}

// spaRouteHandlerFS serves SPA files from an embedded FS with fallback to index.html.
func spaRouteHandlerFS(fsys fs.FS) echo.HandlerFunc {
	return func(c echo.Context) error {
		p := c.Param("*")
		if p != "" {
			name := filepath.ToSlash(filepath.Clean(strings.TrimPrefix(p, "/")))
			if f, err := fsys.Open(name); err == nil {
				defer f.Close()
				if stat, serr := f.Stat(); serr == nil && !stat.IsDir() {
					http.ServeContent(c.Response(), c.Request(), stat.Name(), stat.ModTime(), f.(io.ReadSeeker))
					return nil
				}
			}
		}
		data, err := fs.ReadFile(fsys, "index.html")
		if err != nil {
			return echo.NewHTTPError(http.StatusNotFound)
		}
		return c.HTMLBlob(http.StatusOK, data)
	}
}
