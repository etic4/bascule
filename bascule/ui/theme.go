package ui

import (
	"fmt"
	"html/template"
	"math"
	"net/http"
	"regexp"
	"strconv"
)

// Theme is a look of the admin. Its CSS variables are in static/app.css, under
// "html.theme-<id>"; those that depend on the accent color are computed here.
type Theme struct {
	ID            string
	DefaultAccent string   // at least 4.5:1 on white (WCAG AA)
	Presets       []string // accent colors to choose from, just as readable
	DarkSidebar   string   // color of the sidebar if it is dark
}

// Themes lists the themes, the default one first.
var Themes = []Theme{
	{ID: "bascule", DefaultAccent: "#C2185B", Presets: []string{"#C2185B", "#7B1FA2", "#0277BD", "#BF360C"}},
	{ID: "shadcn", DefaultAccent: "#C75300", Presets: []string{"#C75300", "#C44D00", "#B35A1F", "#A0522D"}},
	{ID: "classique", DefaultAccent: "#2563EB", Presets: []string{"#2563EB", "#0F766E", "#7C3AED", "#DC2626"}, DarkSidebar: "#252542"},
}

const themeCookie = "bascule_theme"

func accentCookie(themeID string) string { return "bascule_accent_" + themeID }

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// themeOf returns the theme and the accent color chosen in this browser.
func themeOf(r *http.Request) (Theme, string) {
	theme := Themes[0]
	for _, t := range Themes {
		if t.ID == cookieValue(r, themeCookie) {
			theme = t
		}
	}
	if accent := cookieValue(r, accentCookie(theme.ID)); hexColor.MatchString(accent) {
		return theme, accent
	}
	return theme, theme.DefaultAccent
}

// style returns the CSS variables derived from the accent color, which must
// match hexColor.
func (t Theme) style(accent string) template.CSS {
	c := parseHex(accent)
	h, s, l := c.hsl()
	rgba := func(alpha string) string {
		return fmt.Sprintf("rgba(%.0f, %.0f, %.0f, %s)", c.r, c.g, c.b, alpha)
	}
	css := "--accent:" + accent +
		";--accent-hover:" + fromHSL(h, s, math.Max(0, l-10)).hex() +
		";--accent-light:" + fromHSL(h, math.Min(100, s*0.6), 93).hex() +
		";--accent-subtle:" + rgba("0.04") +
		";--ring:" + rgba("0.2") +
		";--shadow-accent:0 2px 12px " + rgba("0.2")
	if t.DarkSidebar != "" {
		css += ";--sidebar-accent:" + lightenForContrast(accent, t.DarkSidebar, 4.5)
	}
	return template.CSS(css)
}

// lightenForContrast lightens a color until it is readable on a dark background.
func lightenForContrast(hex, background string, ratio float64) string {
	h, s, _ := parseHex(hex).hsl()
	s = math.Max(s*0.75, 30) // vivid colors vibrate on a dark background
	for l := 50.0; l <= 85; l++ {
		if c := fromHSL(h, s, l); contrast(c, parseHex(background)) >= ratio {
			return c.hex()
		}
	}
	return fromHSL(h, 20, 80).hex()
}

// rgb is a color; its components go from 0 to 255.
type rgb struct{ r, g, b float64 }

func parseHex(hex string) rgb {
	n, _ := strconv.ParseUint(hex[1:], 16, 32)
	return rgb{float64(n >> 16 & 255), float64(n >> 8 & 255), float64(n & 255)}
}

func (c rgb) hex() string {
	return fmt.Sprintf("#%02x%02x%02x", int(c.r), int(c.g), int(c.b))
}

// hsl returns the hue in degrees, the saturation and the lightness in percent.
func (c rgb) hsl() (h, s, l float64) {
	r, g, b := c.r/255, c.g/255, c.b/255
	high, low := max(r, g, b), min(r, g, b)
	l = (high + low) / 2
	if high == low {
		return 0, 0, l * 100
	}
	d := high - low
	if l > 0.5 {
		s = d / (2 - high - low)
	} else {
		s = d / (high + low)
	}
	switch high {
	case r:
		h = (g - b) / d
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	return h * 60, s * 100, l * 100
}

func fromHSL(h, s, l float64) rgb {
	s, l = s/100, l/100
	a := s * min(l, 1-l)
	component := func(n float64) float64 {
		k := math.Mod(n+h/30, 12)
		v := l - a*max(min(k-3, 9-k, 1), -1)
		return math.Floor(255*max(0, min(1, v)) + 0.5)
	}
	return rgb{component(0), component(8), component(4)}
}

// luminance and contrast follow WCAG 2.
func (c rgb) luminance() float64 {
	linear := func(v float64) float64 {
		v /= 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(c.r) + 0.7152*linear(c.g) + 0.0722*linear(c.b)
}

func contrast(a, b rgb) float64 {
	la, lb := a.luminance(), b.luminance()
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}
