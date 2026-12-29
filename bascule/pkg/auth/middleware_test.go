package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
)

func TestRequireAuthValid(t *testing.T) {
	sessions := NewSessionStore(1 * time.Hour)
	users := &UserStore{}
	users.users = []User{{Username: "alice", Hash: "x", Role: "admin"}}
	token, _ := sessions.Create("alice", "admin")

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "bascule_session", Value: token})
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	handler := RequireAuth(sessions, users)(func(c echo.Context) error {
		username := c.Get("username").(string)
		if username != "alice" {
			t.Errorf("username = %q", username)
		}
		return c.String(http.StatusOK, "ok")
	})

	err := handler(c)
	if err != nil {
		t.Fatalf("handler error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}

func TestRequireAuthMissing(t *testing.T) {
	sessions := NewSessionStore(1 * time.Hour)
	users := &UserStore{}
	users.users = []User{{Username: "alice", Hash: "x", Role: "admin"}}

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	handler := RequireAuth(sessions, users)(func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	handler(c)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}

func TestRequireAuthNoUsers(t *testing.T) {
	sessions := NewSessionStore(1 * time.Hour)
	users := &UserStore{} // no users

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	handler := RequireAuth(sessions, users)(func(c echo.Context) error {
		username := c.Get("username").(string)
		role := c.Get("role").(string)
		if username != "anonymous" {
			t.Errorf("username = %q, want anonymous", username)
		}
		if role != "admin" {
			t.Errorf("role = %q, want admin", role)
		}
		return c.String(http.StatusOK, "ok")
	})

	err := handler(c)
	if err != nil {
		t.Fatalf("handler error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}

func TestRequireRoleAdmin(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("role", "editor")

	handler := RequireRole("admin")(func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	handler(c)
	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}
