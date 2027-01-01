package server

import (
	"crypto/rand"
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
	"bascule/pkg/schema"
	"bascule/ui"
)

// Server contains the Bascule server state.
type Server struct {
	ProjectRoot string
	Schema      *schema.SiteSchema // read with siteSchema
	Users       *auth.UserStore
	Sessions    *auth.SessionStore
	RateLimiter *auth.RateLimiter
	UI          *ui.UI // pages of the admin
	SetupCode   string // asked to create the first account, empty if there is one
	// loginMu sérialise la section « vérifier qu'aucune session n'est active
	// puis créer la session » : deux requêtes concurrentes ne peuvent pas créer
	// chacune la leur. De même pour le premier compte.
	loginMu  sync.Mutex
	schemaMu sync.RWMutex

	// filesMu serializes writes to the site files, so that a snapshot never
	// captures a half-written one.
	filesMu   sync.Mutex
	snapshots *autoSnapshots // nil until StartSnapshots
}

// NewServer creates a new Bascule server.
func NewServer(projectRoot string) (*Server, error) {
	// Without the accounts, the admin would ask to create a first one.
	users := auth.NewUserStore(projectRoot)
	if err := users.Load(); err != nil {
		return nil, err
	}
	os.MkdirAll(filepath.Join(projectRoot, ".bascule"), 0700)
	ensureGitignore(projectRoot)

	// Rate limit par défaut : 5 logins/min par IP. Override via BASCULE_LOGIN_RATE_LIMIT
	// pour les environnements de test (E2E avec plusieurs dizaines de logins).
	rateLimit := 5
	if v := os.Getenv("BASCULE_LOGIN_RATE_LIMIT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			rateLimit = n
		}
	}

	pages, err := ui.New()
	if err != nil {
		panic(err) // the files are in the binary: the tests see it first
	}

	setupCode := ""
	if !users.HasUsers() {
		code := rand.Text()
		setupCode = code[:4] + "-" + code[4:8]
	}

	return &Server{
		ProjectRoot: projectRoot,
		Users:       users,
		SetupCode:   setupCode,
		Sessions:    auth.NewSessionStore(5 * time.Minute),
		RateLimiter: auth.NewRateLimiter(rateLimit, 1*time.Minute),
		UI:          pages,
	}, nil
}

// requiredIgnores lists paths that must appear in the project .gitignore.
var requiredIgnores = []string{"public/", ".bascule/", "bascule.defaults.toml"}

// ensureGitignore creates or patches the project .gitignore so that
// sensitive and generated files are always ignored. Bascule does not use git,
// but the owner of the site may: the accounts must not end up in a repository.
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
	s.schemaMu.Lock()
	defer s.schemaMu.Unlock()
	s.Schema = siteSchema
	return nil
}

// siteSchema returns the current schema, nil if there is none. It is replaced
// after a publication, never changed.
func (s *Server) siteSchema() *schema.SiteSchema {
	s.schemaMu.RLock()
	defer s.schemaMu.RUnlock()
	return s.Schema
}

// RegisterRoutes registers the routes that the scripts of the admin call for
// data, under /api. The pages and their parts are in registerPages.
func (s *Server) RegisterRoutes(g *echo.Group) {
	protected := g.Group("", auth.RequireAuth(s.Sessions))

	protected.PUT("/me/password", s.HandleChangePassword)
	protected.POST("/ping", s.HandlePing)
	protected.POST("/content/write", s.HandleWriteFile)
	protected.GET("/content/check-slug", s.HandleCheckSlug)
	protected.DELETE("/content/*", s.HandleDeleteContent)
	protected.POST("/build", s.HandleBuild)
	protected.POST("/preview", s.HandlePreview)
	protected.GET("/medias", s.HandleListMedias)
	protected.POST("/medias", s.HandleUploadMedia)
	protected.POST("/medias/:filename/edit", s.HandleEditMedia)
	protected.POST("/snapshots/:id/restore-file", s.HandleRestoreFile, s.requireHistory)
}

// NewEcho creates a configured Echo instance.
func (s *Server) NewEcho() *echo.Echo {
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
	e.Use(rejectCrossOrigin)

	api := e.Group("/api")
	s.RegisterRoutes(api)
	s.registerPages(e)
	e.GET("/", func(c echo.Context) error { return c.Redirect(http.StatusSeeOther, "/admin/") })

	// Servir les fichiers statiques du projet (CSS, medias, static)
	absRoot, _ := filepath.Abs(s.ProjectRoot)
	// Créer medias/ s'il n'existe pas pour que la route statique soit toujours enregistrée
	os.MkdirAll(filepath.Join(absRoot, "medias"), 0755)
	for _, dir := range []string{"css", "static", "medias"} {
		absPath := filepath.Join(absRoot, dir)
		if info, err := os.Stat(absPath); err == nil && info.IsDir() {
			group := e.Group("/"+dir, checkEachTime)
			if dir == "medias" {
				group.Use(isolateMedias, s.serveVariants)
			}
			group.Static("/", absPath)
		}
	}

	return e
}

// checkEachTime makes the browser ask if a file has changed before it displays
// it again: an image can be replaced under the same name.
func checkEachTime(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		c.Response().Header().Set("Cache-Control", "no-cache")
		return next(c)
	}
}

// isolateMedias prevents a script in an uploaded file from acting in the admin,
// with the session of the person who opens it. The images of a page are not
// affected.
func isolateMedias(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		header := c.Response().Header()
		header.Set("X-Content-Type-Options", "nosniff")
		switch strings.ToLower(filepath.Ext(c.Request().URL.Path)) {
		case ".svg", ".html", ".htm", ".xhtml", ".xht", ".xml":
			header.Set("Content-Security-Policy", "sandbox")
		}
		return next(c)
	}
}

// rejectCrossOrigin refuses the writes that another site asks the browser to
// send: the browser would add the session cookie to them.
func rejectCrossOrigin(next echo.HandlerFunc) echo.HandlerFunc {
	protection := http.NewCrossOriginProtection()
	return func(c echo.Context) error {
		if err := protection.Check(c.Request()); err != nil {
			return c.JSON(http.StatusForbidden, map[string]string{"error": "requête venant d'un autre site"})
		}
		return next(c)
	}
}
