package schema

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"bascule/pkg/ssg"
)

// IntrospectContent analyzes content/ and returns detected schemas per section.
func IntrospectContent(contentDir string) (map[string]SectionSchema, error) {
	entries, err := os.ReadDir(contentDir)
	if err != nil {
		return nil, fmt.Errorf("erreur lecture content/ : %w", err)
	}

	sections := make(map[string]SectionSchema)

	for _, entry := range entries {
		if !entry.IsDir() || ssg.IsHidden(entry.Name()) {
			continue
		}
		dirName := entry.Name()
		dirPath := filepath.Join(contentDir, dirName)

		var sectionFields []FieldDef
		var pageFieldsUnion map[string]any
		var sectionTitle string

		// Parse _index.md for section fields
		indexPath := filepath.Join(dirPath, "_index.md")
		if data, err := os.ReadFile(indexPath); err == nil {
			if raw, ok := readFrontMatter(data); ok {
				sectionFields = extractFieldDefs(raw)
				if t, ok := raw["title"].(string); ok && t != "" {
					sectionTitle = t
				}
			}
		}

		// Parse all pages (*.md except _index.md) for union of fields
		pageFieldsUnion = make(map[string]any)
		pageTitles := make(map[string]string)
		files, _ := os.ReadDir(dirPath)
		for _, f := range files {
			fname := f.Name()
			if f.IsDir() || ssg.IsHidden(fname) || fname == "_index.md" || !strings.HasSuffix(fname, ".md") {
				continue
			}
			filePath := filepath.Join(dirPath, fname)
			data, err := os.ReadFile(filePath)
			if err != nil {
				continue
			}
			raw, ok := readFrontMatter(data)
			if !ok {
				continue
			}
			for k, v := range raw {
				if _, exists := pageFieldsUnion[k]; !exists {
					pageFieldsUnion[k] = v
				}
			}
			pageName := strings.TrimSuffix(fname, ".md")
			if t, ok := raw["title"].(string); ok && t != "" {
				pageTitles[pageName] = t
			}
		}

		var pageFields []FieldDef
		if len(pageFieldsUnion) > 0 {
			pageFields = extractFieldDefs(pageFieldsUnion)
		}

		// Inject base schema fields
		sectionFields = mergeBaseFields(BaseSectionFields(), sectionFields)
		pageFields = mergeBaseFields(BasePageFields(), pageFields)

		// Collect tag values for fields of type "tags"
		pageFields = collectTagOptions(dirPath, pageFields)

		sections[dirName] = SectionSchema{
			SectionFields: sectionFields,
			PageFields:    pageFields,
			Title:         sectionTitle,
			PageTitles:    pageTitles,
		}
	}

	return sections, nil
}

// parseTOML decodes a TOML string into a flat map. No [extra] flattening.
func parseTOML(tomlStr string) (map[string]any, error) {
	var raw map[string]any
	if _, err := toml.Decode(tomlStr, &raw); err != nil {
		return nil, err
	}
	return raw, nil
}

// readFrontMatter returns the fields of a page, or false if there are none or if
// they cannot be read.
func readFrontMatter(content []byte) (map[string]any, bool) {
	fields, _, err := ssg.ParseFrontMatter(string(content))
	return fields, err == nil && len(fields) > 0
}

// inferFieldType deduces field type from key name and value.
func inferFieldType(key string, value any) string {
	if key == "content_source" {
		return "select"
	}
	switch v := value.(type) {
	case int64, float64:
		return "number"
	case bool:
		return "boolean"
	case []interface{}:
		// Check if all elements are strings → tags type
		allStrings := len(v) > 0
		for _, elem := range v {
			if _, ok := elem.(string); !ok {
				allStrings = false
				break
			}
		}
		if allStrings {
			return "tags"
		}
	}
	if _, ok := value.(time.Time); ok {
		return "date"
	}
	// "candidate" also contains "date": the value decides.
	if text, ok := value.(string); ok && strings.Contains(key, "date") {
		if text == "" && key == "date" || !ssg.PageDate(map[string]any{"date": text}).IsZero() {
			return "date"
		}
	}
	return "text"
}

// isNested tells if a form cannot show a value: a table, or a list of other things
// than texts.
func isNested(value any) bool {
	switch v := value.(type) {
	case map[string]any, []map[string]any:
		return true
	case []any:
		return slices.ContainsFunc(v, func(item any) bool { _, ok := item.(string); return !ok })
	}
	return false
}

// extractFieldDefs converts a raw map to a sorted slice of FieldDef.
func extractFieldDefs(rawMap map[string]any) []FieldDef {
	var fields []FieldDef
	for k, v := range rawMap {
		fields = append(fields, FieldDef{
			Name:   k,
			Type:   inferFieldType(k, v),
			Hidden: isNested(v),
		})
	}
	sort.Slice(fields, func(i, j int) bool {
		return fields[i].Name < fields[j].Name
	})
	return fields
}

// collectTagOptions scans pages in a section directory to collect all unique tag values
// for fields of type "tags", and stores them as Options on the FieldDef.
func collectTagOptions(sectionDir string, fields []FieldDef) []FieldDef {
	// Find tag field names
	tagFieldNames := make(map[string]bool)
	for _, f := range fields {
		if f.Type == "tags" {
			tagFieldNames[f.Name] = true
		}
	}
	if len(tagFieldNames) == 0 {
		return fields
	}

	// Collect values from all pages
	tagValues := make(map[string]map[string]bool) // fieldName → set of values
	for name := range tagFieldNames {
		tagValues[name] = make(map[string]bool)
	}

	files, _ := os.ReadDir(sectionDir)
	for _, f := range files {
		fname := f.Name()
		if f.IsDir() || ssg.IsHidden(fname) || fname == "_index.md" || !strings.HasSuffix(fname, ".md") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(sectionDir, fname))
		if err != nil {
			continue
		}
		raw, ok := readFrontMatter(data)
		if !ok {
			continue
		}
		for fieldName := range tagFieldNames {
			if arr, ok := raw[fieldName].([]interface{}); ok {
				for _, elem := range arr {
					if s, ok := elem.(string); ok {
						tagValues[fieldName][s] = true
					}
				}
			}
		}
	}

	// Inject options into fields
	for i, f := range fields {
		if vals, ok := tagValues[f.Name]; ok && len(vals) > 0 {
			sorted := make([]string, 0, len(vals))
			for v := range vals {
				sorted = append(sorted, v)
			}
			sort.Strings(sorted)
			var options []SelectOption
			for _, v := range sorted {
				options = append(options, SelectOption{Value: v, Label: v})
			}
			fields[i].Options = options
		}
	}

	return fields
}

// mergeBaseFields ensures base fields are present, with base properties as defaults.
func mergeBaseFields(base, detected []FieldDef) []FieldDef {
	fieldMap := make(map[string]FieldDef)

	// Start with base fields
	for _, f := range base {
		fieldMap[f.Name] = f
	}

	// Merge detected fields — detected values override base for type only
	for _, f := range detected {
		if existing, ok := fieldMap[f.Name]; ok {
			// Keep base properties (label, hidden, required, default) but use detected type if different
			if f.Type != "" && f.Type != existing.Type {
				existing.Type = f.Type
			}
			fieldMap[f.Name] = existing
		} else {
			fieldMap[f.Name] = f
		}
	}

	// Convert to sorted slice
	var result []FieldDef
	for _, f := range fieldMap {
		result = append(result, f)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})
	return result
}
