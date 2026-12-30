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
	Version   int64             `json:"-"`          // Changes with the file; set by ListMedias
}

// MediaDir returns the path to the medias/ directory.
func MediaDir(root string) string {
	return filepath.Join(root, "medias")
}

// ProcessedDir returns the path to the processed medias output directory.
func ProcessedDir(root string) string {
	return filepath.Join(root, "public", "medias")
}

// SaveUpload saves an uploaded file, under a name that is still free, and
// processes variants.
func SaveUpload(root string, filename string, reader io.Reader, config Config) (*MediaInfo, error) {
	mediaDir := MediaDir(root)
	if err := os.MkdirAll(mediaDir, 0755); err != nil {
		return nil, fmt.Errorf("création medias/ : %w", err)
	}

	// Sanitize filename
	filename = freeName(mediaDir, SanitizeFilename(filename))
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
	return processImageTo(ProcessedDir(root), root, filename, config)
}

func processImageTo(outDir, root, filename string, config Config) (info *MediaInfo, err error) {
	err = inTurn(func() error {
		info, err = writeVariants(outDir, root, filename, config)
		return err
	})
	return info, err
}

func writeVariants(outDir, root, filename string, config Config) (*MediaInfo, error) {
	srcPath := filepath.Join(MediaDir(root), filename)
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
		info.Width, info.Height = imageSize(filepath.Join(mediaDir, name))
		if stat, err := e.Info(); err == nil {
			info.Version = stat.ModTime().UnixNano()
		}
		result = append(result, info)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})

	return result, nil
}

// imageSize reads only the header of the file, zero if it is not an image.
func imageSize(path string) (width, height int) {
	file, err := os.Open(path)
	if err != nil {
		return 0, 0
	}
	defer file.Close()
	config, _, err := image.DecodeConfig(file)
	if err != nil {
		return 0, 0
	}
	return config.Width, config.Height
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

// EditImage applies editing operations to an image and saves the result: in place
// of the image, or in another file whose name is still free.
func EditImage(root, filename string, req EditRequest, config Config) (*MediaInfo, error) {
	outFilename := filename
	if req.SaveAs != "" {
		outFilename = freeName(MediaDir(root), SanitizeFilename(req.SaveAs))
	}
	if err := inTurn(func() error { return writeEdited(root, filename, outFilename, req, config) }); err != nil {
		return nil, err
	}

	// Regenerate variants + thumbnail
	info, err := ProcessImage(root, outFilename, config)
	if err != nil {
		return nil, fmt.Errorf("traitement image éditée : %w", err)
	}
	return info, nil
}

func writeEdited(root, filename, outFilename string, req EditRequest, config Config) error {
	img, err := imaging.Open(filepath.Join(MediaDir(root), filename))
	if err != nil {
		return fmt.Errorf("ouverture image : %w", err)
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

	outPath := filepath.Join(MediaDir(root), outFilename)

	ext := strings.ToLower(filepath.Ext(outFilename))
	quality := config.JPEGQuality
	if quality <= 0 {
		quality = 85
	}
	if err := saveImage(img, outPath, ext, quality); err != nil {
		return fmt.Errorf("sauvegarde image éditée : %w", err)
	}
	return nil
}

// --- Helpers ---

// SanitizeFilename returns the name under which a media is saved.
func SanitizeFilename(name string) string {
	// Remove path separators
	name = filepath.Base(name)
	// Replace spaces with dashes
	name = strings.ReplaceAll(name, " ", "-")
	return name
}

// freeName adds a number to the name if it is taken: "photo-2.png". The pages
// refer to the medias by their name, so a new file must not replace another one.
func freeName(dir, name string) string {
	ext := filepath.Ext(name)
	free := name
	for n := 2; ; n++ {
		if _, err := os.Lstat(filepath.Join(dir, free)); err != nil {
			return free
		}
		free = fmt.Sprintf("%s-%d%s", strings.TrimSuffix(name, ext), n, ext)
	}
}

func reduceOriginal(path string, maxWidth int, quality int) error {
	return inTurn(func() error { return shrink(path, maxWidth, quality) })
}

func shrink(path string, maxWidth int, quality int) error {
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
