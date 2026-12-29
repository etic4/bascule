package ssg

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// ReadSiteConfig reads and parses site.toml from the project root.
func ReadSiteConfig(root string) (*SiteConfig, error) {
	path := filepath.Join(root, "site.toml")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("erreur lecture site.toml : %w", err)
	}
	var config SiteConfig
	if _, err := toml.Decode(string(data), &config); err != nil {
		return nil, fmt.Errorf("erreur parsing site.toml : %w", err)
	}
	// Defaults
	if config.Language == "" {
		config.Language = "fr"
	}
	if config.Build.OutputDir == "" {
		config.Build.OutputDir = "public"
	}
	if config.Build.ExternalLinksTargetBlank == nil {
		t := true
		config.Build.ExternalLinksTargetBlank = &t
	}
	return &config, nil
}
