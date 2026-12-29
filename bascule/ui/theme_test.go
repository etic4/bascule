package ui

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// The expected colors come from the JavaScript version of these functions.
func TestThemeStyle(t *testing.T) {
	for _, tc := range []struct{ accent, hover, light, ring, sidebar string }{
		{"#C2185B", "#951246", "#f6e5eb", "rgba(194, 24, 91, 0.2)", "#d96e98"},
		{"#7B1FA2", "#5a1777", "#f0e6f4", "rgba(123, 31, 162, 0.2)", "#b674d2"},
		{"#C75300", "#943e00", "#f8ebe2", "rgba(199, 83, 0, 0.2)", "#df7020"},
		{"#2563EB", "#134cca", "#e4eaf6", "rgba(37, 99, 235, 0.2)", "#6a8edc"},
		{"#0F766E", "#094944", "#e5f5f4", "rgba(15, 118, 110, 0.2)", "#35cabe"},
		{"#DC2626", "#b21d1d", "#f5e5e5", "rgba(220, 38, 38, 0.2)", "#d57171"},
		{"#336699", "#264d73", "#e8edf3", "rgba(51, 102, 153, 0.2)", "#6c94bc"},
		{"#000000", "#000000", "#ededed", "rgba(0, 0, 0, 0.2)", "#bb8181"},
		{"#ffffff", "#e6e6e6", "#ededed", "rgba(255, 255, 255, 0.2)", "#bb8181"},
		{"#808080", "#676767", "#ededed", "rgba(128, 128, 128, 0.2)", "#bb8181"},
	} {
		css := string(Themes[2].style(tc.accent))
		for _, want := range []string{
			"--accent:" + tc.accent, "--accent-hover:" + tc.hover, "--accent-light:" + tc.light,
			"--ring:" + tc.ring, "--sidebar-accent:" + tc.sidebar,
		} {
			if !strings.Contains(css+";", want+";") {
				t.Errorf("%s : %q absent de %q", tc.accent, want, css)
			}
		}
	}
	if css := string(Themes[0].style("#C2185B")); strings.Contains(css, "--sidebar-accent") {
		t.Errorf("la barre latérale claire garde l'accent choisi : %q", css)
	}
}

func TestThemeCookies(t *testing.T) {
	for _, tc := range []struct{ cookies, theme, accent string }{
		{"", "bascule", "#C2185B"},
		{"bascule_theme=shadcn", "shadcn", "#C75300"},
		{"bascule_theme=inconnu", "bascule", "#C2185B"},
		{"bascule_accent_bascule=%23336699", "bascule", "#336699"},
		{"bascule_theme=shadcn; bascule_accent_bascule=%23336699", "shadcn", "#C75300"},
		{"bascule_accent_bascule=red%3Bbackground%3Aurl(x)", "bascule", "#C2185B"},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Cookie", tc.cookies)
		if theme, accent := themeOf(r); theme.ID != tc.theme || accent != tc.accent {
			t.Errorf("%q : thème %s, accent %s", tc.cookies, theme.ID, accent)
		}
	}
}
