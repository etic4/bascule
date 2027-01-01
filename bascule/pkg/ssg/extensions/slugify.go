package extensions

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// ligatures are the letters that NFD does not decompose.
var ligatures = strings.NewReplacer("œ", "oe", "Œ", "oe", "æ", "ae", "Æ", "ae", "ß", "ss", "ø", "o", "Ø", "o", "ł", "l", "Ł", "l")

// Slugify generates a URL-safe slug from text.
// Mirrors the JS implementation in bascule/ui/static/slugify.js:
// expand ligatures, NFD normalize, strip combining diacritical marks, lowercase,
// keep only a-z 0-9 space hyphen, spaces→hyphen, collapse hyphens, trim hyphens.
func Slugify(text string) string {
	// NFD decompose (é → e + combining acute)
	nfd := norm.NFD.String(ligatures.Replace(text))

	// Strip combining marks (U+0300–U+036F) and filter allowed chars
	var buf strings.Builder
	for _, r := range nfd {
		if r >= 0x0300 && r <= 0x036f {
			continue
		}
		low := unicode.ToLower(r)
		if (low >= 'a' && low <= 'z') || (low >= '0' && low <= '9') {
			buf.WriteRune(low)
		} else if unicode.IsSpace(r) || low == '-' {
			buf.WriteByte('-')
		}
		// everything else is dropped
	}

	// Collapse consecutive hyphens
	s := buf.String()
	for strings.Contains(s, "--") {
		s = strings.ReplaceAll(s, "--", "-")
	}

	// Trim leading/trailing hyphens
	s = strings.Trim(s, "-")

	return s
}
