package extensions

import "testing"

func TestSanitizeCSSColor(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"#fff", "#fff"},
		{"#ff00ff", "#ff00ff"},
		{"#f0f4f8", "#f0f4f8"},
		{"#FF00FF80", "#FF00FF80"},
		{"red", "red"},
		{"transparent", "transparent"},
		{"currentColor", "currentColor"},
		// Rejected
		{`#f0f4f8"><script>alert(1)</script>`, ""},
		{"#f0f4f8;color:red", ""},
		{"rgb(255,0,0)", ""},
		{"javascript:alert(1)", ""},
		{"", ""},
		{"notacolor", ""},
	}
	for _, tt := range tests {
		got := SanitizeCSSColor(tt.input)
		if got != tt.want {
			t.Errorf("SanitizeCSSColor(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestSanitizeCSSLength(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"100px", "100px"},
		{"50%", "50%"},
		{"2em", "2em"},
		{"1.5rem", "1.5rem"},
		{"100", "100"},
		{"0", "0"},
		// Rejected
		{"100px;background:url(evil)", ""},
		{`100px"><script>`, ""},
		{"abc", ""},
		{"-10px", ""},
	}
	for _, tt := range tests {
		got := SanitizeCSSLength(tt.input)
		if got != tt.want {
			t.Errorf("SanitizeCSSLength(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestNormalizeCSSColor(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		// --- hex #rrggbb (pass-through lowercased) ---
		{"hex6 lower", "#abcdef", "#abcdef"},
		{"hex6 upper", "#ABCDEF", "#abcdef"},
		{"hex6 common", "#e2e8f0", "#e2e8f0"},

		// --- hex #rgb (expanded) ---
		{"hex3 lower", "#abc", "#aabbcc"},
		{"hex3 upper", "#FFF", "#ffffff"},
		{"hex3 red", "#f00", "#ff0000"},

		// --- hex #rrggbbaa (alpha dropped) ---
		{"hex8 drops alpha", "#aabbccdd", "#aabbcc"},

		// --- rgb() → #hex ---
		{"rgb black", "rgb(0, 0, 0)", "#000000"},
		{"rgb white", "rgb(255, 255, 255)", "#ffffff"},
		{"rgb production", "rgb(226, 232, 240)", "#e2e8f0"},
		{"rgb red", "rgb(255, 0, 0)", "#ff0000"},
		{"rgb no spaces", "rgb(255,0,0)", "#ff0000"},
		{"rgb extra spaces", "rgb(  255 ,  0 ,  0  )", "#ff0000"},
		{"rgb uppercase", "RGB(255, 0, 0)", "#ff0000"},
		{"rgb small values", "rgb(1, 2, 3)", "#010203"},

		// --- rgba() → #hex (alpha dropped) ---
		{"rgba with float", "rgba(255, 0, 0, 0.5)", "#ff0000"},
		{"rgba alpha 1", "rgba(226, 232, 240, 1)", "#e2e8f0"},
		{"rgba alpha 0", "rgba(0, 0, 0, 0)", "#000000"},

		// --- named colors → #hex ---
		{"named red", "red", "#ff0000"},
		{"named black", "black", "#000000"},
		{"named white", "white", "#ffffff"},
		{"named yellow", "yellow", "#ffff00"},
		{"named gray", "gray", "#808080"},
		{"named grey", "grey", "#808080"},
		{"named case-insensitive", "Red", "#ff0000"},

		// --- whitespace tolerance ---
		{"hex trimmed", "  #ff0000  ", "#ff0000"},
		{"rgb trimmed", "  rgb(255, 0, 0)  ", "#ff0000"},

		// --- rejections ---
		{"empty", "", ""},
		{"whitespace only", "   ", ""},
		{"hex invalid chars", "#zzzzzz", ""},
		{"hex too short", "#ab", ""},
		{"hex 4 chars", "#abcd", ""},
		{"hex 5 chars", "#abcde", ""},
		{"hex 7 chars", "#abcdefg", ""},
		{"rgb out of range", "rgb(256, 0, 0)", ""},
		{"rgb big number", "rgb(0, 999, 0)", ""},
		{"rgb incomplete 2 args", "rgb(255, 0)", ""},
		{"rgb empty", "rgb()", ""},
		{"rgb unclosed", "rgb(255, 0, 0", ""},
		{"rgb with %", "rgb(100%, 0%, 0%)", ""},
		{"hsl not supported", "hsl(120, 50%, 50%)", ""},
		{"named unknown", "burntsienna", ""},
		{"javascript injection", "javascript:alert(1)", ""},
		{"url function", "url(bad.png)", ""},
		{"expression", "expression(1)", ""},
		{"html injection", `#f0f4f8"><script>`, ""},
		{"semicolon", "#f0f4f8;color:red", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NormalizeCSSColor(tt.input)
			if got != tt.want {
				t.Errorf("NormalizeCSSColor(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestNormalizeCSSColor_idempotent(t *testing.T) {
	inputs := []string{
		"#abc", "#ABCDEF", "rgb(1, 2, 3)", "rgba(4, 5, 6, 0.7)",
		"red", "gray", "#e2e8f0", "rgb(226, 232, 240)",
	}
	for _, v := range inputs {
		once := NormalizeCSSColor(v)
		twice := NormalizeCSSColor(once)
		if once != twice {
			t.Errorf("non-idempotent pour %q : once=%q twice=%q", v, once, twice)
		}
	}
}

func TestSanitizeCSSValue(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"brightness(1.2)", "brightness(1.2)"},
		{"rotate(90deg)", "rotate(90deg)"},
		{"brightness(1.2) contrast(0.9)", "brightness(1.2) contrast(0.9)"},
		{"none", "none"},
		// Rejected
		{`brightness(1);"><script>alert(1)</script>`, ""},
		{"url(javascript:alert(1))", ""},  // rejected: contains ':'
		{"expression(alert(1))", ""},      // rejected: dangerous CSS function
		{"", ""},
	}
	for _, tt := range tests {
		got := SanitizeCSSValue(tt.input)
		if got != tt.want {
			t.Errorf("SanitizeCSSValue(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
