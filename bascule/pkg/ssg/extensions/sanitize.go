package extensions

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	cssColorHexRe = regexp.MustCompile(`^#[0-9a-fA-F]{3,8}$`)
	cssColorRGBRe = regexp.MustCompile(`(?i)^rgba?\(\s*(\d{1,3})\s*,\s*(\d{1,3})\s*,\s*(\d{1,3})\s*(?:,\s*[\d.]+\s*)?\)$`)
	cssLengthRe   = regexp.MustCompile(`^\d+(\.\d+)?(px|%|em|rem|vw|vh)?$`)
	// Whitelist: alphanumeric, parens, dots, commas, %, #, spaces, hyphens.
	// Rejects ; " ' < > { } which are dangerous in CSS/HTML contexts.
	cssValueRe = regexp.MustCompile(`^[a-zA-Z0-9().,%# -]+$`)
)

// CSS named colors (subset of the most common ones).
var cssNamedColors = map[string]bool{
	"black": true, "white": true, "red": true, "green": true, "blue": true,
	"yellow": true, "orange": true, "purple": true, "pink": true, "gray": true,
	"grey": true, "brown": true, "cyan": true, "magenta": true, "lime": true,
	"navy": true, "teal": true, "silver": true, "gold": true, "transparent": true,
	"inherit": true, "currentColor": true,
}

// Named colors mapped to hex for normalization (pendant of NAMED_COLORS_TO_HEX in colorUtils.js).
var cssNamedColorsToHex = map[string]string{
	"black": "#000000", "white": "#ffffff", "red": "#ff0000", "green": "#008000",
	"blue": "#0000ff", "yellow": "#ffff00", "orange": "#ffa500", "purple": "#800080",
	"pink": "#ffc0cb", "gray": "#808080", "grey": "#808080", "brown": "#a52a2a",
	"cyan": "#00ffff", "magenta": "#ff00ff", "lime": "#00ff00", "navy": "#000080",
	"teal": "#008080", "silver": "#c0c0c0", "gold": "#ffd700",
}

// SanitizeCSSColor validates a CSS color value (hex or named).
// Returns the value if valid, empty string otherwise.
func SanitizeCSSColor(v string) string {
	if cssColorHexRe.MatchString(v) {
		return v
	}
	if cssNamedColors[v] {
		return v
	}
	return ""
}

// NormalizeCSSColor converts any supported CSS color notation to `#rrggbb`.
// Accepts: `#abc`, `#abcdef` (+ `#abcdefgh` with alpha ignored), `rgb(r, g, b)`,
// `rgba(r, g, b, a)` (alpha ignored), and common named colors (red, yellow, ...).
// Returns the normalized `#rrggbb` string or "" if the value is invalid.
//
// Used at every entry/exit point of a color in bascule (highlight attr parser,
// callout renderer) to guarantee that only `#rrggbb` ever flows through.
func NormalizeCSSColor(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	if cssColorHexRe.MatchString(v) {
		return normalizeHex(v)
	}
	if m := cssColorRGBRe.FindStringSubmatch(v); m != nil {
		r, _ := strconv.Atoi(m[1])
		g, _ := strconv.Atoi(m[2])
		b, _ := strconv.Atoi(m[3])
		if r > 255 || g > 255 || b > 255 {
			return ""
		}
		return fmt.Sprintf("#%02x%02x%02x", r, g, b)
	}
	if h, ok := cssNamedColorsToHex[strings.ToLower(v)]; ok {
		return h
	}
	return ""
}

// normalizeHex converts a valid hex color to lowercase 6-digit form.
// Expands #abc → #aabbcc and drops the alpha channel of #aabbccdd.
// Assumes input has already been validated by cssColorHexRe.
func normalizeHex(v string) string {
	h := strings.ToLower(v[1:])
	switch len(h) {
	case 3:
		return fmt.Sprintf("#%c%c%c%c%c%c", h[0], h[0], h[1], h[1], h[2], h[2])
	case 6:
		return "#" + h
	case 8:
		return "#" + h[:6]
	default:
		return ""
	}
}

// SanitizeCSSLength validates a CSS length value (e.g. 100px, 50%, 2em).
// Returns the value if valid, empty string otherwise.
func SanitizeCSSLength(v string) string {
	if cssLengthRe.MatchString(v) {
		return v
	}
	return ""
}

// Dangerous CSS function names (case-insensitive check).
var cssDangerousFuncs = regexp.MustCompile(`(?i)(expression|url|import|javascript)\s*\(`)

// SanitizeCSSValue validates a generic CSS value (no dangerous characters).
// Returns the value if valid, empty string otherwise.
func SanitizeCSSValue(v string) string {
	if v == "" {
		return ""
	}
	if !cssValueRe.MatchString(v) {
		return ""
	}
	if cssDangerousFuncs.MatchString(v) {
		return ""
	}
	return v
}
