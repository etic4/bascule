package auth

import (
	"net"
	"net/http"

	"github.com/labstack/echo/v4"
)

// cookieMaxAge only keeps the cookie when the browser is closed and reopened:
// the server decides when the session expires, much sooner.
const cookieMaxAge = 30 * 24 * 60 * 60 // seconds

// cookieName includes the port, because browsers share cookies between all the
// ports of a host: two sites open on localhost would log each other out.
func cookieName(r *http.Request) string {
	if _, port, err := net.SplitHostPort(r.Host); err == nil && port != "" {
		return "bascule_session_" + port
	}
	return "bascule_session"
}

func setCookie(c echo.Context, token string, maxAge int) {
	c.SetCookie(&http.Cookie{
		Name:     cookieName(c.Request()),
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   c.Scheme() == "https", // also true behind an HTTPS proxy
		SameSite: http.SameSiteStrictMode,
	})
}

// SetSessionCookie gives the session token to the browser.
func SetSessionCookie(c echo.Context, token string) {
	setCookie(c, token, cookieMaxAge)
}

// ClearSessionCookie removes the session token from the browser.
func ClearSessionCookie(c echo.Context) {
	setCookie(c, "", -1)
}

// SessionToken returns the session token sent by the browser, or "".
func SessionToken(c echo.Context) string {
	cookie, err := c.Cookie(cookieName(c.Request()))
	if err != nil {
		return ""
	}
	return cookie.Value
}
