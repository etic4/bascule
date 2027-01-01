package ui

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestTextsOfFields(t *testing.T) {
	fr, err := loadTexts(embedded, "fr")
	if err != nil {
		t.Fatal(err)
	}
	if got := fr.fieldName("draft"); got == "draft" || got == "" {
		t.Errorf("draft = %q", got)
	}
	if got := fr.fieldName("niveau"); got != "niveau" {
		t.Errorf("un champ inconnu garde son nom : %q", got)
	}
	date := time.Date(2026, 3, 14, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		value any
		want  string
	}{
		{"texte", "texte"}, {"", ""}, {true, fr["yes"]}, {false, fr["no"]},
		{int64(3), "3"}, {2.5, "2.5"}, {nil, "null"}, {date, "2026-03-14T00:00:00Z"},
		{[]any{"a", int64(2), true}, "a, 2, " + fr["yes"]}, {[]any{}, ""},
	} {
		if got := fr.value(tc.value); got != tc.want {
			t.Errorf("%v = %q, attendu %q", tc.value, got, tc.want)
		}
	}
}

func TestShortDatesFollowTheLanguage(t *testing.T) {
	en, err := loadTexts(embedded, "en")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if got := en.shortAgo(now.Add(-50*time.Hour), now); got != "2d" {
		t.Errorf("%q", got)
	}
	if got := en.t("time_date", "date", "14/03/26", "time", "10:00"); got != "14/03/26 at 10:00" {
		t.Errorf("%q", got)
	}
}

func TestStatic(t *testing.T) {
	pages, err := New()
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]int{"app.css": 200, "absent.css": 404, "../i18n/fr.json": 404, "": 404, "vendor": 404} {
		w := httptest.NewRecorder()
		pages.Static(w, httptest.NewRequest("GET", "/", nil), name)
		if w.Code != want {
			t.Errorf("%q : %d, attendu %d", name, w.Code, want)
		}
		if want != 200 {
			continue
		}
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("If-None-Match", w.Header().Get("ETag"))
		again := httptest.NewRecorder()
		pages.Static(again, req, name)
		if again.Code != 304 {
			t.Errorf("fichier inchangé : %d", again.Code)
		}
	}
}

func TestSavePreferencesIgnoresUnknownValues(t *testing.T) {
	for _, tc := range []struct {
		form    url.Values
		cookies int
	}{
		{url.Values{}, 0},
		{url.Values{"language": {"xx"}, "theme": {"absent"}, "accent": {"red;}"}}, 0},
		{url.Values{"language": {"en"}, "theme": {Themes[0].ID}, "accent": {"#112233"}}, 3},
		{url.Values{"accent": {""}}, 1}, // back to the default
	} {
		req := httptest.NewRequest("POST", "/", strings.NewReader(tc.form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		SavePreferences(w, req)
		if got := len(w.Result().Cookies()); got != tc.cookies {
			t.Errorf("%v : %d cookies, attendu %d", tc.form, got, tc.cookies)
		}
	}
}
