package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func (c *apiClient) login(host, forwardedProto string) *http.Cookie {
	c.t.Helper()
	req := authedRequest("POST", "/api/login", `{"username":"admin","password":"password123"}`, "")
	req.Host = host
	if forwardedProto != "" {
		req.Header.Set("X-Forwarded-Proto", forwardedProto)
	}
	rec := httptest.NewRecorder()
	c.e.ServeHTTP(rec, req)
	cookies := rec.Result().Cookies()
	if rec.Code != 200 || len(cookies) != 1 {
		c.t.Fatalf("status = %d, cookies = %v", rec.Code, cookies)
	}
	return cookies[0]
}

func TestSessionCookieAttributes(t *testing.T) {
	c := newAPIClient(t)
	for _, tc := range []struct {
		host, proto, name string
		secure            bool
	}{
		{"monsite.be", "https", "bascule_session", true},
		{"localhost:8090", "", "bascule_session_8090", false},
		{"[::1]:8091", "", "bascule_session_8091", false},
	} {
		c.call("POST", "/api/logout", "", 200)
		cookie := c.login(tc.host, tc.proto)
		if cookie.Name != tc.name || cookie.Secure != tc.secure || !cookie.HttpOnly ||
			cookie.SameSite != http.SameSiteStrictMode || cookie.Path != "/" || cookie.MaxAge <= 0 {
			t.Errorf("%s : cookie inattendu : %v", tc.host, cookie)
		}
		c.token = cookie.Value
	}
}

func TestLogoutClearsCookie(t *testing.T) {
	c := newAPIClient(t)
	rec := httptest.NewRecorder()
	c.e.ServeHTTP(rec, authedRequest("POST", "/api/logout", "", c.token))
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "bascule_session" || cookies[0].Value != "" || cookies[0].MaxAge >= 0 {
		t.Errorf("le cookie doit être effacé : %v", cookies)
	}
	c.call("GET", "/api/me", "", 401)
}

func TestCrossOriginWritesAreRejected(t *testing.T) {
	c := newAPIClient(t)
	const page = `{"section":"blog","slug":"piege","title":"Piège","weight":1}`
	send := func(header, value string, want int) {
		t.Helper()
		req := authedRequest("POST", "/api/content/page", page, c.token)
		req.Header.Set(header, value)
		c.do(req, want)
	}
	send("Sec-Fetch-Site", "cross-site", 403)
	send("Sec-Fetch-Site", "same-site", 403)
	send("Origin", "http://ailleurs.example", 403)
	send("Sec-Fetch-Site", "same-origin", 200)
}
