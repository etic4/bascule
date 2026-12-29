package extensions

import "testing"

// Test vectors shared with margadmin/src/lib/utils/slugify.test.js
// to guarantee Go/JS parity.
func TestSlugify(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Déploiement", "deploiement"},
		{"À propos de nous", "a-propos-de-nous"},
		{"  Espaces  multiples  ", "espaces-multiples"},
		{"L'été en Méditerranée", "lete-en-mediterranee"},       // apostrophe ASCII U+0027
		{"L\u2019été en Méditerranée", "lete-en-mediterranee"},    // apostrophe typographique U+2019 — même résultat
		{"FAQ & Questions", "faq-questions"},
		{"123 Numéros", "123-numeros"},
		{"---Tirets---", "tirets"},
		{"", ""},
		{"Œuvres récentes", "uvres-recentes"},
		{"Heading with CAPS", "heading-with-caps"},
		{"café crème", "cafe-creme"},
		{"Événements à venir", "evenements-a-venir"},
		{"Mot\u00a0collé", "mot-colle"},                                  // non-breaking space U+00A0
		{"Retour\r\nchariot", "retour-chariot"},                          // CRLF
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := Slugify(tt.input)
			if got != tt.expected {
				t.Errorf("Slugify(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}
