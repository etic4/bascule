package editor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHiddenContentIsNotListed(t *testing.T) {
	root := setupTestContent(t)
	before, _ := ListContent(root)
	os.MkdirAll(filepath.Join(root, "content", ".obsidian"), 0755)
	os.MkdirAll(filepath.Join(root, "content", "blog", ".cache"), 0755)
	os.WriteFile(filepath.Join(root, "content", "blog", "._a.md"), nil, 0644)
	after, err := ListContent(root)
	if err != nil || len(after) != len(before) {
		t.Fatalf("%d entrées, %d attendues, %v", len(after), len(before), err)
	}
	for i := range after {
		if len(after[i].Children) != len(before[i].Children) {
			t.Errorf("%s a %d enfants", after[i].Name, len(after[i].Children))
		}
	}
}
