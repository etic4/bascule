package media

import (
	"bytes"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// BuildVariants writes to outDir the variants and thumbnails of all images in
// medias/. Those already in publishedDir are reused when their original has not
// changed and they are more recent than configTime (last change of the media
// settings), since resizing every image at each build would be slow.
func BuildVariants(root, outDir, publishedDir string, configTime time.Time, config Config) error {
	entries, err := os.ReadDir(MediaDir(root))
	if err != nil {
		return fmt.Errorf("lecture medias/ : %w", err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() {
			continue
		}
		reused, err := reuseVariants(filepath.Join(MediaDir(root), name), outDir, publishedDir, configTime, config)
		if err != nil {
			return fmt.Errorf("reprise de %s : %w", name, err)
		}
		if reused {
			continue
		}
		if _, err := processImageTo(outDir, root, name, config); err != nil {
			return fmt.Errorf("traitement de %s : %w", name, err)
		}
	}
	return nil
}

// reuseVariants copies the published variants of an image, or returns false if
// they must be generated.
func reuseVariants(srcPath, outDir, publishedDir string, configTime time.Time, config Config) (bool, error) {
	name := filepath.Base(srcPath)
	published, err := os.ReadFile(filepath.Join(publishedDir, name))
	if err != nil {
		return false, nil
	}
	source, err := os.ReadFile(srcPath)
	if err != nil {
		return false, err
	}
	if !bytes.Equal(source, published) {
		return false, nil
	}
	dims, _, err := image.DecodeConfig(bytes.NewReader(source))
	if err != nil {
		return false, nil // Not an image
	}

	names := variantNames(name, dims.Width, config)
	for _, variant := range names {
		info, err := os.Stat(filepath.Join(publishedDir, variant))
		if err != nil || !info.ModTime().After(configTime) {
			return false, nil
		}
	}
	for _, variant := range names {
		if err := copyOriginal(filepath.Join(publishedDir, variant), filepath.Join(outDir, variant)); err != nil {
			return false, err
		}
	}
	return true, nil
}

// variantNames lists the files processImageTo generates for an image.
func variantNames(filename string, width int, config Config) []string {
	ext := filepath.Ext(filename)
	base := strings.TrimSuffix(filename, ext)
	ext = strings.ToLower(ext)
	names := []string{base + "-thumb" + ext}
	for _, w := range config.Widths {
		if w < width {
			names = append(names, fmt.Sprintf("%s-%dw%s", base, w, ext))
		}
	}
	return names
}

// variantMu prevents generating the same variants twice at the same time.
var variantMu sync.Mutex

// Variant returns the path of a variant or thumbnail in publishedDir, for the
// pages displayed before their images are published. It is generated if it is
// missing, or older than its original or than configTime. The path is empty if
// no image of medias/ has a variant with this name.
func Variant(root, publishedDir, name string, configTime time.Time, config Config) (string, error) {
	entries, err := os.ReadDir(MediaDir(root))
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		original := entry.Name()
		if entry.IsDir() || !strings.HasPrefix(name, strings.TrimSuffix(original, filepath.Ext(original))+"-") {
			continue
		}
		width, _ := imageSize(filepath.Join(MediaDir(root), original))
		if width == 0 || !slices.Contains(variantNames(original, width, config), name) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return "", err
		}

		variantMu.Lock()
		defer variantMu.Unlock()
		path := filepath.Join(publishedDir, name)
		if variant, err := os.Stat(path); err == nil && !variant.ModTime().Before(info.ModTime()) && !variant.ModTime().Before(configTime) {
			return path, nil
		}
		_, err = processImageTo(publishedDir, root, original, config)
		return path, err
	}
	return "", nil
}
