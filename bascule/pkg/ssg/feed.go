package ssg

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// Atom feed types

type atomFeed struct {
	XMLName xml.Name    `xml:"feed"`
	XMLNS   string      `xml:"xmlns,attr"`
	Title   string      `xml:"title"`
	Link    atomLink    `xml:"link"`
	ID      string      `xml:"id"`
	Updated string      `xml:"updated"`
	Author  string      `xml:"author>name"` // required by RFC 4287
	Entries []atomEntry `xml:"entry"`
}

type atomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr,omitempty"`
}

type atomEntry struct {
	Title   string   `xml:"title"`
	Link    atomLink `xml:"link"`
	ID      string   `xml:"id"`
	Updated string   `xml:"updated"`
	Summary string   `xml:"summary,omitempty"`
	Content *atomContent `xml:"content,omitempty"`
}

type atomContent struct {
	Type  string `xml:"type,attr"`
	Value string `xml:",chardata"`
}

// generateFeed creates an Atom feed (feed.xml) in the output directory.
func generateFeed(outputDir string, config *SiteConfig, sections []Section) error {
	now := time.Now().Format(time.RFC3339)

	feed := atomFeed{
		XMLNS:   "http://www.w3.org/2005/Atom",
		Title:   config.Title,
		Link:    atomLink{Href: absoluteURL(config.BaseURL, "/")},
		ID:      absoluteURL(config.BaseURL, "/"),
		Updated: now,
		Author:  config.Title,
	}

	// Collect all pages from all sections (flat)
	var allPages []pageWithSection
	collectPages(sections, &allPages)

	// The most recent first, then the pages without a date.
	slices.SortStableFunc(allPages, func(a, b pageWithSection) int {
		return PageDate(b.page.FrontMatter).Compare(PageDate(a.page.FrontMatter))
	})

	// Limit entries
	limit := config.Build.FeedLimit
	if limit <= 0 {
		limit = 20
	}
	if len(allPages) > limit {
		allPages = allPages[:limit]
	}

	for _, ps := range allPages {
		updated := now
		if date := PageDate(ps.page.FrontMatter); !date.IsZero() {
			updated = date.Format(time.RFC3339)
		}
		entry := atomEntry{
			Title:   ps.page.Title,
			Link:    atomLink{Href: absoluteURL(config.BaseURL, ps.page.URL)},
			ID:      absoluteURL(config.BaseURL, ps.page.URL),
			Updated: updated,
		}
		if ps.page.Content != "" {
			entry.Content = &atomContent{
				Type:  "html",
				Value: addSubpath(ps.page.Content, config.Subpath()),
			}
		}
		feed.Entries = append(feed.Entries, entry)
	}

	data, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal feed : %w", err)
	}

	content := xml.Header + string(data) + "\n"
	return os.WriteFile(filepath.Join(outputDir, "feed.xml"), []byte(content), 0644)
}

type pageWithSection struct {
	page    Page
	section Section
}

func collectPages(sections []Section, result *[]pageWithSection) {
	for _, s := range sections {
		for _, p := range s.Pages {
			*result = append(*result, pageWithSection{page: p, section: s})
		}
		collectPages(s.Subsections, result)
	}
}
