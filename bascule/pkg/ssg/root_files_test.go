package ssg

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBuildRootFilesAndNotFoundPage(t *testing.T) {
	dir := createFullTestSite(t)
	for name, content := range map[string]string{
		"racine/robots.txt":               "User-agent: *",
		"racine/.nojekyll":                "",
		"racine/.well-known/security.txt": "Contact: a",
		"racine/index.html":               "not this one",
		"racine/blog":                     "a file with the name of a section",
		"templates/404.html":              `{% extends "base.html" %}{% block content %}Perdu, {{ site.title }}{% endblock %}`,
		"racine/404.html":                 "not this one",
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := Build(dir); err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{
		"robots.txt":               "User-agent: *",
		".nojekyll":                "",
		".well-known/security.txt": "Contact: a",
		"404.html":                 "Perdu, Site Test",
		"index.html":               "<!DOCTYPE html>",
		"blog/index.html":          "<!DOCTYPE html>",
	} {
		if got := readFileStr(t, filepath.Join(dir, "public", file)); !strings.Contains(got, want) {
			t.Errorf("%s: %q not found in %q", file, want, got)
		}
	}
	if sitemap := readFileStr(t, filepath.Join(dir, "public", "sitemap.xml")); strings.Contains(sitemap, "404") {
		t.Error("the 404 page must not be in the sitemap")
	}

	config, err := ReadSiteConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	_, conflicts, err := RootFiles(dir, config)
	if want := []string{"404.html", "blog", "index.html"}; err != nil || !slices.Equal(conflicts, want) {
		t.Errorf("conflicts: %v, %v, want %v", conflicts, err, want)
	}
}

func TestOutputDirCannotBeRacine(t *testing.T) {
	dir := createFullTestSite(t)
	setOutputDir(t, dir, "racine")
	if err := Build(dir); err == nil {
		t.Error("the build would delete the sources")
	}
}
