package auth

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// RequireAuth returns middleware that requires a valid session.
// If no users exist, requests are allowed through as anonymous admin.
func RequireAuth(sessions *SessionStore, users *UserStore) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// No users configured: allow anonymous access as admin
			if !users.HasUsers() {
				c.Set("username", "anonymous")
				c.Set("role", "admin")
				return next(c)
			}

			token := SessionToken(c)
			if token == "" {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "authentification requise"})
			}
			session := sessions.Validate(token)
			if session == nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "session invalide ou expirée"})
			}
			c.Set("username", session.Username)
			c.Set("role", session.Role)
			return next(c)
		}
	}
}

// RequireRole returns middleware that requires a specific role.
func RequireRole(role string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			userRole, _ := c.Get("role").(string)
			if userRole != role {
				return c.JSON(http.StatusForbidden, map[string]string{"error": "accès interdit"})
			}
			return next(c)
		}
	}
}
