package extensions

import (
	"bytes"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
)

// Suite de régression côté bascule (fix niveau 2).
//
// Garanties vérifiées :
//   - Le parser highlight accepte `{#hex}`, `{rgb(...)}`, `{rgba(...)}` et
//     normalise toujours en `#rrggbb` via NormalizeCSSColor.
//   - Le renderer callout utilise NormalizeCSSColor sur bg/text/border et sur
//     les couleurs de gradient. Les `rgb(r, g, b)` legacy se soignent au rendu.
//   - Le tokenizer paren-aware (parseContainerHeader, splitRespectingParens)
//     permet de lire `bg=rgb(r, g, b)` et `gradient=to-right,rgb(...),rgb(...)`
//     sans casser sur les espaces / virgules internes.
//
// Le pattern observé en production (JS) est :
//   ==–– 📧 =={rgb(226, 232, 240)}**==INFOS=={rgb(226, 232, 240)}**== ...
// Après le fix, l'éditeur ne produit plus de rgb() sur le disque. Ces tests
// documentent ce que bascule fait des fichiers déjà contaminés avant le fix.

// --- Highlight : {rgb(...)} / {rgba(...)} / {#hex} convergent vers #hex ---

func TestHighlight_rgbAttr_normalizedToHex(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(NewHighlightExtension()))

	tests := []struct {
		name    string
		input   string
		wantCol string
		wantTxt string
	}{
		{"rgb avec espaces", "==x=={rgb(226, 232, 240)}\n", "#e2e8f0", "x"},
		{"rgb sans espaces", "==x=={rgb(0,0,0)}\n", "#000000", "x"},
		{"rgba ignore alpha", "==x=={rgba(255, 0, 0, 0.5)}\n", "#ff0000", "x"},
		{"hex 3 étendu", "==x=={#abc}\n", "#aabbcc", "x"},
		{"hex 6 passthrough lowercased", "==x=={#ABCDEF}\n", "#abcdef", "x"},
		{"hex commun", "==x=={#e2e8f0}\n", "#e2e8f0", "x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := md.Convert([]byte(tt.input), &buf); err != nil {
				t.Fatalf("convert: %v", err)
			}
			out := buf.String()
			want := `<mark style="background-color: ` + tt.wantCol + `">` + tt.wantTxt + `</mark>`
			if !strings.Contains(out, want) {
				t.Errorf("attendu %q, obtenu : %q", want, out)
			}
			// L'attribut est consommé : plus aucune trace de {rgb... ou {#...
			if strings.Contains(out, "{rgb") || strings.Contains(out, "{rgba") || strings.Contains(out, "{#") {
				t.Errorf("attribut devrait être consommé, obtenu : %q", out)
			}
		})
	}
}

func TestHighlight_invalidAttr_leavesDefault(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(NewHighlightExtension()))

	// `{invalid}` ne matche pas le regex élargi → reste en texte.
	input := "==x=={invalid}\n"
	var buf bytes.Buffer
	if err := md.Convert([]byte(input), &buf); err != nil {
		t.Fatalf("convert: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, `<mark style="background-color: #fef08a">x</mark>`) {
		t.Errorf("attendu couleur par défaut, obtenu : %q", out)
	}
	if !strings.Contains(out, "{invalid}") {
		t.Errorf("attendu `{invalid}` en texte (non consommé), obtenu : %q", out)
	}
}

// --- Callout : bg=rgb(...) et dérivés normalisent en #hex ---

func TestCallout_rgbAttrs_normalizedToHex(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(
		NewFencedDivExtension(map[string]string{}),
	))

	tests := []struct {
		name     string
		input    string
		contains []string
	}{
		{
			"bg=rgb(r, g, b)",
			":::callout bg=rgb(226, 232, 240)\n\nx\n\n:::\n",
			[]string{"background-color: #e2e8f0"},
		},
		{
			"bg=rgba avec alpha ignoré",
			":::callout bg=rgba(226, 232, 240, 0.5)\n\nx\n\n:::\n",
			[]string{"background-color: #e2e8f0"},
		},
		{
			"bg + text + border en rgb() combiné",
			":::callout bg=rgb(255, 0, 0) text=rgb(0, 0, 0) border=rgb(0, 0, 255)\n\nx\n\n:::\n",
			[]string{
				"background-color: #ff0000",
				"color: #000000",
				"border-left: 3px solid #0000ff",
			},
		},
		{
			"bg=#hex pass-through",
			":::callout bg=#f0f4f8\n\nx\n\n:::\n",
			[]string{"background-color: #f0f4f8"},
		},
		{
			"mix hex + rgb",
			":::callout bg=#ff0000 text=rgb(0, 0, 0)\n\nx\n\n:::\n",
			[]string{"background-color: #ff0000", "color: #000000"},
		},
		{
			"named color → hex",
			":::callout bg=red\n\nx\n\n:::\n",
			[]string{"background-color: #ff0000"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := md.Convert([]byte(tt.input), &buf); err != nil {
				t.Fatalf("convert: %v", err)
			}
			out := buf.String()
			for _, s := range tt.contains {
				if !strings.Contains(out, s) {
					t.Errorf("attendu %q dans la sortie, obtenu : %q", s, out)
				}
			}
			// Le HTML final ne doit plus contenir de rgb()
			if strings.Contains(out, "rgb(") {
				t.Errorf("HTML contient encore rgb() : %q", out)
			}
		})
	}
}

// --- Callout gradient : rgb() interne préservé et normalisé ---

func TestCallout_gradientRGB_preservedAndNormalized(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(
		NewFencedDivExtension(map[string]string{}),
	))

	tests := []struct {
		name     string
		input    string
		contains string
	}{
		{
			"gradient rgb interne",
			":::callout gradient=to-right,rgb(255, 0, 0),rgb(0, 0, 255)\n\nx\n\n:::\n",
			"linear-gradient(to right, #ff0000, #0000ff)",
		},
		{
			"gradient rgba avec alpha",
			":::callout gradient=to-bottom,rgba(0, 0, 0, 0.5),rgba(255, 255, 255, 1)\n\nx\n\n:::\n",
			"linear-gradient(to bottom, #000000, #ffffff)",
		},
		{
			"gradient hex (compat)",
			":::callout gradient=to-right,#ff0000,#0000ff\n\nx\n\n:::\n",
			"linear-gradient(to right, #ff0000, #0000ff)",
		},
		{
			"gradient mix hex + rgb",
			":::callout gradient=45deg,#ff0000,rgb(0, 255, 0)\n\nx\n\n:::\n",
			"linear-gradient(45deg, #ff0000, #00ff00)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := md.Convert([]byte(tt.input), &buf); err != nil {
				t.Fatalf("convert: %v", err)
			}
			out := buf.String()
			if !strings.Contains(out, tt.contains) {
				t.Errorf("attendu %q, obtenu : %q", tt.contains, out)
			}
			if strings.Contains(out, "rgb(") {
				t.Errorf("HTML contient encore rgb() : %q", out)
			}
		})
	}
}

func TestCallout_gradientInvalid_dropped(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(
		NewFencedDivExtension(map[string]string{}),
	))

	// Une seule couleur invalide → gradient entièrement jeté.
	input := ":::callout gradient=to-right,notacolor,#0000ff\n\nx\n\n:::\n"
	var buf bytes.Buffer
	if err := md.Convert([]byte(input), &buf); err != nil {
		t.Fatalf("convert: %v", err)
	}
	out := buf.String()
	if strings.Contains(out, "linear-gradient") {
		t.Errorf("gradient avec couleur invalide devrait être jeté, obtenu : %q", out)
	}
}

// --- Pipeline complet : le pattern production legacy est complètement soigné ---

func TestIntegration_productionPattern_healedByPipeline(t *testing.T) {
	md := allExtensions()

	// Pattern historique qui contaminait les fichiers content.
	input := "Un ==–– 📧 =={rgb(226, 232, 240)}**==INFOS=={rgb(226, 232, 240)}**== et inscriptions=={rgb(226, 232, 240)} ici.\n"
	var buf bytes.Buffer
	if err := md.Convert([]byte(input), &buf); err != nil {
		t.Fatalf("convert: %v", err)
	}
	out := buf.String()

	// Plus aucune trace visible de `{rgb(...)}` pour l'utilisateur.
	if strings.Contains(out, "{rgb(") {
		t.Errorf("`{rgb(...)}` devrait avoir été consommé et normalisé, obtenu : %q", out)
	}
	if strings.Contains(out, "rgb(") {
		t.Errorf("plus aucun rgb() ne devrait apparaître dans le HTML, obtenu : %q", out)
	}
	// Le contenu textuel reste lisible
	if !strings.Contains(out, "INFOS") {
		t.Errorf("`INFOS` devrait être présent, obtenu : %q", out)
	}
	if !strings.Contains(out, "inscriptions") {
		t.Errorf("`inscriptions` devrait être présent, obtenu : %q", out)
	}
}

// --- Compat arrière : les contenus 100% hex continuent de marcher ---

func TestIntegration_hexOnly_unchanged(t *testing.T) {
	md := allExtensions()

	input := ":::callout bg=#f0f4f8 text=#333 border=#3b82f6\n\nUn ==mot=={#ff0000} surligné.\n\n:::\n"
	var buf bytes.Buffer
	if err := md.Convert([]byte(input), &buf); err != nil {
		t.Fatalf("convert: %v", err)
	}
	out := buf.String()

	wantBits := []string{
		"background-color: #f0f4f8",
		"color: #333333", // normalisé en 6 chiffres
		"border-left: 3px solid #3b82f6",
		`<mark style="background-color: #ff0000">mot</mark>`,
	}
	for _, s := range wantBits {
		if !strings.Contains(out, s) {
			t.Errorf("attendu %q, obtenu : %q", s, out)
		}
	}
}
