package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestComputeState_NoRepo(t *testing.T) {
	dir := t.TempDir()
	g := &GitOps{root: dir}

	st := g.ComputeState()
	if st.Enabled {
		t.Fatalf("Enabled should be false on non-git dir")
	}
}

func TestComputeState_NoRemote(t *testing.T) {
	dir := setupGitRepo(t)
	g := NewGitOps(dir)

	st := g.ComputeState()
	if !st.Enabled {
		t.Fatalf("Enabled should be true")
	}
	if st.HasRemote {
		t.Fatalf("HasRemote should be false (fresh repo has no remote)")
	}
	if st.HasUpstream {
		t.Fatalf("HasUpstream should be false")
	}
	if st.LastCommitAt.IsZero() {
		t.Fatalf("LastCommitAt should be set (initial commit was made)")
	}
	if st.Ahead != 0 {
		t.Fatalf("Ahead should be 0 without upstream, got %d", st.Ahead)
	}
}

// setupRepoWithRemote creates a repo with a local bare remote and pushes the initial commit.
// Returns the working-tree dir.
func setupRepoWithRemote(t *testing.T) string {
	t.Helper()
	dir := setupGitRepo(t)

	bareDir := t.TempDir()
	if out, err := exec.Command("git", "init", "--bare", bareDir).CombinedOutput(); err != nil {
		t.Fatalf("init bare: %s", out)
	}
	if out, err := exec.Command("git", "-C", dir, "remote", "add", "origin", bareDir).CombinedOutput(); err != nil {
		t.Fatalf("remote add: %s", out)
	}
	// Determine the default branch name (could be main, master, depending on git config).
	branchOut, _ := exec.Command("git", "-C", dir, "rev-parse", "--abbrev-ref", "HEAD").Output()
	branch := string(branchOut)
	if branch == "" {
		branch = "main"
	}
	// Trim newline.
	for len(branch) > 0 && (branch[len(branch)-1] == '\n' || branch[len(branch)-1] == '\r') {
		branch = branch[:len(branch)-1]
	}
	if out, err := exec.Command("git", "-C", dir, "push", "-u", "origin", branch).CombinedOutput(); err != nil {
		t.Fatalf("push -u origin %s: %s", branch, out)
	}
	return dir
}

func TestComputeState_Ahead(t *testing.T) {
	dir := setupRepoWithRemote(t)
	g := NewGitOps(dir)

	// After initial push: ahead=0, HasUpstream=true.
	st := g.ComputeState()
	if !st.HasRemote || !st.HasUpstream {
		t.Fatalf("HasRemote/Upstream should be true, got %+v", st)
	}
	if st.Ahead != 0 {
		t.Fatalf("post-push: ahead=%d, want 0", st.Ahead)
	}
	if st.LastPushAt.IsZero() {
		t.Fatalf("LastPushAt should be set after push")
	}

	// Create 2 local commits without pushing.
	for i := 0; i < 2; i++ {
		fp := filepath.Join(dir, "content", "test.md")
		os.WriteFile(fp, []byte("change "+string(rune('a'+i))), 0644)
		exec.Command("git", "-C", dir, "add", ".").Run()
		exec.Command("git", "-C", dir, "commit", "-m", "local "+string(rune('a'+i))).Run()
	}

	st = g.ComputeState()
	if st.Ahead != 2 {
		t.Fatalf("Ahead: want 2, got %d", st.Ahead)
	}
}

func TestComputeState_PushErrorSurfaces(t *testing.T) {
	dir := setupGitRepo(t)
	g := NewGitOps(dir)

	g.setLastPushError("Erreur réseau — remote injoignable")

	st := g.ComputeState()
	if st.LastPushError != "Erreur réseau — remote injoignable" {
		t.Fatalf("LastPushError: got %q", st.LastPushError)
	}
	if st.LastPushErrorAt.IsZero() {
		t.Fatalf("LastPushErrorAt should be set")
	}
	// Should be recent (within 5s).
	if time.Since(st.LastPushErrorAt) > 5*time.Second {
		t.Fatalf("LastPushErrorAt too old")
	}

	g.clearLastPushError()
	st = g.ComputeState()
	if st.LastPushError != "" {
		t.Fatalf("LastPushError after clear: got %q", st.LastPushError)
	}
	if !st.LastPushErrorAt.IsZero() {
		t.Fatalf("LastPushErrorAt after clear: should be zero")
	}
}

func TestComputeState_FetchErrorSurfaces(t *testing.T) {
	dir := setupGitRepo(t)
	g := NewGitOps(dir)

	g.setLastFetchError("Erreur réseau — remote injoignable")

	st := g.ComputeState()
	if st.LastFetchError == "" {
		t.Fatalf("LastFetchError should be surfaced")
	}
}
