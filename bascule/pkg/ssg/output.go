package ssg

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// buildMu serializes builds: two builds of the same site share their
// temporary directory.
var buildMu sync.Mutex

// sourceDirs are the site directories a build must never write over.
var sourceDirs = []string{"content", "templates", "css", "static", "medias", "racine", ".bascule", ".git"}

// stagedOutput is a build output prepared next to its final location, so that
// a failed build leaves the published site untouched.
type stagedOutput struct {
	final string // published directory
	tmp   string // directory being built
	old   string // previous output, kept only during publish
}

func newStagedOutput(root, name string) (*stagedOutput, error) {
	final, err := filepath.Abs(filepath.Join(root, name))
	if err != nil {
		return nil, err
	}
	// The published directory can be a link to another one, which is replaced.
	if target, err := filepath.EvalSymlinks(final); err == nil && target != final {
		if info, err := os.Lstat(final); err == nil && info.Mode()&fs.ModeSymlink != 0 {
			if root, err = filepath.EvalSymlinks(root); err != nil {
				return nil, err
			}
			final = target
		}
	}
	if err := checkOutputDir(root, final); err != nil {
		return nil, err
	}

	parent := filepath.Dir(final)
	hidden := "." + strings.TrimLeft(filepath.Base(final), ".")
	o := &stagedOutput{
		final: final,
		tmp:   filepath.Join(parent, hidden+".tmp"),
		old:   filepath.Join(parent, hidden+".old"),
	}

	// A crash in the middle of publish leaves the site under its old name.
	if _, err := os.Lstat(o.final); errors.Is(err, fs.ErrNotExist) {
		if err := os.Rename(o.old, o.final); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}

	if err := os.RemoveAll(o.tmp); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(o.tmp, 0755); err != nil {
		return nil, err
	}
	return o, nil
}

// publish puts the built directory in place of the previous output.
func (o *stagedOutput) publish() error {
	if err := os.RemoveAll(o.old); err != nil {
		return err
	}
	if err := os.Rename(o.final, o.old); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.Rename(o.tmp, o.final); err != nil {
		if restoreErr := os.Rename(o.old, o.final); restoreErr != nil && !errors.Is(restoreErr, fs.ErrNotExist) {
			return errors.Join(err, restoreErr)
		}
		return err
	}
	// The new site is live: a leftover is removed by the next build.
	os.RemoveAll(o.old)
	return nil
}

// cleanup removes the temporary directory of a failed build.
func (o *stagedOutput) cleanup() {
	os.RemoveAll(o.tmp)
}

// checkOutputDir refuses an output_dir whose replacement would delete the
// site sources.
func checkOutputDir(root, final string) error {
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	if isWithin(rootAbs, final) {
		return fmt.Errorf("output_dir invalide : %s contient les sources du site", final)
	}
	for _, dir := range sourceDirs {
		if isWithin(final, filepath.Join(rootAbs, dir)) {
			return fmt.Errorf("output_dir invalide : %s/ est réservé aux sources du site", dir)
		}
	}
	return nil
}

// isWithin reports whether path is dir or one of its descendants.
func isWithin(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
