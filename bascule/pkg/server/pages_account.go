package server

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"bascule/pkg/auth"
	"bascule/ui"
)

// --- Login ---

// loginForm is the data of the "login" page.
type loginForm struct {
	Username    string
	Edit        string // page to open next, in content/
	Error       string // key of a text
	LockedBy    string // who already has a session
	LockedSince time.Time
}

// pageLogin — GET /admin/login
func (s *Server) pageLogin(c echo.Context) error {
	if !s.Users.HasUsers() {
		return c.Redirect(http.StatusSeeOther, "/admin/setup")
	}
	if s.Sessions.Validate(auth.SessionToken(c)) != nil {
		return c.Redirect(http.StatusSeeOther, "/admin/")
	}
	return s.UI.Render(c.Response(), c.Request(), http.StatusOK, "login", loginForm{Edit: c.QueryParam("edit")})
}

// login — POST /admin/login
func (s *Server) login(c echo.Context) error {
	form := loginForm{Username: c.FormValue("username"), Edit: c.FormValue("edit"), Error: "login_error"}
	status := http.StatusUnauthorized
	if !s.RateLimiter.Allow(c.RealIP()) {
		status, form.Error = http.StatusTooManyRequests, "too_many_attempts"
	} else if user := s.Users.FindUser(form.Username); user != nil && auth.VerifyPassword(user.Hash, c.FormValue("password")) {
		// Single session: refused even to the same user. The other one expires
		// by itself, a few minutes after its browser is closed.
		s.loginMu.Lock()
		defer s.loginMu.Unlock()
		other, since, locked := s.Sessions.HasAnyActiveSession()
		if !locked {
			next := "/admin/"
			if form.Edit != "" {
				next = editURL(form.Edit)
			}
			return s.openSession(c, user.Username, user.Role, next)
		}
		status = http.StatusLocked
		form.LockedBy, form.LockedSince = other, since
	}
	return s.UI.Render(c.Response(), c.Request(), status, "login", form)
}

func (s *Server) openSession(c echo.Context, username, role, next string) error {
	token, err := s.Sessions.Create(username, role)
	if err != nil {
		return err
	}
	auth.SetSessionCookie(c, token)
	return c.Redirect(http.StatusSeeOther, next)
}

// logout — POST /admin/logout
func (s *Server) logout(c echo.Context) error {
	s.Sessions.Delete(auth.SessionToken(c))
	auth.ClearSessionCookie(c)
	return c.Redirect(http.StatusSeeOther, "/admin/login")
}

// --- First account ---

// setupForm is the data of the "setup" page.
type setupForm struct {
	Username string
	Code     string
	Error    string // key of a text
}

// pageSetup — GET /admin/setup
func (s *Server) pageSetup(c echo.Context) error {
	if s.Users.HasUsers() {
		return c.Redirect(http.StatusSeeOther, "/admin/login")
	}
	return s.UI.Render(c.Response(), c.Request(), http.StatusOK, "setup", setupForm{})
}

// setup — POST /admin/setup
// Creates the first account. The code, displayed where Bascule was started,
// proves that the visitor is the owner of the site.
func (s *Server) setup(c echo.Context) error {
	s.loginMu.Lock()
	defer s.loginMu.Unlock()
	if s.Users.HasUsers() {
		return c.Redirect(http.StatusSeeOther, "/admin/login")
	}
	form := setupForm{Username: c.FormValue("username"), Code: c.FormValue("code")}
	password := c.FormValue("password")
	status := http.StatusBadRequest
	switch {
	case !s.RateLimiter.Allow(c.RealIP()):
		status, form.Error = http.StatusTooManyRequests, "too_many_attempts"
	case !s.isSetupCode(form.Code):
		status, form.Error = http.StatusForbidden, "setup_code_wrong"
	case form.Username == "" || password == "":
		form.Error = "error"
	default:
		if err := s.Users.CreateUser(form.Username, password, "admin"); err != nil {
			return err
		}
		return s.openSession(c, form.Username, "admin", "/admin/")
	}
	return s.UI.Render(c.Response(), c.Request(), status, "setup", form)
}

func (s *Server) isSetupCode(code string) bool {
	clean := func(code string) []byte {
		return []byte(strings.NewReplacer("-", "", " ", "").Replace(strings.ToUpper(code)))
	}
	return s.SetupCode != "" && subtle.ConstantTimeCompare(clean(code), clean(s.SetupCode)) == 1
}

// --- Accounts ---

// usersPage is the data of the "users" page.
type usersPage struct {
	Users    []map[string]string
	Error    string // key of a text
	Username string // of the account to create
	Role     string
}

// pageUsers — GET /admin/users
func (s *Server) pageUsers(c echo.Context) error {
	return s.renderPage(c, http.StatusOK, "users", usersPage{Users: s.Users.ListUsers()})
}

// createUser — POST /admin/users
func (s *Server) createUser(c echo.Context) error {
	username, password, role := c.FormValue("username"), c.FormValue("password"), c.FormValue("role")
	failure := "error" // the form does not send such a request
	if username != "" && password != "" && (role == "admin" || role == "editor") {
		err := s.Users.CreateUser(username, password, role)
		if err == nil {
			return c.Redirect(http.StatusSeeOther, "/admin/users")
		}
		if !errors.Is(err, auth.ErrUserExists) {
			return err
		}
		failure = "user_exists"
	}
	return s.renderPage(c, http.StatusConflict, "users", usersPage{
		Users: s.Users.ListUsers(), Error: failure, Username: username, Role: role,
	})
}

// deleteUser — POST /admin/users/delete
func (s *Server) deleteUser(c echo.Context) error {
	username := c.FormValue("username")
	// Nobody deletes their own account: there is always an administrator left.
	if username == c.Get("username") {
		return s.renderPage(c, http.StatusConflict, "users", usersPage{Users: s.Users.ListUsers(), Error: "error"})
	}
	err := s.Users.DeleteUser(username)
	if errors.Is(err, auth.ErrUserNotFound) {
		return s.renderPage(c, http.StatusConflict, "users", usersPage{Users: s.Users.ListUsers(), Error: "user_missing"})
	}
	if err != nil {
		return err
	}
	return c.Redirect(http.StatusSeeOther, "/admin/users")
}

// --- Preferences ---

// pagePreferences — GET /admin/preferences
func (s *Server) pagePreferences(c echo.Context) error {
	return s.renderPage(c, http.StatusOK, "preferences", ui.PreferencesOf(c.Request()))
}

// savePreferences — POST /admin/preferences
func (s *Server) savePreferences(c echo.Context) error {
	ui.SavePreferences(c.Response(), c.Request())
	return c.Redirect(http.StatusSeeOther, "/admin/preferences")
}
