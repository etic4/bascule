package extensions

import (
	"testing"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
)

func TestFrenchIDs_Generate(t *testing.T) {
	ids := parser.NewIDs(parser.WithIDGenerator(frenchIDs{}))

	tests := []struct {
		input    string
		expected string
	}{
		{"Introduction", "introduction"},
		{"Déploiement", "deploiement"},
		{"À propos", "a-propos"},
	}

	for _, tt := range tests {
		got := string(ids.Generate([]byte(tt.input), ast.KindHeading))
		if got != tt.expected {
			t.Errorf("Generate(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestFrenchIDs_Duplicates(t *testing.T) {
	ids := parser.NewIDs(parser.WithIDGenerator(frenchIDs{}))

	got1 := string(ids.Generate([]byte("Note"), ast.KindHeading))
	got2 := string(ids.Generate([]byte("Note"), ast.KindHeading))
	got3 := string(ids.Generate([]byte("Note"), ast.KindHeading))

	if got1 != "note" {
		t.Errorf("first = %q, want %q", got1, "note")
	}
	if got2 != "note-1" {
		t.Errorf("second = %q, want %q", got2, "note-1")
	}
	if got3 != "note-2" {
		t.Errorf("third = %q, want %q", got3, "note-2")
	}
}

func TestFrenchIDs_EmptyFallback(t *testing.T) {
	ids := parser.NewIDs(parser.WithIDGenerator(frenchIDs{}))

	got := string(ids.Generate([]byte(""), ast.KindHeading))
	if got != "heading" {
		t.Errorf("Generate(\"\") = %q, want %q", got, "heading")
	}

	got2 := string(ids.Generate([]byte(""), ast.KindHeading))
	if got2 != "heading-1" {
		t.Errorf("second Generate(\"\") = %q, want %q", got2, "heading-1")
	}
}

func TestFrenchIDs_Put(t *testing.T) {
	ids := parser.NewIDs(parser.WithIDGenerator(frenchIDs{}))

	ids.Put([]byte("existing"))
	got := string(ids.Generate([]byte("existing"), ast.KindHeading))
	if got != "existing-1" {
		t.Errorf("Generate after Put = %q, want %q", got, "existing-1")
	}
}
