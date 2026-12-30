package server

import (
	"errors"
	"fmt"
	"io/fs"
	"mime/multipart"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"bascule/pkg/media"
	"bascule/pkg/ssg"
)

// mediaItem is a file of the media library.
type mediaItem struct{ media.MediaInfo }

func (m mediaItem) IsImage() bool {
	return slices.Contains([]string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".svg", ".avif"}, strings.ToLower(path.Ext(m.Name)))
}

// Editable tells if the server can decode the image, so retouch it.
func (m mediaItem) Editable() bool { return m.IsImage() && m.Width > 0 }

func (s *Server) mediaItems() ([]mediaItem, error) {
	list, err := media.ListMedias(s.ProjectRoot)
	items := make([]mediaItem, len(list))
	for i, info := range list {
		items[i] = mediaItem{info}
	}
	return items, err
}

// pageMedias — GET /admin/medias
func (s *Server) pageMedias(c echo.Context) error {
	var data struct {
		Medias []mediaItem
		Error  error
	}
	data.Medias, data.Error = s.mediaItems()
	return s.renderPage(c, http.StatusOK, "medias", data)
}

// partMedias — GET /admin/medias/list, and the answer when the list changes.
func (s *Server) partMedias(c echo.Context) error {
	items, err := s.mediaItems()
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	return s.UI.RenderPart(c.Response(), c.Request(), http.StatusOK, "medias", "media-list", items)
}

// uploadMedias — POST /admin/medias
func (s *Server) uploadMedias(c echo.Context) error {
	form, err := c.MultipartForm()
	if err != nil || len(form.File["file"]) == 0 {
		return c.String(http.StatusBadRequest, "fichier requis")
	}
	username, _ := c.Get("username").(string)
	for _, file := range form.File["file"] {
		if _, err := s.saveMedia(username, file); err != nil {
			return c.String(http.StatusInternalServerError, err.Error())
		}
	}
	return s.partMedias(c)
}

func (s *Server) saveMedia(username string, file *multipart.FileHeader) (*media.MediaInfo, error) {
	src, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()
	config, err := s.loadMediaConfig()
	if err != nil {
		return nil, err
	}
	return s.writeMedia(username, "Upload média", func() (*media.MediaInfo, error) {
		return media.SaveUpload(s.ProjectRoot, file.Filename, src, config)
	})
}

// writeMedia is mutate for a media whose name is only known once it is written.
func (s *Server) writeMedia(username, action string, writeFn func() (*media.MediaInfo, error)) (info *media.MediaInfo, err error) {
	err = s.mutateNamed(username, func() (string, []string, error) {
		if info, err = writeFn(); err != nil {
			return "", nil, err
		}
		return action + " " + info.Name, []string{path.Join("medias", info.Name)}, nil
	})
	return info, err
}

// deleteMedia — POST /admin/medias/delete
func (s *Server) deleteMedia(c echo.Context) error {
	name := c.FormValue("name")
	if !validMediaName(name) {
		return c.String(http.StatusBadRequest, "nom de fichier invalide")
	}
	username, _ := c.Get("username").(string)
	err := s.mutate(username, func() error {
		return os.Remove(filepath.Join(media.MediaDir(s.ProjectRoot), name))
	}, fmt.Sprintf("Suppression média %s", name), []string{path.Join("medias", name)})
	if errors.Is(err, fs.ErrNotExist) {
		return c.String(http.StatusNotFound, "fichier introuvable")
	}
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	return s.partMedias(c)
}

// serveVariants answers for the variants and thumbnails, which are not in
// medias/: a preview asks for them as the published page does.
func (s *Server) serveVariants(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		name := strings.TrimPrefix(c.Request().URL.Path, "/medias/")
		if !validMediaName(name) {
			return next(c)
		}
		if _, err := os.Stat(filepath.Join(media.MediaDir(s.ProjectRoot), name)); err == nil {
			return next(c)
		}
		config, err := ssg.ReadSiteConfig(s.ProjectRoot)
		if err != nil {
			return err
		}
		var configTime time.Time
		if info, err := os.Stat(filepath.Join(s.ProjectRoot, "site.toml")); err == nil {
			configTime = info.ModTime()
		}
		published := filepath.Join(s.ProjectRoot, config.Build.OutputDir, "medias")
		file, err := media.Variant(s.ProjectRoot, published, name, configTime, config.MediaConfig())
		if err != nil {
			return err
		}
		if file == "" {
			return next(c)
		}
		return c.File(file)
	}
}

// validMediaName rejects the names that lead out of medias/.
func validMediaName(name string) bool {
	return name != "" && name != "." && name != ".." && name == filepath.Base(name)
}
