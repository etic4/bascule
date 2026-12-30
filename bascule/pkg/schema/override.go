package schema

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/BurntSushi/toml"
)

// schemaOverrideFile represents the structure of a _schema.toml file.
type schemaOverrideFile struct {
	Fields      map[string]fieldOverride `toml:"fields"`
	BlockStyles []blockStyleOverride     `toml:"block_styles"`
}

type fieldOverride struct {
	Type        *string        `toml:"type"`
	Label       *string        `toml:"label"`
	Required    *bool          `toml:"required"`
	Default     any            `toml:"default"`
	Placeholder *string        `toml:"placeholder"`
	Help        *string        `toml:"help"`
	Hidden      *bool          `toml:"hidden"`
	Options     []SelectOption `toml:"options"`
}

type blockStyleOverride struct {
	Name  string `toml:"name"`
	Label string `toml:"label"`
	Class string `toml:"class"`
}

// SchemaOverride contains parsed overrides from a _schema.toml file.
type SchemaOverride struct {
	Fields  map[string]fieldOverride
	Unknown []string // keys that have no meaning, such as "fields.date.requird"
}

// ReadSchemaOverride reads a _schema.toml file from a section directory.
func ReadSchemaOverride(sectionDir string) (*SchemaOverride, error) {
	path := filepath.Join(sectionDir, "_schema.toml")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("erreur lecture _schema.toml : %w", err)
	}

	var raw schemaOverrideFile
	meta, err := toml.Decode(string(data), &raw)
	if err != nil {
		return nil, fmt.Errorf("erreur parsing _schema.toml : %w", err)
	}

	override := &SchemaOverride{Fields: raw.Fields}
	for _, key := range meta.Undecoded() {
		override.Unknown = append(override.Unknown, key.String())
	}
	return override, nil
}

// MergeSchema merges introspected schema with overrides, property by property.
func MergeSchema(introspected SectionSchema, override *SchemaOverride) SectionSchema {
	if override == nil {
		return introspected
	}

	result := SectionSchema{
		SectionFields: introspected.SectionFields,
		PageFields:    mergeFieldsWithOverride(introspected.PageFields, override.Fields),
		Title:         introspected.Title,
		PageTitles:    introspected.PageTitles,
	}

	return result
}

// mergeFieldsWithOverride merges detected fields with override fields, property by property.
func mergeFieldsWithOverride(detected []FieldDef, overrides map[string]fieldOverride) []FieldDef {
	if len(overrides) == 0 {
		return detected
	}

	fieldMap := make(map[string]FieldDef)
	for _, f := range detected {
		fieldMap[f.Name] = f
	}

	for name, ov := range overrides {
		existing, exists := fieldMap[name]
		if !exists {
			// New field from override — add it
			existing = FieldDef{Name: name, Type: "text"}
		}

		// Merge property by property — only override what's specified
		if ov.Type != nil {
			existing.Type = *ov.Type
		}
		if ov.Label != nil {
			existing.Label = *ov.Label
		}
		if ov.Required != nil {
			existing.Required = *ov.Required
		}
		if ov.Default != nil {
			existing.Default = ov.Default
		}
		if ov.Placeholder != nil {
			existing.Placeholder = *ov.Placeholder
		}
		if ov.Help != nil {
			existing.Help = *ov.Help
		}
		if ov.Hidden != nil {
			existing.Hidden = *ov.Hidden
		}
		if len(ov.Options) > 0 {
			existing.Options = ov.Options
		}

		fieldMap[name] = existing
	}

	var result []FieldDef
	for _, f := range fieldMap {
		result = append(result, f)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})
	return result
}
