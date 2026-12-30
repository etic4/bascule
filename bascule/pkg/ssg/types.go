package ssg

// SiteConfig represents the site.toml configuration.
type SiteConfig struct {
	Title       string       `toml:"title"`
	BaseURL     string       `toml:"base_url"`
	Description string       `toml:"description"`
	Language    string       `toml:"language"`
	Build       BuildConfig  `toml:"build"`
	BlockStyles []BlockStyle `toml:"block_styles"`
	Menu        MenuConfig   `toml:"menu"`
	Medias      MediasConfig `toml:"medias"`
	Snapshots   SnapshotsConfig `toml:"snapshots"`
}

// MenuConfig describes what the main menu of the site can display.
type MenuConfig struct {
	MaxSections int `toml:"max_sections"` // sections at the root of content/, 0: no limit
}

// MediasConfig holds media processing settings.
type MediasConfig struct {
	Widths           []int `toml:"widths"`
	MaxOriginalWidth int   `toml:"max_original_width"`
	ThumbnailWidth   int   `toml:"thumbnail_width"`
	JPEGQuality      int   `toml:"jpeg_quality"`
}

// SnapshotsConfig holds the history settings.
type SnapshotsConfig struct {
	KeepDays *int `toml:"keep_days"` // nil: default, 0: keep everything
}

// BuildConfig holds build-related settings.
type BuildConfig struct {
	OutputDir                string `toml:"output_dir"`
	ExternalLinksTargetBlank *bool  `toml:"external_links_target_blank"`
	GenerateFeed             bool   `toml:"generate_feed"`
	FeedLimit                int    `toml:"feed_limit"`
}

// BlockStyle defines a named content block style.
type BlockStyle struct {
	Name  string `toml:"name"`
	Label string `toml:"label"`
	Class string `toml:"class"`
}

// Section represents a content section (directory with _index.md).
type Section struct {
	Name        string         // Directory name (slug)
	Title       string         // From front matter
	Content     string         // HTML rendered from _index.md body
	URL         string         // Root-relative URL (/blog/)
	Weight      int64          // Sort order
	Pages       []Page         // Child pages, in order: see ComparePages
	Subsections []Section      // Nested sections
	FrontMatter map[string]any // All front matter fields
}

// Page represents a content page (individual .md file).
type Page struct {
	Name    string         // File name without .md
	Title   string         // From front matter
	Content string         // HTML rendered from markdown body
	URL     string         // Root-relative URL (/blog/mon-article/)
	Weight  int64          // Sort order
	Draft   bool           // If true, excluded from build
	Section *Section       // Parent section reference
	FrontMatter map[string]any // All front matter fields
}
