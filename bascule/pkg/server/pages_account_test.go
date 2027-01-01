package server

import (
	"net/http/httptest"
	"strings"
	"testing"

	"bascule/pkg/auth"
)

func newSiteWithoutAccount(t *testing.T) *apiClient {
	t.Helper()
	srv, err := NewServer(createTestSite(t))
	if err != nil {
		t.Fatal(err)
	}
	return &apiClient{t: t, e: srv.NewEcho(), srv: srv}
}

func (c *apiClient) location(path string) string {
	c.t.Helper()
	return c.get(path, "", 303).Header().Get("Location")
}

func TestLogin(t *testing.T) {
	srv, _ := createServerWithAdmin(t)
	c := &apiClient{t: t, e: srv.NewEcho(), srv: srv}
	contains(t, c.get("/admin/login", "", 200).Body.String(), "Connexion", `name="password"`)

	for _, body := range []string{"", "username=admin", "username=admin&password=faux", "username=inconnu&password=password123"} {
		contains(t, string(c.call("POST", "/admin/login", body, 401)), "Identifiants invalides")
	}
	html := string(c.call("POST", "/admin/login", `username="><script>&password=x`, 401))
	if strings.Contains(html, "<script>&") || strings.Contains(html, `"><script>"`) {
		t.Error("le nom saisi doit être échappé")
	}
}

// A session that expired while a page was being edited: back to that page.
func TestLoginReturnsToTheEditedPage(t *testing.T) {
	srv, _ := createServerWithAdmin(t)
	c := &apiClient{t: t, e: srv.NewEcho(), srv: srv}
	contains(t, c.get("/admin/login?edit=blog%2Farticle.md", "", 200).Body.String(), `name="edit" value="blog/article.md"`)
	contains(t, string(c.call("POST", "/admin/login", "username=admin&password=faux&edit=blog%2Farticle.md", 401)), `name="edit" value="blog/article.md"`)
	rec := c.record(authedRequest("POST", "/admin/login", loginBody+"&edit=//exemple.fr/", ""), 303)
	if to := rec.Header().Get("Location"); to != "/admin/edit?path=%2F%2Fexemple.fr%2F" {
		t.Errorf("redirection vers %q", to)
	}
}

func TestLoginAttemptsAreLimited(t *testing.T) {
	srv, _ := createServerWithAdmin(t)
	c := &apiClient{t: t, e: srv.NewEcho(), srv: srv}
	for range 5 {
		c.call("POST", "/admin/login", "username=admin&password=faux", 401)
	}
	contains(t, string(c.call("POST", "/admin/login", loginBody, 429)), "Trop de tentatives. Réessayez dans une minute.")
}

func TestLoginOpensOneSession(t *testing.T) {
	c := newAPIClient(t)
	if to := c.location("/admin/login"); to != "/admin/" {
		t.Errorf("déjà connecté, redirection vers %q", to)
	}
	other := *c
	other.token = ""
	contains(t, string(other.call("POST", "/admin/login", loginBody, 423)), "Une session est déjà ouverte pour admin")

	c.call("POST", "/admin/logout", "", 303)
	if to := c.location("/admin/"); to != "/admin/login" {
		t.Errorf("déconnecté, redirection vers %q", to)
	}
	other.call("POST", "/admin/login", loginBody, 303)
}

func TestSiteIsClosedWithoutAccount(t *testing.T) {
	c := newSiteWithoutAccount(t)
	c.call("GET", "/api/medias", "", 401)
	c.call("POST", "/admin/content", "type=page&parent=blog&title=X", 401)
	if to := c.location("/admin/"); to != "/admin/login" {
		t.Errorf("redirection vers %q", to)
	}
	if to := c.location("/admin/login"); to != "/admin/setup" {
		t.Errorf("redirection vers %q", to)
	}
}

func TestSetupRequiresTheCode(t *testing.T) {
	t.Setenv("BASCULE_LOGIN_RATE_LIMIT", "100")
	c := newSiteWithoutAccount(t)
	const account = "username=premier&password=secret&code="
	for _, code := range []string{"", "AAAA-AAAA", c.srv.SetupCode[:8]} {
		contains(t, string(c.call("POST", "/admin/setup", account+code, 403)), "Code de configuration incorrect", `value="premier"`)
	}
	c.call("POST", "/admin/setup", "username=premier&password=&code="+c.srv.SetupCode, 400)
	if c.srv.Users.HasUsers() {
		t.Fatal("aucun compte ne doit exister")
	}

	rec := httptest.NewRecorder()
	code := strings.ToLower(strings.ReplaceAll(c.srv.SetupCode, "-", "")) // forgiving
	c.e.ServeHTTP(rec, authedRequest("POST", "/admin/setup", account+code, ""))
	if rec.Code != 303 {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	c.token = sessionToken(t, rec)
	contains(t, c.get("/admin/users", "", 200).Body.String(), "premier")

	// It is used only once.
	c.call("POST", "/admin/setup", "username=intrus&password=secret&code="+c.srv.SetupCode, 303)
	if c.srv.Users.FindUser("intrus") != nil {
		t.Error("un second compte a été créé")
	}
	if user := c.srv.Users.FindUser("premier"); user == nil || user.Role != "admin" {
		t.Errorf("compte inattendu : %+v", user)
	}
}

func TestSetupAttemptsAreLimited(t *testing.T) {
	c := newSiteWithoutAccount(t)
	for range 5 {
		c.call("POST", "/admin/setup", "code=faux", 403)
	}
	contains(t, string(c.call("POST", "/admin/setup", "username=a&password=b&code="+c.srv.SetupCode, 429)), "Trop de tentatives")
}

func TestSetupCodeOnlyWithoutAccount(t *testing.T) {
	srv, dir := createServerWithAdmin(t)
	if first := srv.SetupCode; len(first) != 9 {
		t.Errorf("code = %q", first)
	}
	if again, err := NewServer(dir); err != nil || again.SetupCode != "" {
		t.Error("un site avec un compte n'a pas besoin de code")
	}
}

func TestUsersPage(t *testing.T) {
	c := newAPIClient(t)
	c.call("POST", "/admin/users", "username=eve&password=secret&role=editor", 303)
	if user := c.srv.Users.FindUser("eve"); user == nil || user.Role != "editor" || !auth.VerifyPassword(user.Hash, "secret") {
		t.Fatalf("compte inattendu : %+v", user)
	}
	html := c.get("/admin/users", "", 200).Body.String()
	contains(t, html, `<span class="user-name">eve</span>`, `value="eve"`)
	if strings.Contains(html, `name="username" value="admin"`) || strings.Contains(html, "$2a$") {
		t.Error("ni suppression de son propre compte, ni mot de passe dans la page")
	}

	contains(t, string(c.call("POST", "/admin/users", "username=eve&password=autre&role=admin", 409)), "est déjà pris")
	c.call("POST", "/admin/users", "username=zoe&password=x&role=chef", 409)
	c.call("POST", "/admin/users/delete", "username=admin", 409)
	contains(t, string(c.call("POST", "/admin/users/delete", "username=inconnu", 409)), "existe plus")
	if c.srv.Users.FindUser("admin") == nil || c.srv.Users.FindUser("zoe") != nil {
		t.Error("requêtes invalides acceptées")
	}

	editor := c.asEditor()
	editor.get("/admin/users", "", 403)
	editor.call("POST", "/admin/users", "username=zoe&password=x&role=admin", 403)
	editor.call("POST", "/admin/users/delete", "username=admin", 403)

	c.call("POST", "/admin/users/delete", "username=eve", 303)
	if c.srv.Users.FindUser("eve") != nil {
		t.Error("eve devrait être supprimée")
	}
}

func TestPreferences(t *testing.T) {
	c := newAPIClient(t)
	save := func(form, cookies string) map[string]string {
		t.Helper()
		req := authedRequest("POST", "/admin/preferences", form, c.token)
		req.Header.Set("Cookie", req.Header.Get("Cookie")+"; "+cookies)
		rec := httptest.NewRecorder()
		c.e.ServeHTTP(rec, req)
		if rec.Code != 303 {
			t.Fatalf("status = %d", rec.Code)
		}
		set := map[string]string{}
		for _, cookie := range rec.Result().Cookies() {
			set[cookie.Name] = cookie.Value
			if cookie.MaxAge < 0 {
				set[cookie.Name] = "supprimé"
			}
		}
		return set
	}
	for _, tc := range []struct{ form, cookies, name, value string }{
		{"language=en", "", "bascule_lang", "en"},
		{"theme=shadcn", "", "bascule_theme", "shadcn"},
		{"accent=%23336699", "bascule_theme=shadcn", "bascule_accent_shadcn", "%23336699"},
		{"accent=", "bascule_accent_bascule=%23336699", "bascule_accent_bascule", "supprimé"},
	} {
		if set := save(tc.form, tc.cookies); len(set) != 1 || set[tc.name] != tc.value {
			t.Errorf("%s : cookies = %v", tc.form, set)
		}
	}
	for _, form := range []string{"", "language=xx", "theme=inconnu", "accent=red;", "accent=%23fff"} {
		if set := save(form, ""); len(set) != 0 {
			t.Errorf("%q accepté : %v", form, set)
		}
	}
	contains(t, c.get("/admin/preferences", "bascule_theme=shadcn; bascule_accent_shadcn=%23A0522D", 200).Body.String(),
		`class="theme-card active" name="theme" value="shadcn"`, `class="accent-preset active" style="background: #A0522D"`)
}
