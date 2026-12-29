package extensions

import (
	"reflect"
	"testing"
)

func TestParseContainerHeader_nominal(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantName  string
		wantAttrs map[string]string
	}{
		{
			name:      "nom seul",
			input:     "callout",
			wantName:  "callout",
			wantAttrs: map[string]string{},
		},
		{
			name:     "nom + hex",
			input:    "callout bg=#f0f4f8 text=#333",
			wantName: "callout",
			wantAttrs: map[string]string{
				"bg":   "#f0f4f8",
				"text": "#333",
			},
		},
		{
			name:     "gradient compact hex",
			input:    "callout gradient=to-right,#ff0000,#0000ff",
			wantName: "callout",
			wantAttrs: map[string]string{
				"gradient": "to-right,#ff0000,#0000ff",
			},
		},
		{
			name:     "image path",
			input:    "callout bgimage=/medias/photo.jpg",
			wantName: "callout",
			wantAttrs: map[string]string{
				"bgimage": "/medias/photo.jpg",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, attrs := parseContainerHeader(tt.input)
			if name != tt.wantName {
				t.Errorf("name = %q, want %q", name, tt.wantName)
			}
			if !reflect.DeepEqual(attrs, tt.wantAttrs) {
				t.Errorf("attrs = %v, want %v", attrs, tt.wantAttrs)
			}
		})
	}
}

func TestParseContainerHeader_withSpacesInParens(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantAttrs map[string]string
	}{
		{
			name:      "bg=rgb(r, g, b) reste groupé",
			input:     "callout bg=rgb(226, 232, 240)",
			wantAttrs: map[string]string{"bg": "rgb(226, 232, 240)"},
		},
		{
			name:      "rgba avec alpha",
			input:     "callout bg=rgba(226, 232, 240, 0.5)",
			wantAttrs: map[string]string{"bg": "rgba(226, 232, 240, 0.5)"},
		},
		{
			name:  "plusieurs rgb sur même ligne",
			input: "callout bg=rgb(0, 0, 0) text=rgb(255, 255, 255)",
			wantAttrs: map[string]string{
				"bg":   "rgb(0, 0, 0)",
				"text": "rgb(255, 255, 255)",
			},
		},
		{
			name:      "gradient avec rgb() interne",
			input:     "callout gradient=to-right,rgb(255, 0, 0),rgb(0, 0, 255)",
			wantAttrs: map[string]string{"gradient": "to-right,rgb(255, 0, 0),rgb(0, 0, 255)"},
		},
		{
			name:  "mix hex + rgb",
			input: "callout bg=rgb(1, 2, 3) border=#333",
			wantAttrs: map[string]string{
				"bg":     "rgb(1, 2, 3)",
				"border": "#333",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, attrs := parseContainerHeader(tt.input)
			if !reflect.DeepEqual(attrs, tt.wantAttrs) {
				t.Errorf("attrs = %v, want %v", attrs, tt.wantAttrs)
			}
		})
	}
}

func TestParseContainerHeader_quoted(t *testing.T) {
	_, attrs := parseContainerHeader(`callout bg="rgb(1, 2, 3)"`)
	if attrs["bg"] != "rgb(1, 2, 3)" {
		t.Errorf("bg = %q, want rgb(1, 2, 3)", attrs["bg"])
	}

	_, attrs = parseContainerHeader(`callout title="Hello world"`)
	if attrs["title"] != "Hello world" {
		t.Errorf("title = %q, want `Hello world`", attrs["title"])
	}
}

func TestParseContainerHeader_robust(t *testing.T) {
	// Whitespaces multiples
	_, attrs := parseContainerHeader("  callout   bg=#fff   text=#000  ")
	if attrs["bg"] != "#fff" || attrs["text"] != "#000" {
		t.Errorf("whitespaces multiples : attrs = %v", attrs)
	}

	// Token sans `=` ignoré
	_, attrs = parseContainerHeader("callout bg=#fff garbage text=#000")
	if attrs["bg"] != "#fff" || attrs["text"] != "#000" {
		t.Errorf("token sans = : attrs = %v", attrs)
	}
	if _, ok := attrs["garbage"]; ok {
		t.Errorf("garbage ne devrait pas être une clé")
	}

	// Ligne vide
	name, attrs := parseContainerHeader("")
	if name != "" || len(attrs) != 0 {
		t.Errorf("ligne vide : name=%q attrs=%v", name, attrs)
	}

	// Parenthèse déséquilibrée — ne plante pas
	_, attrs = parseContainerHeader("callout bg=rgb(1,2,3")
	_ = attrs // comportement de best-effort, on veut juste pas paniquer
}

func TestSplitRespectingParens(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"hex 3 parts", "to right, #ff0000, #0000ff", []string{"to right", " #ff0000", " #0000ff"}},
		{"rgb interne préservé", "to right, rgb(255, 0, 0), rgb(0, 0, 255)",
			[]string{"to right", " rgb(255, 0, 0)", " rgb(0, 0, 255)"}},
		{"rgba imbriqué", "to bottom, rgba(0, 0, 0, 0.5), rgba(255, 255, 255, 1)",
			[]string{"to bottom", " rgba(0, 0, 0, 0.5)", " rgba(255, 255, 255, 1)"}},
		{"mix hex/rgb", "45deg, #ff0000, rgb(0, 255, 0)",
			[]string{"45deg", " #ff0000", " rgb(0, 255, 0)"}},
		{"chaîne vide", "", []string{""}},
		{"sans virgule", "foo", []string{"foo"}},
		{"virgule seule", ",", []string{"", ""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := splitRespectingParens(tt.input, ',')
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
