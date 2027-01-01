package ssg

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// The rules that the content of a site follows, whether it is edited by hand or
// in the admin: "bascule validate" and the admin both apply them.

var (
	ErrLastSection = errors.New("un site doit garder au moins une section")
	ErrMenuFull    = errors.New("le menu du site ne peut pas afficher plus de sections")
)

// ReservedNames are the addresses that a section would take from the site
// itself or from the admin.
var ReservedNames = []string{"admin", "api", "css", "static", "medias"}

// IsReservedName ignores the case.
func IsReservedName(name string) bool {
	return slices.Contains(ReservedNames, strings.ToLower(name))
}

// IsHidden tells if an entry of content/ is a file of the system or of an editor,
// such as .obsidian/ or ._page.md. It is not part of the site.
func IsHidden(name string) bool { return strings.HasPrefix(name, ".") }

// CheckName rejects names that would not designate a single visible entry
// directly inside their parent directory.
func CheckName(name string) error {
	if name == "" || strings.HasPrefix(name, ".") || name == "_index" || strings.ContainsAny(name, "/\\\x00") {
		return fmt.Errorf("nom invalide : %q", name)
	}
	return nil
}

// CheckSectionName is CheckName for a new section.
func CheckSectionName(name string) error {
	if IsReservedName(name) {
		return fmt.Errorf("le nom '%s' est réservé et ne peut pas être utilisé comme section", name)
	}
	return CheckName(name)
}

// SectionNames returns the sections at the root of content/, which are the
// entries of the main menu.
func SectionNames(root string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, "content"))
	if err != nil {
		return nil, fmt.Errorf("erreur lecture content/ : %w", err)
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() && !IsHidden(entry.Name()) {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}

// RootFiles returns the entries of racine/, which are copied to the root of the
// published site. Those that have the name of something the build writes there
// are left out, and returned in conflicts.
func RootFiles(root string, config *SiteConfig) (names, conflicts []string, err error) {
	entries, err := os.ReadDir(filepath.Join(root, "racine"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("lecture racine/ : %w", err)
	}
	taken, err := SectionNames(root)
	if err != nil {
		return nil, nil, err
	}
	taken = append(taken, "index.html", "sitemap.xml", "css", "static", "medias")
	if config.Build.GenerateFeed {
		taken = append(taken, "feed.xml")
	}
	if hasNotFoundPage(root) {
		taken = append(taken, "404.html")
	}
	for _, entry := range entries {
		if slices.Contains(taken, entry.Name()) {
			conflicts = append(conflicts, entry.Name())
		} else {
			names = append(names, entry.Name())
		}
	}
	return names, conflicts, nil
}

// hasNotFoundPage tells if the site has a template for the page that web servers
// display for a wrong address.
func hasNotFoundPage(root string) bool {
	_, err := os.Stat(filepath.Join(root, "templates", "404.html"))
	return err == nil
}

// MenuIsFull tells if no section can be added to a site that has count of them.
func (c *SiteConfig) MenuIsFull(count int) bool {
	return c.Menu.MaxSections > 0 && count >= c.Menu.MaxSections
}
