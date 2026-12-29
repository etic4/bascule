package ui

import (
	"net/http"
	"net/url"
	"slices"
)

// Preferences is the look chosen in a browser, and what it can be. They are kept
// in cookies: the pages have the right colors as soon as they are displayed.
type Preferences struct {
	Languages []Language
	Themes    []Theme
	Theme     Theme
	Accent    string
}

func PreferencesOf(r *http.Request) Preferences {
	theme, accent := themeOf(r)
	return Preferences{Languages: Languages, Themes: Themes, Theme: theme, Accent: accent}
}

// SavePreferences keeps the choices found in a form: "language", "theme", and
// "accent" for the current theme, empty to go back to the default color. It
// ignores unknown values.
func SavePreferences(w http.ResponseWriter, r *http.Request) {
	if code := r.PostFormValue("language"); slices.ContainsFunc(Languages, func(l Language) bool { return l.Code == code }) {
		setCookie(w, languageCookie, code)
	}
	if id := r.PostFormValue("theme"); slices.ContainsFunc(Themes, func(t Theme) bool { return t.ID == id }) {
		setCookie(w, themeCookie, id)
	}
	if accent := r.PostFormValue("accent"); hexColor.MatchString(accent) || accent == "" && r.PostForm.Has("accent") {
		theme, _ := themeOf(r)
		setCookie(w, accentCookie(theme.ID), accent)
	}
}

// setCookie keeps a value for one year, or removes it if it is empty.
func setCookie(w http.ResponseWriter, name, value string) {
	cookie := &http.Cookie{Name: name, Value: url.PathEscape(value), Path: "/", MaxAge: 365 * 24 * 60 * 60, SameSite: http.SameSiteLaxMode}
	if value == "" {
		cookie.MaxAge = -1
	}
	http.SetCookie(w, cookie)
}
