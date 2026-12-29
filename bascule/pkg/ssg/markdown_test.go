package ssg

import (
	"testing"
)

func TestParseFrontMatter(t *testing.T) {
	input := `+++
title = "Mon Article"
weight = 3
draft = true
date_event = "15 avril 2026"
horaire = "14h – 17h"
+++

Contenu markdown ici.
`
	fm, body, err := ParseFrontMatter(input)
	if err != nil {
		t.Fatalf("ParseFrontMatter error: %v", err)
	}
	if fm["title"] != "Mon Article" {
		t.Errorf("title = %v, want %q", fm["title"], "Mon Article")
	}
	if fm["weight"].(int64) != 3 {
		t.Errorf("weight = %v, want 3", fm["weight"])
	}
	if fm["draft"] != true {
		t.Errorf("draft = %v, want true", fm["draft"])
	}
	if fm["date_event"] != "15 avril 2026" {
		t.Errorf("date_event = %v, want %q", fm["date_event"], "15 avril 2026")
	}
	if body != "Contenu markdown ici.\n" {
		t.Errorf("body = %q", body)
	}
}

func TestParseFrontMatterNoFrontMatter(t *testing.T) {
	input := "Just markdown content."
	fm, body, err := ParseFrontMatter(input)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if len(fm) != 0 {
		t.Errorf("fm should be empty, got %v", fm)
	}
	if body != input {
		t.Errorf("body = %q, want %q", body, input)
	}
}

func TestParseFrontMatterUnterminated(t *testing.T) {
	input := "+++\ntitle = \"Test\"\n"
	_, _, err := ParseFrontMatter(input)
	if err == nil {
		t.Error("expected error for unterminated front matter")
	}
}

func TestParseFrontMatterNoExtraFlattening(t *testing.T) {
	// In Bascule, [extra] is NOT special — all fields are flat section
	input := `+++
title = "Test"

[extra]
custom = "value"
+++

Body
`
	fm, _, err := ParseFrontMatter(input)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	// [extra] should remain as a sub-map, NOT flattened
	if _, ok := fm["extra"]; !ok {
		t.Error("expected 'extra' key to remain as sub-map")
	}
}

func TestSerializeFrontMatter(t *testing.T) {
	fm := map[string]any{
		"title":  "Mon Article",
		"weight": int64(3),
		"draft":  false,
	}
	result, err := SerializeFrontMatter(fm, "Contenu ici.")
	if err != nil {
		t.Fatalf("SerializeFrontMatter error: %v", err)
	}
	// Re-parse to verify roundtrip
	fm2, body, err := ParseFrontMatter(result)
	if err != nil {
		t.Fatalf("Re-parse error: %v", err)
	}
	if fm2["title"] != "Mon Article" {
		t.Errorf("title roundtrip = %v", fm2["title"])
	}
	if body != "Contenu ici.\n" {
		t.Errorf("body roundtrip = %q", body)
	}
}

func TestSerializeFrontMatterEmptyBody(t *testing.T) {
	fm := map[string]any{"title": "Test"}
	result, err := SerializeFrontMatter(fm, "")
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	fm2, body, err := ParseFrontMatter(result)
	if err != nil {
		t.Fatalf("Re-parse error: %v", err)
	}
	if fm2["title"] != "Test" {
		t.Errorf("title = %v", fm2["title"])
	}
	if body != "" {
		t.Errorf("body should be empty, got %q", body)
	}
}
