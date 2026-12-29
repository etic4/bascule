// Package media handles image upload, resize, compression, and thumbnail generation.
package media

import (
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/disintegration/imaging"
)

// Config holds media processing settings from site.toml.
type Config struct {
	Widths            []int `toml:"widths"`              // Variant widths (e.g. [320, 640, 1024])
	MaxOriginalWidth  int   `toml:"max_original_width"`  // Reduce original on upload (0 = no limit)
	ThumbnailWidth    int   `toml:"thumbnail_width"`     // Thumbnail width (default 150)
	JPEGQuality       int   `toml:"jpeg_quality"`        // JPEG compression quality (default 85)
}

// DefaultConfig returns default media config.
func DefaultConfig() Config {
	return Config{
		Widths:           []int{320, 640, 1024},
		MaxOriginalWidth: 0,
		ThumbnailWidth:   150,
		JPEGQuality:      85,
	}
}

// MediaInfo describes a processed media file.
type MediaInfo struct {
	Name      string            `json:"name"`
	Path      string            `json:"path"`      // Relative path from project root
	URL       string            `json:"url"`        // URL path
	Width     int               `json:"width"`
	Height    int               `json:"height"`
	Variants  map[string]string `json:"variants"`   // width → URL
	Thumbnail string            `json:"thumbnail"`  // Thumbnail URL
}

// MediaDir returns the path to the medias/ directory.
func MediaDir(root string) string {
	return filepath.Join(root, "medias")
}

// ProcessedDir returns the path to the processed medias output directory.
func ProcessedDir(root string) string {
	return filepath.Join(root, "public", "medias")
}

// SaveUpload saves an uploaded file and processes variants.
func SaveUpload(root string, filename string, reader io.Reader, config Config) (*MediaInfo, error) {
	mediaDir := MediaDir(root)
	if err := os.MkdirAll(mediaDir, 0755); err != nil {
		return nil, fmt.Errorf("création medias/ : %w", err)
	}

	// Sanitize filename
	filename = sanitizeFilename(filename)
	destPath := filepath.Join(mediaDir, filename)

	// Save original file
	out, err := os.Create(destPath)
	if err != nil {
		return nil, fmt.Errorf("création fichier : %w", err)
	}
	defer out.Close()

	if _, err := io.Copy(out, reader); err != nil {
		return nil, fmt.Errorf("écriture fichier : %w", err)
	}
	out.Close()

	// Reduce original if needed
	if config.MaxOriginalWidth > 0 {
		if err := reduceOriginal(destPath, config.MaxOriginalWidth, config.JPEGQuality); err != nil {
			return nil, fmt.Errorf("réduction original : %w", err)
		}
	}

	// Process variants
	info, err := ProcessImage(root, filename, config)
	if err != nil {
		return nil, fmt.Errorf("traitement image : %w", err)
	}

	return info, nil
}

// ProcessImage generates variants and thumbnail for a media file.
func ProcessImage(root string, filename string, config Config) (*MediaInfo, error) {
	srcPath := filepath.Join(MediaDir(root), filename)
	outDir := ProcessedDir(root)
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return nil, fmt.Errorf("création medias output : %w", err)
	}

	// Open and decode image
	img, err := imaging.Open(srcPath)
	if err != nil {
		// Not an image — just copy as-is
		return &MediaInfo{
			Name: filename,
			Path: filepath.Join("medias", filename),
			URL:  "/medias/" + filename,
		}, nil
	}

	bounds := img.Bounds()
	origW := bounds.Dx()
	origH := bounds.Dy()

	// Copy original to output
	if err := copyOriginal(srcPath, filepath.Join(outDir, filename)); err != nil {
		return nil, err
	}

	info := &MediaInfo{
		Name:     filename,
		Path:     filepath.Join("medias", filename),
		URL:      "/medias/" + filename,
		Width:    origW,
		Height:   origH,
		Variants: make(map[string]string),
	}

	ext := strings.ToLower(filepath.Ext(filename))
	baseName := strings.TrimSuffix(filename, filepath.Ext(filename))
	quality := config.JPEGQuality
	if quality <= 0 {
		quality = 85
	}

	// Generate variants
	for _, w := range config.Widths {
		if w >= origW {
			continue // Don't upscale
		}
		variantName := fmt.Sprintf("%s-%dw%s", baseName, w, ext)
		variantPath := filepath.Join(outDir, variantName)

		resized := imaging.Resize(img, w, 0, imaging.Lanczos)
		if err := saveImage(resized, variantPath, ext, quality); err != nil {
			return nil, fmt.Errorf("sauvegarde variante %dw : %w", w, err)
		}
		info.Variants[fmt.Sprintf("%d", w)] = "/medias/" + variantName
	}

	// Generate thumbnail
	thumbW := config.ThumbnailWidth
	if thumbW <= 0 {
		thumbW = 150
	}
	thumbName := fmt.Sprintf("%s-thumb%s", baseName, ext)
	thumbPath := filepath.Join(outDir, thumbName)
	thumb := imaging.Thumbnail(img, thumbW, thumbW, imaging.Lanczos)
	if err := saveImage(thumb, thumbPath, ext, quality); err != nil {
		return nil, fmt.Errorf("sauvegarde thumbnail : %w", err)
	}
	info.Thumbnail = "/medias/" + thumbName

	return info, nil
}

// ProcessAll processes all images in medias/ that haven't been processed yet.
func ProcessAll(root string, config Config) ([]MediaInfo, error) {
	mediaDir := MediaDir(root)
	if _, err := os.Stat(mediaDir); os.IsNotExist(err) {
		return nil, nil
	}

	entries, err := os.ReadDir(mediaDir)
	if err != nil {
		return nil, fmt.Errorf("lecture medias/ : %w", err)
	}

	outDir := ProcessedDir(root)

	var results []MediaInfo
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		filename := e.Name()

		// Check if already processed (compare modification times)
		srcPath := filepath.Join(mediaDir, filename)
		dstPath := filepath.Join(outDir, filename)
		if isUpToDate(srcPath, dstPath) {
			continue
		}

		info, err := ProcessImage(root, filename, config)
		if err != nil {
			return nil, fmt.Errorf("traitement %s : %w", filename, err)
		}
		results = append(results, *info)
	}

	return results, nil
}

// ListMedias returns all media files in medias/.
func ListMedias(root string) ([]MediaInfo, error) {
	mediaDir := MediaDir(root)
	if _, err := os.Stat(mediaDir); os.IsNotExist(err) {
		return []MediaInfo{}, nil
	}

	entries, err := os.ReadDir(mediaDir)
	if err != nil {
		return nil, fmt.Errorf("lecture medias/ : %w", err)
	}

	result := []MediaInfo{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		info := MediaInfo{
			Name: name,
			Path: filepath.Join("medias", name),
			URL:  "/medias/" + name,
		}
		// Read dimensions for image files
		imgPath := filepath.Join(mediaDir, name)
		if img, err := imaging.Open(imgPath); err == nil {
			bounds := img.Bounds()
			info.Width = bounds.Dx()
			info.Height = bounds.Dy()
		}
		result = append(result, info)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})

	return result, nil
}

// EditRequest describes image editing operations to apply.
type EditRequest struct {
	Crop       *CropRect `json:"crop,omitempty"`
	Resize     *ResizeDims `json:"resize,omitempty"`
	Rotate     int         `json:"rotate,omitempty"`
	FlipH      bool        `json:"flip_h,omitempty"`
	FlipV      bool        `json:"flip_v,omitempty"`
	Brightness float64     `json:"brightness,omitempty"`
	Contrast   float64     `json:"contrast,omitempty"`
	Saturation float64     `json:"saturation,omitempty"`
	SaveAs     string      `json:"save_as,omitempty"`
}

// CropRect defines a crop rectangle.
type CropRect struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// ResizeDims defines resize dimensions.
type ResizeDims struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// EditImage applies editing operations to an image and saves the result.
func EditImage(root, filename string, req EditRequest, config Config) (*MediaInfo, error) {
	srcPath := filepath.Join(MediaDir(root), filename)
	img, err := imaging.Open(srcPath)
	if err != nil {
		return nil, fmt.Errorf("ouverture image : %w", err)
	}

	// Apply operations in order: crop → resize → rotate → flip → adjustments
	if req.Crop != nil {
		r := image.Rect(req.Crop.X, req.Crop.Y, req.Crop.X+req.Crop.Width, req.Crop.Y+req.Crop.Height)
		img = imaging.Crop(img, r)
	}

	if req.Resize != nil {
		img = imaging.Resize(img, req.Resize.Width, req.Resize.Height, imaging.Lanczos)
	}

	switch req.Rotate {
	case 90:
		img = imaging.Rotate90(img)
	case 180:
		img = imaging.Rotate180(img)
	case 270:
		img = imaging.Rotate270(img)
	}

	if req.FlipH {
		img = imaging.FlipH(img)
	}
	if req.FlipV {
		img = imaging.FlipV(img)
	}

	if req.Brightness != 0 {
		img = imaging.AdjustBrightness(img, req.Brightness)
	}
	if req.Contrast != 0 {
		img = imaging.AdjustContrast(img, req.Contrast)
	}
	if req.Saturation != 0 {
		img = imaging.AdjustSaturation(img, req.Saturation)
	}

	// Determine output filename
	outFilename := filename
	if req.SaveAs != "" {
		outFilename = sanitizeFilename(req.SaveAs)
	}
	outPath := filepath.Join(MediaDir(root), outFilename)

	ext := strings.ToLower(filepath.Ext(outFilename))
	quality := config.JPEGQuality
	if quality <= 0 {
		quality = 85
	}
	if err := saveImage(img, outPath, ext, quality); err != nil {
		return nil, fmt.Errorf("sauvegarde image éditée : %w", err)
	}

	// Regenerate variants + thumbnail
	info, err := ProcessImage(root, outFilename, config)
	if err != nil {
		return nil, fmt.Errorf("traitement image éditée : %w", err)
	}

	return info, nil
}

// --- Helpers ---

func sanitizeFilename(name string) string {
	// Remove path separators
	name = filepath.Base(name)
	// Replace spaces with dashes
	name = strings.ReplaceAll(name, " ", "-")
	return name
}

func reduceOriginal(path string, maxWidth int, quality int) error {
	img, err := imaging.Open(path)
	if err != nil {
		return nil // Not an image, skip
	}
	if img.Bounds().Dx() <= maxWidth {
		return nil // Already small enough
	}
	resized := imaging.Resize(img, maxWidth, 0, imaging.Lanczos)
	ext := strings.ToLower(filepath.Ext(path))
	return saveImage(resized, path, ext, quality)
}

func saveImage(img image.Image, path string, ext string, quality int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	switch ext {
	case ".jpg", ".jpeg":
		return jpeg.Encode(f, img, &jpeg.Options{Quality: quality})
	case ".png":
		return png.Encode(f, img)
	default:
		return jpeg.Encode(f, img, &jpeg.Options{Quality: quality})
	}
}

func copyOriginal(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

func isUpToDate(src, dst string) bool {
	srcInfo, err := os.Stat(src)
	if err != nil {
		return false
	}
	dstInfo, err := os.Stat(dst)
	if err != nil {
		return false
	}
	return dstInfo.ModTime().After(srcInfo.ModTime())
}
