// Package media handles image upload, resize, compression, and thumbnail generation.
package media

import (
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/disintegration/imaging"

	"bascule/pkg/atomicfile"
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

// SaveUpload saves an uploaded file, under a name that is still free, and writes
// its variants in outDir.
func SaveUpload(root, outDir, filename string, reader io.Reader, config Config) (*MediaInfo, error) {
	mediaDir := MediaDir(root)
	if err := os.MkdirAll(mediaDir, 0755); err != nil {
		return nil, fmt.Errorf("création medias/ : %w", err)
	}

	filename = freeName(mediaDir, SanitizeFilename(filename))
	destPath := filepath.Join(mediaDir, filename)
	if err := atomicfile.Write(destPath, 0644, func(w io.Writer) error { _, err := io.Copy(w, reader); return err }); err != nil {
		return nil, fmt.Errorf("écriture fichier : %w", err)
	}

	// Reduce original if needed
	if config.MaxOriginalWidth > 0 {
		if err := reduceOriginal(destPath, config.MaxOriginalWidth, config.JPEGQuality); err != nil {
			return nil, fmt.Errorf("réduction original : %w", err)
		}
	}

	info, err := ProcessImage(root, outDir, filename, config)
	if err != nil {
		return nil, fmt.Errorf("traitement image : %w", err)
	}
	return info, nil
}

// ProcessImage writes the variants and the thumbnail of a media file in outDir.
func ProcessImage(root, outDir, filename string, config Config) (*MediaInfo, error) {
	return processImageTo(outDir, root, filename, config)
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
	img, err := openImage(srcPath)
	if err != nil {
		// Not an image: it has no variants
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
		if strings.HasPrefix(name, ".") {
			continue // .DS_Store, or an upload in progress
		}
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

// ErrImpossibleEdit is returned for an edit that would not leave an image.
var ErrImpossibleEdit = errors.New("retouche impossible")

// maxEditedSide bounds the memory an enlarged image takes.
const maxEditedSide = 20000

// check refuses what would produce an empty or a huge image.
func (r EditRequest) check(bounds image.Rectangle) error {
	size := bounds.Size()
	if r.Crop != nil {
		size = image.Rect(r.Crop.X, r.Crop.Y, r.Crop.X+r.Crop.Width, r.Crop.Y+r.Crop.Height).Intersect(bounds).Size()
		if r.Crop.Width <= 0 || r.Crop.Height <= 0 || size.X <= 0 || size.Y <= 0 {
			return fmt.Errorf("%w : le cadre ne contient rien", ErrImpossibleEdit)
		}
	}
	if r.Resize != nil {
		w, h := r.Resize.Width, r.Resize.Height
		// A missing side follows the other one.
		if w == 0 {
			w = h * size.X / size.Y
		} else if h == 0 {
			h = w * size.Y / size.X
		}
		if r.Resize.Width < 0 || r.Resize.Height < 0 || r.Resize.Width+r.Resize.Height == 0 || w > maxEditedSide || h > maxEditedSide {
			return fmt.Errorf("%w : taille %d×%d", ErrImpossibleEdit, r.Resize.Width, r.Resize.Height)
		}
	}
	if !slices.Contains([]int{0, 90, 180, 270}, r.Rotate) {
		return fmt.Errorf("%w : rotation de %d°", ErrImpossibleEdit, r.Rotate)
	}
	return nil
}

// EditImage applies editing operations to an image and saves the result: in place
// of the image, or in another file whose name is still free.
func EditImage(root, outDir, filename string, req EditRequest, config Config) (*MediaInfo, error) {
	outFilename := filename
	if req.SaveAs != "" {
		name := SanitizeFilename(req.SaveAs)
		if _, err := imaging.FormatFromFilename(name); err != nil {
			name += filepath.Ext(filename)
		}
		outFilename = freeName(MediaDir(root), name)
	}
	if err := inTurn(func() error { return writeEdited(root, filename, outFilename, req, config) }); err != nil {
		return nil, err
	}

	// Regenerate variants + thumbnail
	info, err := ProcessImage(root, outDir, outFilename, config)
	if err != nil {
		return nil, fmt.Errorf("traitement image éditée : %w", err)
	}
	return info, nil
}

func writeEdited(root, filename, outFilename string, req EditRequest, config Config) error {
	img, err := openImage(filepath.Join(MediaDir(root), filename))
	if err != nil {
		if errors.Is(err, image.ErrFormat) {
			return fmt.Errorf("%w : ce format ne peut pas être modifié", ErrImpossibleEdit)
		}
		return fmt.Errorf("ouverture image : %w", err)
	}

	if err := req.check(img.Bounds()); err != nil {
		return err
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

// unsafeInNames matches what would break the address of a media, or a Markdown
// link to it.
var unsafeInNames = regexp.MustCompile(`[\s\x00-\x1f/?#%"<>|*:]+`)

// SanitizeFilename returns the name under which a media is saved. It is never
// empty, nor hidden.
func SanitizeFilename(name string) string {
	name = path.Base(strings.ReplaceAll(name, `\`, "/")) // Windows sends whole paths
	name = strings.TrimLeft(unsafeInNames.ReplaceAllString(name, "-"), ".-")
	if name == "" {
		return "fichier"
	}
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
	img, err := openImage(path)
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

// saveImage writes an image in the format of its extension, JPEG if it has none.
func saveImage(img image.Image, path string, ext string, quality int) error {
	format, err := imaging.FormatFromExtension(ext)
	if err != nil {
		format = imaging.JPEG
	}
	return atomicfile.Write(path, 0644, func(w io.Writer) error {
		return imaging.Encode(w, img, format, imaging.JPEGQuality(quality))
	})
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

	_, err = io.Copy(out, in)
	return errors.Join(err, out.Close())
}
