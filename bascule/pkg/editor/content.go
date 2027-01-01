package editor

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"bascule/pkg/atomicfile"
	"bascule/pkg/ssg"
)

// ErrConflict is returned when the expected file hash doesn't match the current file.
var ErrConflict = errors.New("conflit : le fichier a été modifié par un autre utilisateur")

// ContentNode represents a section or page in the content tree.
type ContentNode struct {
	Name      string        `json:"name"`
	Path      string        `json:"path"`
	IsSection bool          `json:"is_section"`
	Title     string        `json:"title"`
	Weight    int64         `json:"weight"`
	Draft     bool          `json:"draft"`
	Children  []ContentNode `json:"children"`

	date time.Time
}

// FileContent is the result of reading a markdown file.
type FileContent struct {
	FrontMatter map[string]any `json:"front_matter"`
	Body        string         `json:"body"`
	Hash        string         `json:"hash"`
}

// ContentDir returns the absolute path to the content/ directory.
func ContentDir(root string) string {
	return filepath.Join(root, "content")
}

// SafePath validates and resolves a relative path under content/.
func SafePath(root, relPath string) (string, error) {
	contentDir := ContentDir(root)
	full := filepath.Join(contentDir, relPath)
	abs, err := filepath.Abs(full)
	if err != nil {
		return "", fmt.Errorf("chemin invalide : %w", err)
	}
	contentAbs, err := filepath.Abs(contentDir)
	if err != nil {
		return "", fmt.Errorf("dossier content introuvable : %w", err)
	}
	if !strings.HasPrefix(abs, contentAbs+string(filepath.Separator)) && abs != contentAbs {
		return "", fmt.Errorf("accès interdit : chemin hors de content/")
	}
	return abs, nil
}

// ListContent walks content/ and returns the section/page tree.
func ListContent(root string) ([]ContentNode, error) {
	contentDir := ContentDir(root)
	entries, err := os.ReadDir(contentDir)
	if err != nil {
		return nil, fmt.Errorf("erreur lecture content/ : %w", err)
	}

	sections := []ContentNode{}
	for _, entry := range entries {
		if !entry.IsDir() || ssg.IsHidden(entry.Name()) {
			continue
		}
		dirName := entry.Name()
		dirPath := filepath.Join(contentDir, dirName)
		indexPath := filepath.Join(dirPath, "_index.md")

		title := dirName
		var weight int64
		var byDate bool
		if data, err := os.ReadFile(indexPath); err == nil {
			fm, _, _ := ssg.ParseFrontMatter(string(data))
			byDate = ssg.SortsByDate(fm)
			if t, ok := fm["title"].(string); ok && t != "" {
				title = t
			}
			if w, ok := fm["weight"].(int64); ok {
				weight = w
			}
		}

		// Pages and subsections in this section
		children := []ContentNode{}
		files, _ := os.ReadDir(dirPath)
		for _, f := range files {
			fname := f.Name()
			if ssg.IsHidden(fname) || fname == "_index.md" || (!f.IsDir() && !strings.HasSuffix(fname, ".md")) {
				continue
			}
			if f.IsDir() {
				// Subsection (1 level only)
				subDirPath := filepath.Join(dirPath, fname)
				subIndexPath := filepath.Join(subDirPath, "_index.md")
				subTitle := fname
				var subWeight int64
				var subByDate bool
				if data, err := os.ReadFile(subIndexPath); err == nil {
					fm, _, _ := ssg.ParseFrontMatter(string(data))
					subByDate = ssg.SortsByDate(fm)
					if t, ok := fm["title"].(string); ok && t != "" {
						subTitle = t
					}
					if w, ok := fm["weight"].(int64); ok {
						subWeight = w
					}
				}
				subChildren := []ContentNode{}
				subFiles, _ := os.ReadDir(subDirPath)
				for _, sf := range subFiles {
					sfName := sf.Name()
					if sf.IsDir() || ssg.IsHidden(sfName) || sfName == "_index.md" || !strings.HasSuffix(sfName, ".md") {
						continue
					}
					spName := strings.TrimSuffix(sfName, ".md")
					spPath := filepath.Join(subDirPath, sfName)
					spTitle := spName
					var spWeight int64
					var spDraft bool
					var spDate time.Time
					if data, err := os.ReadFile(spPath); err == nil {
						fm, _, _ := ssg.ParseFrontMatter(string(data))
						spDate = ssg.PageDate(fm)
						if t, ok := fm["title"].(string); ok && t != "" {
							spTitle = t
						}
						if w, ok := fm["weight"].(int64); ok {
							spWeight = w
						}
						if d, ok := fm["draft"].(bool); ok {
							spDraft = d
						}
					}
					subChildren = append(subChildren, ContentNode{
						Name:      spName,
						Path:      fmt.Sprintf("%s/%s/%s", dirName, fname, sfName),
						IsSection: false,
						Title:     spTitle,
						Weight:    spWeight,
						Children:  []ContentNode{},
						Draft:     spDraft,
						date:      spDate,
					})
				}
				sortPages(subChildren, subByDate)
				children = append(children, ContentNode{
					Name:      fname,
					Path:      fmt.Sprintf("%s/%s/", dirName, fname),
					IsSection: true,
					Title:     subTitle,
					Weight:    subWeight,
					Children:  subChildren,
				})
				continue
			}
			pageName := strings.TrimSuffix(fname, ".md")
			filePath := filepath.Join(dirPath, fname)
			pageTitle := pageName
			var pageWeight int64
			var pageDraft bool
			var pageDate time.Time
			if data, err := os.ReadFile(filePath); err == nil {
				fm, _, _ := ssg.ParseFrontMatter(string(data))
				pageDate = ssg.PageDate(fm)
				if t, ok := fm["title"].(string); ok && t != "" {
					pageTitle = t
				}
				if w, ok := fm["weight"].(int64); ok {
					pageWeight = w
				}
				if d, ok := fm["draft"].(bool); ok {
					pageDraft = d
				}
			}
			children = append(children, ContentNode{
				Name:      pageName,
				Path:      fmt.Sprintf("%s/%s", dirName, fname),
				IsSection: false,
				Title:     pageTitle,
				Weight:    pageWeight,
				Draft:     pageDraft,
				date:      pageDate,
				Children:  []ContentNode{},
			})
		}
		sortPages(children, byDate)

		sections = append(sections, ContentNode{
			Name:      dirName,
			Path:      fmt.Sprintf("%s/", dirName),
			IsSection: true,
			Title:     title,
			Weight:    weight,
			Children:  children,
		})
	}
	sortNodes(sections)

	// Prepend home page (content/_index.md) if it exists
	indexPath := filepath.Join(contentDir, "_index.md")
	if data, err := os.ReadFile(indexPath); err == nil {
		fm, _, _ := ssg.ParseFrontMatter(string(data))
		title := "home"
		if t, ok := fm["title"].(string); ok && t != "" {
			title = t
		}
		home := ContentNode{
			Name:      "_index",
			Path:      "_index.md",
			IsSection: false,
			Title:     title,
			Weight:    -1,
			Children:  []ContentNode{},
		}
		sections = append([]ContentNode{home}, sections...)
	}

	return sections, nil
}

// pagePath is SafePath for a page: the other files, such as _schema.toml, would be
// damaged if they were written as one.
func pagePath(root, relPath string) (string, error) {
	if !strings.HasSuffix(relPath, ".md") {
		return "", fmt.Errorf("%q n'est pas une page", relPath)
	}
	return SafePath(root, relPath)
}

// ReadFile reads a markdown file and separates front matter from body.
func ReadFile(root, relPath string) (FileContent, error) {
	absPath, err := pagePath(root, relPath)
	if err != nil {
		return FileContent{}, err
	}
	data, err := os.ReadFile(absPath)
	if err != nil {
		return FileContent{}, fmt.Errorf("erreur lecture fichier : %w", err)
	}
	hash := fmt.Sprintf("%x", sha256.Sum256(data))
	fm, body, err := ssg.ParseFrontMatter(string(data))
	if err != nil {
		return FileContent{}, err
	}
	return FileContent{FrontMatter: fm, Body: body, Hash: hash}, nil
}

// ComputeFileHash returns the SHA-256 hex hash of a file under content/.
func ComputeFileHash(root, relPath string) (string, error) {
	absPath, err := SafePath(root, relPath)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(absPath)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256(data)), nil
}

// WriteFileChecked writes a markdown file only if its current hash matches expectedHash.
// Returns ErrConflict on mismatch.
//
// The browser sends the whole front matter back in JSON, where a date is a text.
// The fields that did not change keep the value they have in the file.
func WriteFileChecked(root, relPath, expectedHash string, fm map[string]any, body string) error {
	current, err := ReadFile(root, relPath)
	if err != nil {
		return err
	}
	if current.Hash != expectedHash {
		return ErrConflict
	}
	for name, value := range fm {
		if before, ok := current.FrontMatter[name]; ok && sameJSON(before, value) {
			fm[name] = before
		}
	}
	return WriteFile(root, relPath, fm, body)
}

// WriteNewFile is WriteFile for a page that did not exist when it was opened.
// Returns ErrConflict if it now does.
func WriteNewFile(root, relPath string, fm map[string]any, body string) error {
	absPath, err := pagePath(root, relPath)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(absPath); err == nil {
		return ErrConflict
	}
	return WriteFile(root, relPath, fm, body)
}

func sameJSON(a, b any) bool {
	x, errX := json.Marshal(a)
	y, errY := json.Marshal(b)
	return errX == nil && errY == nil && bytes.Equal(x, y)
}

// WriteFile writes a markdown file with front matter and body.
func WriteFile(root, relPath string, fm map[string]any, body string) error {
	absPath, err := pagePath(root, relPath)
	if err != nil {
		return err
	}
	content, err := ssg.SerializeFrontMatter(fm, body)
	if err != nil {
		return err
	}
	return atomicfile.WriteFile(absPath, []byte(content), 0644)
}

// Reorder gives the files increasing weights, in the order of paths. Nothing is
// written if one of them cannot be read. A section may have lost its _index.md:
// it has no weight.
func Reorder(root string, paths []string) error {
	changed := map[string]FileContent{}
	for i, path := range paths {
		file, err := ReadFile(root, path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if weight := int64(i+1) * 10; file.FrontMatter["weight"] != weight {
			file.FrontMatter["weight"] = weight
			changed[path] = file
		}
	}
	for path, file := range changed {
		if err := WriteFile(root, path, file.FrontMatter, strings.TrimSuffix(file.Body, "\n")); err != nil {
			return err
		}
	}
	return nil
}

// CreateSection creates a new section (directory + _index.md), with its other fields.
func CreateSection(root, slug, title string, weight int64, fields map[string]any) error {
	if err := ssg.CheckSectionName(slug); err != nil {
		return err
	}
	sectionDir := filepath.Join(ContentDir(root), slug)
	if _, err := os.Stat(sectionDir); err == nil {
		return fmt.Errorf("la section '%s' existe déjà", slug)
	}
	names, err := ssg.SectionNames(root)
	if err != nil {
		return err
	}
	// An unreadable site.toml sets no limit: publishing reports it.
	if config, err := ssg.ReadSiteConfig(root); err == nil && config.MenuIsFull(len(names)) {
		return fmt.Errorf("%w (max_sections = %d dans site.toml)", ssg.ErrMenuFull, config.Menu.MaxSections)
	}
	if err := os.MkdirAll(sectionDir, 0755); err != nil {
		return fmt.Errorf("erreur création dossier : %w", err)
	}
	fm := map[string]any{}
	maps.Copy(fm, fields)
	fm["title"], fm["weight"] = title, weight
	content, err := ssg.SerializeFrontMatter(fm, "")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(sectionDir, "_index.md"), []byte(content), 0644)
}

// CreatePage creates a new page in a section, with its other fields.
func CreatePage(root, section, slug, title string, weight int64, fields map[string]any) error {
	if err := ssg.CheckName(slug); err != nil {
		return err
	}
	sectionDir, err := SafePath(root, section)
	if err != nil {
		return err
	}
	if content, err := SafePath(root, "."); err != nil || sectionDir == content {
		return errors.New("une page doit être dans une section")
	}
	if _, err := os.Stat(sectionDir); os.IsNotExist(err) {
		return fmt.Errorf("section '%s' introuvable", section)
	}
	pagePath := filepath.Join(sectionDir, slug+".md")
	if CheckSlugExists(root, section, slug) {
		return fmt.Errorf("'%s' existe déjà dans '%s'", slug, section)
	}
	fm := map[string]any{}
	maps.Copy(fm, fields)
	fm["title"], fm["weight"] = title, weight
	// Without a date, the page would be the last of a section sorted by date.
	if fm["date"] != nil {
		// this value decides
	} else if data, err := os.ReadFile(filepath.Join(sectionDir, "_index.md")); err == nil {
		if index, _, _ := ssg.ParseFrontMatter(string(data)); ssg.SortsByDate(index) {
			fm["date"] = time.Now().Format(time.DateOnly)
		}
	}
	content, err := ssg.SerializeFrontMatter(fm, "")
	if err != nil {
		return err
	}
	return os.WriteFile(pagePath, []byte(content), 0644)
}

// DeleteContent removes a file or directory under content/, except the last
// section of the site.
func DeleteContent(root, relPath string) error {
	absPath, err := SafePath(root, relPath)
	if err != nil {
		return err
	}
	contentAbs, err := SafePath(root, ".")
	if err != nil {
		return err
	}
	if absPath == contentAbs {
		return fmt.Errorf("suppression interdite : content/ ne peut pas être supprimé")
	}
	info, err := os.Stat(absPath)
	if err != nil {
		return fmt.Errorf("chemin introuvable : %w", err)
	}
	if info.IsDir() {
		if filepath.Dir(absPath) == contentAbs {
			names, err := ssg.SectionNames(root)
			if err != nil {
				return err
			}
			if len(names) <= 1 {
				return ssg.ErrLastSection
			}
		}
		return os.RemoveAll(absPath)
	}
	return os.Remove(absPath)
}

// CreateSubsection creates a new subsection (directory + _index.md) inside a parent section.
func CreateSubsection(root, parent, slug, title string, weight int64, fields map[string]any) error {
	if err := ssg.CheckSectionName(slug); err != nil {
		return err
	}
	parentDir, err := SafePath(root, parent)
	if err != nil {
		return err
	}
	if _, err := os.Stat(parentDir); os.IsNotExist(err) {
		return fmt.Errorf("section parente '%s' introuvable", parent)
	}
	subDir := filepath.Join(parentDir, slug)
	if CheckSlugExists(root, parent, slug) {
		return fmt.Errorf("'%s' existe déjà dans '%s'", slug, parent)
	}
	if err := os.MkdirAll(subDir, 0755); err != nil {
		return fmt.Errorf("erreur création dossier : %w", err)
	}
	fm := map[string]any{}
	maps.Copy(fm, fields)
	fm["title"], fm["weight"] = title, weight
	content, err := ssg.SerializeFrontMatter(fm, "")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(subDir, "_index.md"), []byte(content), 0644)
}

// CheckSlugExists returns true if a page or subsection with that slug already exists in the given section.
func CheckSlugExists(root, section, slug string) bool {
	if ssg.CheckName(slug) != nil {
		return false
	}
	sectionDir, err := SafePath(root, section)
	if err != nil {
		return false
	}
	// Check as page
	pagePath := filepath.Join(sectionDir, slug+".md")
	if _, err := os.Stat(pagePath); err == nil {
		return true
	}
	// Check as subsection
	subDir := filepath.Join(sectionDir, slug)
	if _, err := os.Stat(subDir); err == nil {
		return true
	}
	return false
}

// sortPages puts the pages of a section in the same order as on the site. The
// subsections, displayed after them, keep the order of their weights.
func sortPages(nodes []ContentNode, byDate bool) {
	slices.SortStableFunc(nodes, func(a, b ContentNode) int {
		if byDate && a.IsSection != b.IsSection {
			if a.IsSection {
				return 1
			}
			return -1
		}
		return ssg.ComparePages(byDate, a.date, b.date, a.Weight, b.Weight)
	})
}

func sortNodes(nodes []ContentNode) {
	sort.SliceStable(nodes, func(i, j int) bool {
		return nodes[i].Weight < nodes[j].Weight
	})
}
