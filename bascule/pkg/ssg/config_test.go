package ssg

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"bascule/pkg/media"
)

func TestReadSiteConfig(t *testing.T) {
	dir := t.TempDir()
	content := `
title = "Mon Site"
base_url = "https://monsite.fr"
description = "Un site de test"
language = "fr"

[build]
output_dir = "public"

[[block_styles]]
name = "highlight"
label = "Mise en avant"
class = "bloc-highlight"

[[block_styles]]
name = "alerte"
label = "Alerte"
class = "bloc-alerte"
`
	os.WriteFile(filepath.Join(dir, "site.toml"), []byte(content), 0644)

	config, err := ReadSiteConfig(dir)
	if err != nil {
		t.Fatalf("ReadSiteConfig error: %v", err)
	}
	if config.Title != "Mon Site" {
		t.Errorf("title = %q, want %q", config.Title, "Mon Site")
	}
	if config.BaseURL != "https://monsite.fr" {
		t.Errorf("base_url = %q, want %q", config.BaseURL, "https://monsite.fr")
	}
	if len(config.BlockStyles) != 2 {
		t.Errorf("block_styles count = %d, want 2", len(config.BlockStyles))
	}
	if config.BlockStyles[0].Name != "highlight" {
		t.Errorf("block_styles[0].name = %q, want %q", config.BlockStyles[0].Name, "highlight")
	}
	if config.BlockStyles[0].Class != "bloc-highlight" {
		t.Errorf("block_styles[0].class = %q, want %q", config.BlockStyles[0].Class, "bloc-highlight")
	}
}

func TestReadSiteConfigDefaults(t *testing.T) {
	dir := t.TempDir()
	content := `title = "Minimal"`
	os.WriteFile(filepath.Join(dir, "site.toml"), []byte(content), 0644)

	config, err := ReadSiteConfig(dir)
	if err != nil {
		t.Fatalf("ReadSiteConfig error: %v", err)
	}
	if config.Language != "fr" {
		t.Errorf("language = %q, want %q", config.Language, "fr")
	}
	if config.Build.OutputDir != "public" {
		t.Errorf("output_dir = %q, want %q", config.Build.OutputDir, "public")
	}
	if config.Build.ExternalLinksTargetBlank == nil || !*config.Build.ExternalLinksTargetBlank {
		t.Error("external_links_target_blank should default to true")
	}
}

func TestReadSiteConfigNotFound(t *testing.T) {
	_, err := ReadSiteConfig("/nonexistent")
	if err == nil {
		t.Error("expected error for missing site.toml")
	}
}

func TestMediaConfigDefaultsPerField(t *testing.T) {
	config := &SiteConfig{Medias: MediasConfig{JPEGQuality: 60, MaxOriginalWidth: 2000}}
	want := media.Config{Widths: []int{320, 640, 1024}, MaxOriginalWidth: 2000, ThumbnailWidth: 150, JPEGQuality: 60}
	if got := config.MediaConfig(); !reflect.DeepEqual(got, want) {
		t.Errorf("MediaConfig() = %+v, attendu %+v", got, want)
	}
}

func TestSnapshotsKeepDays(t *testing.T) {
	for content, want := range map[string]int{
		"":                            30,
		"[snapshots]\nkeep_days = 90": 90,
		"[snapshots]\nkeep_days = 0":  0,
	} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "site.toml"), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
		config, err := ReadSiteConfig(dir)
		if err != nil {
			t.Fatal(err)
		}
		if got := *config.Snapshots.KeepDays; got != want {
			t.Errorf("%q : keep_days = %d, attendu %d", content, got, want)
		}
	}

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "site.toml"), []byte("[snapshots]\nkeep_days = -1"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadSiteConfig(dir); err == nil {
		t.Error("une durée négative doit être refusée")
	}
}
