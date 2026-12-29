package schema

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadSchemaOverride(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "_schema.toml"), []byte(`
[fields.title]
label = "Titre de l'article"
required = true
placeholder = "Entrez le titre..."

[fields.date]
label = "Date de publication"
required = true

[fields.author]
label = "Auteur"

[fields.image]
label = "Image principale"
type = "image"
help = "Image affichée en haut de l'article"

[fields.weight]
hidden = true

[fields.category]
type = "select"
label = "Catégorie"
options = [
    { value = "actualites", label = "Actualités" },
    { value = "evenements", label = "Événements" },
]
`), 0644)

	override, err := ReadSchemaOverride(dir)
	if err != nil {
		t.Fatalf("ReadSchemaOverride: %v", err)
	}
	if override == nil {
		t.Fatal("override should not be nil")
	}
	if len(override.Fields) != 6 {
		t.Errorf("expected 6 field overrides, got %d", len(override.Fields))
	}
	if *override.Fields["title"].Label != "Titre de l'article" {
		t.Error("title label incorrect")
	}
	if *override.Fields["image"].Type != "image" {
		t.Error("image type should be overridden to 'image'")
	}
	if len(override.Fields["category"].Options) != 2 {
		t.Error("category should have 2 options")
	}
}

func TestReadSchemaOverrideNotFound(t *testing.T) {
	dir := t.TempDir()
	override, err := ReadSchemaOverride(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if override != nil {
		t.Error("override should be nil when file doesn't exist")
	}
}

func TestMergeSchemaPropertyByProperty(t *testing.T) {
	introspected := SectionSchema{
		PageFields: []FieldDef{
			{Name: "title", Type: "text", Label: "Titre", Required: true},
			{Name: "author", Type: "text"},
			{Name: "image", Type: "text"},
			{Name: "weight", Type: "number", Hidden: true},
		},
	}

	labelAuthor := "Auteur"
	typeImage := "image"
	helpImage := "Photo principale"

	override := &SchemaOverride{
		Fields: map[string]fieldOverride{
			"author": {Label: &labelAuthor},
			"image":  {Type: &typeImage, Help: &helpImage},
		},
	}

	result := MergeSchema(introspected, override)

	// author: label should be overridden, type preserved
	for _, f := range result.PageFields {
		switch f.Name {
		case "author":
			if f.Label != "Auteur" {
				t.Errorf("author label = %q, want 'Auteur'", f.Label)
			}
			if f.Type != "text" {
				t.Errorf("author type = %q, want 'text' (preserved)", f.Type)
			}
		case "image":
			if f.Type != "image" {
				t.Errorf("image type = %q, want 'image' (overridden)", f.Type)
			}
			if f.Help != "Photo principale" {
				t.Errorf("image help = %q", f.Help)
			}
		case "weight":
			if !f.Hidden {
				t.Error("weight should stay hidden (not overridden)")
			}
		case "title":
			if !f.Required {
				t.Error("title should stay required")
			}
		}
	}
}

func TestMergeSchemaNewFields(t *testing.T) {
	introspected := SectionSchema{
		PageFields: []FieldDef{
			{Name: "title", Type: "text"},
		},
	}

	typeSelect := "select"
	labelCat := "Catégorie"

	override := &SchemaOverride{
		Fields: map[string]fieldOverride{
			"category": {
				Type:  &typeSelect,
				Label: &labelCat,
				Options: []SelectOption{
					{Value: "a", Label: "A"},
					{Value: "b", Label: "B"},
				},
			},
		},
	}

	result := MergeSchema(introspected, override)

	found := false
	for _, f := range result.PageFields {
		if f.Name == "category" {
			found = true
			if f.Type != "select" {
				t.Errorf("category type = %q", f.Type)
			}
			if len(f.Options) != 2 {
				t.Errorf("category options count = %d", len(f.Options))
			}
		}
	}
	if !found {
		t.Error("category field should be added from override")
	}
}

func TestMergeSchemaNoOverride(t *testing.T) {
	introspected := SectionSchema{
		PageFields: []FieldDef{{Name: "title", Type: "text"}},
	}
	result := MergeSchema(introspected, nil)
	if len(result.PageFields) != 1 {
		t.Error("should return introspected as-is")
	}
}
