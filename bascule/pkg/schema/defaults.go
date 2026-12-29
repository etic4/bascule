package schema

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// GenerateDefaultsFile writes bascule.defaults.toml with the detected schema.
func GenerateDefaultsFile(root string, schemas map[string]SectionSchema) error {
	path := filepath.Join(root, "bascule.defaults.toml")

	var sb strings.Builder
	sb.WriteString("# Fichier généré automatiquement par Bascule — ne pas modifier.\n")
	sb.WriteString("# Pour personnaliser, créer _schema.toml dans chaque section.\n\n")

	sectionNames := make([]string, 0, len(schemas))
	for name := range schemas {
		sectionNames = append(sectionNames, name)
	}
	sort.Strings(sectionNames)

	for _, name := range sectionNames {
		cfg := schemas[name]
		sb.WriteString(fmt.Sprintf("[sections.%s]\n", name))
		if len(cfg.SectionFields) > 0 {
			sb.WriteString("section_fields = [\n")
			for _, f := range cfg.SectionFields {
				sb.WriteString(fmt.Sprintf("    {name = %q, type = %q},\n", f.Name, f.Type))
			}
			sb.WriteString("]\n")
		}
		if len(cfg.PageFields) > 0 {
			sb.WriteString("page_fields = [\n")
			for _, f := range cfg.PageFields {
				sb.WriteString(fmt.Sprintf("    {name = %q, type = %q},\n", f.Name, f.Type))
			}
			sb.WriteString("]\n")
		}
		sb.WriteString("\n")
	}

	return os.WriteFile(path, []byte(sb.String()), 0644)
}

// BuildSiteSchema builds a complete SiteSchema from content, with overrides applied.
func BuildSiteSchema(root string) (*SiteSchema, error) {
	contentDir := filepath.Join(root, "content")

	// Introspect
	introspected, err := IntrospectContent(contentDir)
	if err != nil {
		return nil, err
	}

	// Generate defaults file
	if err := GenerateDefaultsFile(root, introspected); err != nil {
		return nil, fmt.Errorf("erreur génération defaults : %w", err)
	}

	// Apply per-section overrides
	result := make(map[string]SectionSchema)
	for name, schema := range introspected {
		sectionDir := filepath.Join(contentDir, name)
		override, err := ReadSchemaOverride(sectionDir)
		if err != nil {
			return nil, fmt.Errorf("erreur lecture _schema.toml pour %q : %w", name, err)
		}
		result[name] = MergeSchema(schema, override)
	}

	// Read site title
	title := ""
	siteTomlPath := filepath.Join(root, "site.toml")
	if data, err := os.ReadFile(siteTomlPath); err == nil {
		if parsed, err := parseTOML(string(data)); err == nil {
			if t, ok := parsed["title"].(string); ok {
				title = t
			}
		}
	}

	// Aggregate all tags globally across sections
	globalTags := make(map[string]bool)
	for _, schema := range result {
		for _, f := range schema.PageFields {
			if f.Type == "tags" {
				for _, opt := range f.Options {
					globalTags[opt.Value] = true
				}
			}
		}
	}

	// Build sorted global tag list
	var tags []string
	for tag := range globalTags {
		tags = append(tags, tag)
	}
	sort.Strings(tags)

	// Update each tags field's Options with the global list, inject in sections that don't have one
	if len(tags) > 0 {
		globalOptions := make([]SelectOption, len(tags))
		for i, tag := range tags {
			globalOptions[i] = SelectOption{Value: tag, Label: tag}
		}
		for name, schema := range result {
			hasTagsField := false
			for i, f := range schema.PageFields {
				if f.Type == "tags" {
					schema.PageFields[i].Options = globalOptions
					hasTagsField = true
				}
			}
			if !hasTagsField {
				schema.PageFields = append(schema.PageFields, FieldDef{
					Name: "tags", Type: "tags", Label: "Tags", Options: globalOptions,
				})
			}
			result[name] = schema
		}
	}

	// Inject content_source select field in all sections
	csOptions := collectContentSourceOptions(contentDir, introspected)
	for name, schema := range result {
		if !hasField(schema.PageFields, "content_source") {
			schema.PageFields = append(schema.PageFields, FieldDef{
				Name: "content_source", Type: "select", Label: "Source de contenu",
				Options: csOptions,
			})
		} else {
			for i, f := range schema.PageFields {
				if f.Name == "content_source" {
					schema.PageFields[i].Options = csOptions
				}
			}
		}
		if !hasField(schema.SectionFields, "content_source") {
			schema.SectionFields = append(schema.SectionFields, FieldDef{
				Name: "content_source", Type: "select", Label: "Source de contenu",
				Options: csOptions,
			})
		} else {
			for i, f := range schema.SectionFields {
				if f.Name == "content_source" {
					schema.SectionFields[i].Options = csOptions
				}
			}
		}
		result[name] = schema
	}

	return &SiteSchema{
		Title:    title,
		Sections: result,
		Tags:     tags,
	}, nil
}

// hasField checks if a field with the given name exists in a slice of FieldDef.
func hasField(fields []FieldDef, name string) bool {
	for _, f := range fields {
		if f.Name == name {
			return true
		}
	}
	return false
}

// collectContentSourceOptions builds content_source SelectOption list
// from already-introspected section schemas (no extra file I/O except for home page).
func collectContentSourceOptions(contentDir string, schemas map[string]SectionSchema) []SelectOption {
	var options []SelectOption

	// Home page
	indexPath := filepath.Join(contentDir, "_index.md")
	if data, err := os.ReadFile(indexPath); err == nil {
		homeTitle := "Accueil"
		if tomlStr, ok := extractFrontMatterTOML(string(data)); ok {
			if raw, err := parseTOML(tomlStr); err == nil {
				if t, ok := raw["title"].(string); ok && t != "" {
					homeTitle = t
				}
			}
		}
		options = append(options, SelectOption{Value: "_index", Label: homeTitle})
	}

	// Sections and pages — from already-parsed data
	for name, schema := range schemas {
		sectionLabel := schema.Title
		if sectionLabel == "" {
			sectionLabel = name
		}
		options = append(options, SelectOption{Value: name, Label: sectionLabel})

		for pageName, pageTitle := range schema.PageTitles {
			options = append(options, SelectOption{
				Value: name + "/" + pageName,
				Label: sectionLabel + " → " + pageTitle,
			})
		}
	}

	sort.Slice(options, func(i, j int) bool {
		if options[i].Label != options[j].Label {
			return options[i].Label < options[j].Label
		}
		return options[i].Value < options[j].Value
	})
	return options
}
