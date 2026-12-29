package ssg

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"

	"bascule/pkg/media"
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
	if config.Snapshots.KeepDays == nil {
		days := 30
		config.Snapshots.KeepDays = &days
	}
	if *config.Snapshots.KeepDays < 0 {
		return nil, fmt.Errorf("site.toml : keep_days doit être positif, ou 0 pour tout garder")
	}
	return &config, nil
}

// MediaConfig returns the media settings, with defaults for those not set.
func (c *SiteConfig) MediaConfig() media.Config {
	mc := media.DefaultConfig()
	if len(c.Medias.Widths) > 0 {
		mc.Widths = c.Medias.Widths
	}
	if c.Medias.MaxOriginalWidth > 0 {
		mc.MaxOriginalWidth = c.Medias.MaxOriginalWidth
	}
	if c.Medias.ThumbnailWidth > 0 {
		mc.ThumbnailWidth = c.Medias.ThumbnailWidth
	}
	if c.Medias.JPEGQuality > 0 {
		mc.JPEGQuality = c.Medias.JPEGQuality
	}
	return mc
}
