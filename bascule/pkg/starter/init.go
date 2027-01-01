package starter

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// AvailableTemplates returns the list of available starter template names.
func AvailableTemplates() []string {
	return []string{"minimal", "blog", "doc"}
}

// InitProject creates a new project from a starter template.
func InitProject(template, targetDir string) error {
	// Check template exists
	templateDir := "templates/" + template
	entries, err := fs.ReadDir(templatesFS, templateDir)
	if err != nil {
		return fmt.Errorf("modèle '%s' introuvable (disponibles : minimal, blog, doc)", template)
	}
	if len(entries) == 0 {
		return fmt.Errorf("template '%s' est vide", template)
	}

	// Check target doesn't exist or is empty
	if info, err := os.Stat(targetDir); err == nil {
		if !info.IsDir() {
			return fmt.Errorf("'%s' existe et n'est pas un dossier", targetDir)
		}
		dirEntries, _ := os.ReadDir(targetDir)
		if len(dirEntries) > 0 {
			return fmt.Errorf("'%s' n'est pas vide : choisissez un dossier vide, ou qui n'existe pas encore", targetDir)
		}
	}

	// Copy template files
	return fs.WalkDir(templatesFS, templateDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Compute relative path
		relPath, _ := filepath.Rel(templateDir, path)
		destPath := filepath.Join(targetDir, relPath)

		if d.IsDir() {
			return os.MkdirAll(destPath, 0755)
		}

		data, err := templatesFS.ReadFile(path)
		if err != nil {
			return fmt.Errorf("lecture %s : %w", path, err)
		}

		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			return err
		}

		return os.WriteFile(destPath, data, 0644)
	})
}
