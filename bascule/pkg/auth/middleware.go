package auth

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// RequireAuth returns middleware that requires a valid session.
func RequireAuth(sessions *SessionStore) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			session := sessions.Validate(SessionToken(c))
			if session == nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "session absente ou expirée"})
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
