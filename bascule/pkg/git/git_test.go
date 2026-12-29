package git

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func setupGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	exec.Command("git", "-C", dir, "init").Run()
	exec.Command("git", "-C", dir, "config", "user.email", "test@test.com").Run()
	exec.Command("git", "-C", dir, "config", "user.name", "Test").Run()

	contentDir := filepath.Join(dir, "content")
	os.MkdirAll(contentDir, 0755)
	os.MkdirAll(filepath.Join(dir, "medias"), 0755)
	os.WriteFile(filepath.Join(contentDir, "test.md"), []byte("test"), 0644)

	exec.Command("git", "-C", dir, "add", ".").Run()
	exec.Command("git", "-C", dir, "commit", "-m", "initial").Run()

	return dir
}

func lastCommitMessage(dir string) string {
	cmd := exec.Command("git", "-C", dir, "log", "--oneline", "-1", "--format=%s")
	out, _ := cmd.CombinedOutput()
	return strings.TrimSpace(string(out))
}

func lastCommitFiles(dir string) []string {
	cmd := exec.Command("git", "-C", dir, "diff-tree", "--no-commit-id", "--name-only", "-r", "HEAD")
	out, _ := cmd.CombinedOutput()
	raw := strings.TrimSpace(string(out))
	if raw == "" {
		return nil
	}
	return strings.Split(raw, "\n")
}

func TestIsGitRepo(t *testing.T) {
	dir := setupGitRepo(t)
	if !IsGitRepo(dir) {
		t.Error("should detect git repo")
	}

	nonGit := t.TempDir()
	if IsGitRepo(nonGit) {
		t.Error("should not detect non-git dir")
	}
}

func TestStatus(t *testing.T) {
	dir := setupGitRepo(t)

	status, err := Status(dir)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if status != "" {
		t.Errorf("clean repo status = %q, want empty", status)
	}

	os.WriteFile(filepath.Join(dir, "content", "test.md"), []byte("modified"), 0644)
	status, err = Status(dir)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if status == "" {
		t.Error("modified repo should have non-empty status")
	}
}

func TestStatusNonGitRepo(t *testing.T) {
	dir := t.TempDir()
	status, err := Status(dir)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if status != "pas un dépôt git" {
		t.Errorf("status = %q", status)
	}
}

// --- GitOps tests ---

func TestGitOps_Do_Basic(t *testing.T) {
	dir := setupGitRepo(t)
	g := NewGitOps(dir)

	writeFn := func() error {
		return os.WriteFile(filepath.Join(dir, "content", "new.md"), []byte("new"), 0644)
	}
	err := g.Do(writeFn, "add new page", []string{"content/new.md"})
	if err != nil {
		t.Fatalf("Do: %v", err)
	}

	msg := lastCommitMessage(dir)
	if msg != "add new page" {
		t.Errorf("commit message = %q, want %q", msg, "add new page")
	}
}

func TestGitOps_Do_TargetedStaging(t *testing.T) {
	dir := setupGitRepo(t)
	g := NewGitOps(dir)

	// Create two files but only stage one
	os.WriteFile(filepath.Join(dir, "content", "staged.md"), []byte("staged"), 0644)
	os.WriteFile(filepath.Join(dir, "content", "unstaged.md"), []byte("unstaged"), 0644)

	writeFn := func() error { return nil } // files already written
	err := g.Do(writeFn, "only staged", []string{"content/staged.md"})
	if err != nil {
		t.Fatalf("Do: %v", err)
	}

	files := lastCommitFiles(dir)
	if len(files) != 1 || files[0] != "content/staged.md" {
		t.Errorf("committed files = %v, want [content/staged.md]", files)
	}

	// unstaged.md should still be untracked
	status, _ := Status(dir)
	if !strings.Contains(status, "unstaged.md") {
		t.Error("unstaged.md should still appear in status")
	}
}

func TestGitOps_Do_Concurrent(t *testing.T) {
	dir := setupGitRepo(t)
	g := NewGitOps(dir)

	var wg sync.WaitGroup
	errors := make([]error, 10)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			fname := filepath.Join("content", strings.Replace(
				strings.Replace(t.Name(), "/", "_", -1), " ", "_", -1,
			)+string(rune('a'+idx))+".md")
			writeFn := func() error {
				return os.WriteFile(filepath.Join(dir, fname), []byte("content"), 0644)
			}
			errors[idx] = g.Do(writeFn, "concurrent "+string(rune('a'+idx)), []string{fname})
		}(i)
	}
	wg.Wait()

	for i, err := range errors {
		if err != nil {
			t.Errorf("goroutine %d: %v", i, err)
		}
	}

	// Verify git log has commits (at least some)
	cmd := exec.Command("git", "-C", dir, "log", "--oneline")
	out, _ := cmd.CombinedOutput()
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	// At least initial + some concurrent commits
	if len(lines) < 2 {
		t.Errorf("expected multiple commits, got %d", len(lines))
	}
}

func TestGitOps_Do_WriteFnError(t *testing.T) {
	dir := setupGitRepo(t)
	g := NewGitOps(dir)

	writeFn := func() error {
		return os.ErrPermission
	}
	err := g.Do(writeFn, "should not commit", []string{"content/fail.md"})
	if err == nil {
		t.Fatal("expected error from writeFn")
	}

	// Verify no new commit was made
	msg := lastCommitMessage(dir)
	if msg != "initial" {
		t.Errorf("last commit = %q, should still be 'initial'", msg)
	}
}

func TestGitOps_Do_Delete(t *testing.T) {
	dir := setupGitRepo(t)
	g := NewGitOps(dir)

	// Delete the existing file
	writeFn := func() error {
		return os.Remove(filepath.Join(dir, "content", "test.md"))
	}
	err := g.Do(writeFn, "delete test", []string{"content/test.md"})
	if err != nil {
		t.Fatalf("Do: %v", err)
	}

	msg := lastCommitMessage(dir)
	if msg != "delete test" {
		t.Errorf("commit message = %q, want %q", msg, "delete test")
	}

	// File should not exist
	if _, err := os.Stat(filepath.Join(dir, "content", "test.md")); !os.IsNotExist(err) {
		t.Error("file should be deleted")
	}
}

func TestGitOps_Do_NothingToCommit(t *testing.T) {
	dir := setupGitRepo(t)
	g := NewGitOps(dir)

	writeFn := func() error { return nil }
	err := g.Do(writeFn, "no-op", []string{"content/test.md"})
	if err != nil {
		t.Fatalf("Do: %v", err)
	}

	msg := lastCommitMessage(dir)
	if msg != "initial" {
		t.Errorf("should not have created a new commit, got %q", msg)
	}
}

func TestGitOps_Do_PreservesUnrelatedStagedChanges(t *testing.T) {
	dir := setupGitRepo(t)
	g := NewGitOps(dir)

	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("public/\n"), 0644); err != nil {
		t.Fatalf("write .gitignore: %v", err)
	}
	if out, err := exec.Command("git", "-C", dir, "add", "--", ".gitignore").CombinedOutput(); err != nil {
		t.Fatalf("stage .gitignore: %s", out)
	}

	err := g.Do(func() error {
		return os.WriteFile(filepath.Join(dir, "content", "new.md"), []byte("new"), 0644)
	}, "content only", []string{"content/new.md"})
	if err != nil {
		t.Fatalf("Do: %v", err)
	}

	files := lastCommitFiles(dir)
	if len(files) != 1 || files[0] != "content/new.md" {
		t.Fatalf("committed files = %v, want [content/new.md]", files)
	}
	out, err := exec.Command("git", "-C", dir, "diff", "--cached", "--name-only").Output()
	if err != nil {
		t.Fatalf("read staged files: %v", err)
	}
	if strings.TrimSpace(string(out)) != ".gitignore" {
		t.Fatalf("staged files = %q, want only .gitignore", out)
	}
}

func TestGitOps_Do_NoContentChangeWithUnrelatedStagedChange(t *testing.T) {
	dir := setupGitRepo(t)
	g := NewGitOps(dir)

	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("public/\n"), 0644); err != nil {
		t.Fatalf("write .gitignore: %v", err)
	}
	if out, err := exec.Command("git", "-C", dir, "add", "--", ".gitignore").CombinedOutput(); err != nil {
		t.Fatalf("stage .gitignore: %s", out)
	}

	if err := g.Do(func() error { return nil }, "no-op", []string{"content/test.md"}); err != nil {
		t.Fatalf("Do: %v", err)
	}
	if msg := lastCommitMessage(dir); msg != "initial" {
		t.Fatalf("unexpected commit %q", msg)
	}
	out, err := exec.Command("git", "-C", dir, "diff", "--cached", "--name-only").Output()
	if err != nil {
		t.Fatalf("read staged files: %v", err)
	}
	if strings.TrimSpace(string(out)) != ".gitignore" {
		t.Fatalf(".gitignore should remain staged, got %q", out)
	}
}

func TestGitOps_Do_ConcurrentSameFile_HashProtection(t *testing.T) {
	dir := setupGitRepo(t)
	g := NewGitOps(dir)

	filePath := filepath.Join(dir, "content", "test.md")

	// Compute the initial hash (same for both "users")
	data, _ := os.ReadFile(filePath)
	initialHash := fmt.Sprintf("%x", sha256Sum(data))

	var wg sync.WaitGroup
	results := make([]error, 2)

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			writeFn := func() error {
				// Check hash (simulates WriteFileChecked under mutex)
				currentData, err := os.ReadFile(filePath)
				if err != nil {
					return err
				}
				currentHash := fmt.Sprintf("%x", sha256Sum(currentData))
				if currentHash != initialHash {
					return fmt.Errorf("conflict")
				}
				return os.WriteFile(filePath, []byte(fmt.Sprintf("content from user %d", idx)), 0644)
			}
			results[idx] = g.Do(writeFn, fmt.Sprintf("edit by user %d", idx), []string{"content/test.md"})
		}(i)
	}
	wg.Wait()

	// Exactly one should succeed, the other should get conflict
	successes := 0
	conflicts := 0
	for _, err := range results {
		if err == nil {
			successes++
		} else if strings.Contains(err.Error(), "conflict") {
			conflicts++
		} else {
			t.Errorf("unexpected error: %v", err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Errorf("expected 1 success + 1 conflict, got %d successes + %d conflicts", successes, conflicts)
	}
}

// sha256Sum is a test helper (crypto/sha256).
func sha256Sum(data []byte) [32]byte {
	return sha256.Sum256(data)
}

func TestGitOps_Pull_NoRemote(t *testing.T) {
	dir := setupGitRepo(t)
	g := NewGitOps(dir)

	// Pull on a repo with no remote must short-circuit to nil via the hasRemote guard.
	if err := g.Pull(); err != nil {
		t.Fatalf("Pull() on no-remote repo should return nil, got %v", err)
	}
}

func TestGitOps_PushErrorHelpers(t *testing.T) {
	dir := setupGitRepo(t)
	g := NewGitOps(dir)

	// No file yet.
	if rec := g.readLastPushError(); rec != nil {
		t.Fatalf("readLastPushError on fresh repo: want nil, got %+v", rec)
	}

	// Write → read round-trip.
	g.setLastPushError("Erreur réseau — remote injoignable")
	rec := g.readLastPushError()
	if rec == nil {
		t.Fatalf("readLastPushError after set: got nil")
	}
	if rec.Message != "Erreur réseau — remote injoignable" {
		t.Errorf("Message mismatch: %q", rec.Message)
	}
	if rec.At == "" {
		t.Errorf("At should be set")
	}

	// Clear removes the file.
	g.clearLastPushError()
	if rec := g.readLastPushError(); rec != nil {
		t.Fatalf("readLastPushError after clear: want nil, got %+v", rec)
	}

	// Clear again is a no-op (file already absent).
	g.clearLastPushError()

	// Invalid JSON on disk → read returns nil (no crash).
	os.MkdirAll(filepath.Join(dir, ".bascule"), 0700)
	os.WriteFile(g.pushErrorPath(), []byte("{not valid"), 0600)
	if rec := g.readLastPushError(); rec != nil {
		t.Fatalf("readLastPushError on corrupted JSON: want nil, got %+v", rec)
	}
}

func TestGitOps_PushErrorEndToEnd(t *testing.T) {
	dir := setupGitRepo(t)

	// Bogus remote: a local path that doesn't exist — push fails immediately.
	bogusRemote := filepath.Join(t.TempDir(), "does-not-exist-ever")
	if out, err := exec.Command("git", "-C", dir, "remote", "add", "origin", bogusRemote).CombinedOutput(); err != nil {
		t.Fatalf("remote add: %s", out)
	}

	g := NewGitOps(dir)
	if !g.hasRemote {
		t.Fatalf("hasRemote should be true after remote add")
	}

	// Create a change so Do commits and spawns a push goroutine.
	fp := filepath.Join(dir, "content", "test.md")
	writeFn := func() error {
		return os.WriteFile(fp, []byte("new content"), 0644)
	}
	if err := g.Do(writeFn, "edit", []string{"content/test.md"}); err != nil {
		t.Fatalf("Do: %v", err)
	}

	// Poll for the sidecar — push is async.
	found := false
	for i := 0; i < 50; i++ {
		if _, err := os.Stat(g.pushErrorPath()); err == nil {
			found = true
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !found {
		t.Fatalf("last-push-error.json should exist after failed push")
	}

	rec := g.readLastPushError()
	if rec == nil {
		t.Fatalf("readLastPushError: nil")
	}
	// The bogus remote path is classified as "does not appear to be a git repository"
	// or falls into the default bucket — both are safe, non-leaky messages.
	if rec.Message == "" {
		t.Fatalf("sanitized message should be non-empty")
	}
	// Crucial property: the bogus path must NOT leak into the sanitized message.
	if strings.Contains(rec.Message, "does-not-exist-ever") || strings.Contains(rec.Message, "/tmp/") {
		t.Fatalf("sanitized message leaks filesystem path: %q", rec.Message)
	}
}

func TestGitOps_Do_ClearsPreviousPushErrorWhenLaunching(t *testing.T) {
	dir := setupGitRepo(t)
	bogusRemote := filepath.Join(t.TempDir(), "unavailable")
	runGit(t, dir, "remote", "add", "origin", bogusRemote)
	g := NewGitOps(dir)

	// Keep the asynchronous goroutine from completing so the synchronous clear
	// performed by Do() can be observed deterministically.
	g.pushMu.Lock()
	g.setLastPushError("ancienne erreur")
	err := g.Do(func() error {
		return os.WriteFile(filepath.Join(dir, "content", "new.md"), []byte("new"), 0644)
	}, "new content", []string{"content/new.md"})
	if err != nil {
		g.pushMu.Unlock()
		t.Fatalf("Do: %v", err)
	}
	rec := g.readLastPushError()
	g.pushMu.Unlock()
	if rec != nil {
		t.Fatalf("old push error should be cleared before Do returns, got %+v", rec)
	}

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if g.readLastPushError() != nil {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("the new failed push should persist its own error")
}

func TestGitOps_FetchErrorHelpers(t *testing.T) {
	dir := setupGitRepo(t)
	g := NewGitOps(dir)

	if rec := g.readLastFetchError(); rec != nil {
		t.Fatalf("want nil on fresh repo")
	}
	g.setLastFetchError("Erreur réseau — remote injoignable")
	if rec := g.readLastFetchError(); rec == nil || rec.Message == "" {
		t.Fatalf("set then read: missing content")
	}
	g.clearLastFetchError()
	if rec := g.readLastFetchError(); rec != nil {
		t.Fatalf("want nil after clear")
	}
}

// setupGitRepoWithBareRemote crée un repo de travail (via setupGitRepo) et un
// bare repo servant d'origin, lie les deux via `git remote add` + `git push -u`.
// Retourne (workdir, bare).
func setupGitRepoWithBareRemote(t *testing.T) (workdir, bare string) {
	t.Helper()
	workdir = setupGitRepo(t)
	bare = filepath.Join(t.TempDir(), "origin.git")
	if out, err := exec.Command("git", "init", "--bare", bare).CombinedOutput(); err != nil {
		t.Fatalf("git init --bare: %s", out)
	}
	if out, err := exec.Command("git", "-C", workdir, "remote", "add", "origin", bare).CombinedOutput(); err != nil {
		t.Fatalf("git remote add: %s", out)
	}
	branchOut, err := exec.Command("git", "-C", workdir, "rev-parse", "--abbrev-ref", "HEAD").Output()
	if err != nil {
		t.Fatalf("get branch: %v", err)
	}
	branch := strings.TrimSpace(string(branchOut))
	if out, err := exec.Command("git", "-C", workdir, "push", "-u", "origin", branch).CombinedOutput(); err != nil {
		t.Fatalf("git push -u: %s", out)
	}
	return workdir, bare
}

// makeCommit crée un commit directement via exec (sans passer par Do()), utile
// pour des tests qui ont besoin d'un HEAD avancé sans déclencher le push async.
func makeCommit(t *testing.T, dir, filename, content, msg string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "content", filename), []byte(content), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if out, err := exec.Command("git", "-C", dir, "add", "-A").CombinedOutput(); err != nil {
		t.Fatalf("git add: %s", out)
	}
	if out, err := exec.Command("git", "-C", dir, "commit", "-m", msg).CombinedOutput(); err != nil {
		t.Fatalf("git commit: %s", out)
	}
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	fullArgs := append([]string{"-C", dir}, args...)
	out, err := exec.Command("git", fullArgs...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// pushRemoteChange advances a bare remote through an auxiliary clone.
func pushRemoteChange(t *testing.T, bare, filename, content, message string) {
	t.Helper()
	aux := filepath.Join(t.TempDir(), "aux")
	if out, err := exec.Command("git", "clone", bare, aux).CombinedOutput(); err != nil {
		t.Fatalf("clone bare: %s", out)
	}
	runGit(t, aux, "config", "user.email", "aux@test")
	runGit(t, aux, "config", "user.name", "aux")
	path := filepath.Join(aux, filename)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("mkdir aux: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write aux: %v", err)
	}
	runGit(t, aux, "add", "-A", "--", filename)
	runGit(t, aux, "commit", "-m", message)
	runGit(t, aux, "push")
}

// trackGitignore adds a tracked .gitignore to both the workdir and its remote.
func trackGitignore(t *testing.T, workdir string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(workdir, ".gitignore"), []byte("public/\n"), 0644); err != nil {
		t.Fatalf("write .gitignore: %v", err)
	}
	runGit(t, workdir, "add", "--", ".gitignore")
	runGit(t, workdir, "commit", "-m", "track gitignore")
	runGit(t, workdir, "push")
}

func assertMutationBlockedByConflict(t *testing.T, g *GitOps, dir string) {
	t.Helper()
	if err := CheckNoConflict(dir); err == nil || !strings.Contains(err.Error(), gitConflictMessage) {
		t.Fatalf("CheckNoConflict() = %v, want conflict error", err)
	}
	headBefore := gitHEAD(t, dir)
	writeCalled := false
	err := g.Do(func() error {
		writeCalled = true
		return os.WriteFile(filepath.Join(dir, "content", "blocked.md"), []byte("must not be written"), 0644)
	}, "must not commit", []string{"content/blocked.md"})
	if err == nil || !strings.Contains(err.Error(), gitConflictMessage) {
		t.Fatalf("Do() during conflict = %v, want conflict error", err)
	}
	if writeCalled {
		t.Fatal("writeFn must not run during a Git conflict")
	}
	if _, err := os.Stat(filepath.Join(dir, "content", "blocked.md")); !os.IsNotExist(err) {
		t.Fatalf("blocked mutation created content/blocked.md: %v", err)
	}
	if gitHEAD(t, dir) != headBefore {
		t.Fatal("blocked mutation must not create a commit")
	}
}

func gitHEAD(t *testing.T, dir string) string {
	t.Helper()
	out, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatalf("rev-parse HEAD in %s: %v", dir, err)
	}
	return strings.TrimSpace(string(out))
}

func TestPull_HealsAheadOnSuccess(t *testing.T) {
	workdir, bare := setupGitRepoWithBareRemote(t)
	g := NewGitOps(workdir)

	// Créer un commit local sans passer par Do() : on simule un push
	// précédemment échoué pendant une panne réseau — le commit est local,
	// le bare est en retard.
	makeCommit(t, workdir, "heal.md", "content", "ahead commit")
	if n, _ := g.ahead(); n != 1 {
		t.Fatalf("ahead = %d, want 1", n)
	}

	// Pull réussit (rien à rebase) puis spawn un push pour rattraper.
	if err := g.Pull(); err != nil {
		t.Fatalf("Pull() failed: %v", err)
	}

	// Polling : le heal est async.
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if n, _ := g.ahead(); n == 0 && gitHEAD(t, bare) == gitHEAD(t, workdir) {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	n, _ := g.ahead()
	t.Fatalf("heal timeout: ahead=%d, bare HEAD=%s, local HEAD=%s",
		n, gitHEAD(t, bare), gitHEAD(t, workdir))
}

func TestPull_HealsAheadAfterRemoteAdvanced(t *testing.T) {
	workdir, bare := setupGitRepoWithBareRemote(t)
	g := NewGitOps(workdir)

	// Scénario : pendant que Bascule était offline, intervention manuelle a poussé
	// un commit directement sur le bare (depuis un autre poste) ET Bascule a un
	// commit local non poussé (séquelle d'un push échoué).
	// On simule l'intervention via un workdir auxiliaire qui clone le bare,
	// commit, et push.
	aux := filepath.Join(t.TempDir(), "aux")
	if out, err := exec.Command("git", "clone", bare, aux).CombinedOutput(); err != nil {
		t.Fatalf("clone bare: %s", out)
	}
	// Configurer identité dans aux pour pouvoir commit.
	exec.Command("git", "-C", aux, "config", "user.email", "aux@test").Run()
	exec.Command("git", "-C", aux, "config", "user.name", "aux").Run()
	if err := os.WriteFile(filepath.Join(aux, "remote-side.md"), []byte("from aux"), 0644); err != nil {
		t.Fatalf("write aux: %v", err)
	}
	if out, err := exec.Command("git", "-C", aux, "add", "-A").CombinedOutput(); err != nil {
		t.Fatalf("aux add: %s", out)
	}
	if out, err := exec.Command("git", "-C", aux, "commit", "-m", "remote-side commit").CombinedOutput(); err != nil {
		t.Fatalf("aux commit: %s", out)
	}
	if out, err := exec.Command("git", "-C", aux, "push").CombinedOutput(); err != nil {
		t.Fatalf("aux push: %s", out)
	}

	// Côté Bascule : commit local non poussé.
	makeCommit(t, workdir, "local-side.md", "from bascule", "local-side commit")

	// Pull doit rebase le commit local par-dessus le remote, puis healing
	// pousse le tout.
	if err := g.Pull(); err != nil {
		t.Fatalf("Pull() failed: %v", err)
	}

	// Polling : attendre que bare HEAD == workdir HEAD et ahead == 0.
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if n, _ := g.ahead(); n == 0 && gitHEAD(t, bare) == gitHEAD(t, workdir) {
			// Vérifier que les deux commits sont présents côté bare.
			out, err := exec.Command("git", "-C", bare, "log", "--format=%s", "-3").Output()
			if err != nil {
				t.Fatalf("bare log: %v", err)
			}
			log := string(out)
			if !strings.Contains(log, "remote-side commit") || !strings.Contains(log, "local-side commit") {
				t.Fatalf("bare missing commits, log=\n%s", log)
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	n, _ := g.ahead()
	t.Fatalf("heal timeout: ahead=%d, bare HEAD=%s, local HEAD=%s",
		n, gitHEAD(t, bare), gitHEAD(t, workdir))
}

func TestPull_AutostashPreservesLocalGitignore(t *testing.T) {
	workdir, bare := setupGitRepoWithBareRemote(t)
	trackGitignore(t, workdir)
	g := NewGitOps(workdir)
	g.setLastFetchError("ancienne erreur")
	pushRemoteChange(t, bare, "content/remote.md", "from remote", "remote commit")

	localGitignore := "public/\n.local/\n"
	if err := os.WriteFile(filepath.Join(workdir, ".gitignore"), []byte(localGitignore), 0644); err != nil {
		t.Fatalf("write local .gitignore: %v", err)
	}
	if err := g.Pull(); err != nil {
		t.Fatalf("Pull() with autostash: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(workdir, ".gitignore"))
	if err != nil {
		t.Fatalf("read .gitignore: %v", err)
	}
	if string(data) != localGitignore {
		t.Fatalf("local .gitignore = %q, want %q", data, localGitignore)
	}
	if _, err := os.Stat(filepath.Join(workdir, "content", "remote.md")); err != nil {
		t.Fatalf("remote commit was not integrated: %v", err)
	}
	if rec := g.readLastFetchError(); rec != nil {
		t.Fatalf("fetch error should be cleared, got %+v", rec)
	}
	if gitHEAD(t, bare) != gitHEAD(t, workdir) {
		t.Fatalf("local HEAD %s != bare HEAD %s", gitHEAD(t, workdir), gitHEAD(t, bare))
	}
}

func TestPush_NonFastForwardAutostashPreservesLocalChanges(t *testing.T) {
	workdir, bare := setupGitRepoWithBareRemote(t)
	trackGitignore(t, workdir)
	g := NewGitOps(workdir)
	pushRemoteChange(t, bare, "content/remote.md", "from remote", "remote commit")
	makeCommit(t, workdir, "local.md", "from bascule", "local commit")

	localGitignore := "public/\n.local/\n"
	if err := os.WriteFile(filepath.Join(workdir, ".gitignore"), []byte(localGitignore), 0644); err != nil {
		t.Fatalf("write local .gitignore: %v", err)
	}
	g.setLastPushError("ancienne erreur")
	g.push()

	if gitHEAD(t, bare) != gitHEAD(t, workdir) {
		t.Fatalf("push did not converge: local HEAD %s, bare HEAD %s", gitHEAD(t, workdir), gitHEAD(t, bare))
	}
	data, err := os.ReadFile(filepath.Join(workdir, ".gitignore"))
	if err != nil {
		t.Fatalf("read .gitignore: %v", err)
	}
	if string(data) != localGitignore {
		t.Fatalf("local .gitignore = %q, want %q", data, localGitignore)
	}
	if rec := g.readLastPushError(); rec != nil {
		t.Fatalf("push error should be cleared, got %+v", rec)
	}
	if rec := g.readLastFetchError(); rec != nil {
		t.Fatalf("push catch-up must not create a fetch error, got %+v", rec)
	}
}

func TestPull_AutostashConflictRequiresManualIntervention(t *testing.T) {
	workdir, bare := setupGitRepoWithBareRemote(t)
	g := NewGitOps(workdir)
	pushRemoteChange(t, bare, "content/test.md", "remote change\n", "remote conflict")
	if err := os.WriteFile(filepath.Join(workdir, "content", "test.md"), []byte("local change\n"), 0644); err != nil {
		t.Fatalf("write local conflict: %v", err)
	}

	if err := g.Pull(); err == nil {
		t.Fatal("Pull() should fail when autostash reapplication conflicts")
	}
	if rec := g.readLastFetchError(); rec == nil || rec.Message != "Conflit local — intervention manuelle requise" {
		t.Fatalf("fetch error = %+v, want manual intervention", g.readLastFetchError())
	}
	status, err := Status(workdir)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if !strings.Contains(status, "UU content/test.md") {
		t.Fatalf("conflict state should be preserved, status = %q", status)
	}
	if stash := runGit(t, workdir, "stash", "list"); stash == "" {
		t.Fatal("autostash should remain available for manual recovery")
	}
	assertMutationBlockedByConflict(t, g, workdir)
}

func TestPull_RebaseConflictBlocksMutation(t *testing.T) {
	workdir, bare := setupGitRepoWithBareRemote(t)
	g := NewGitOps(workdir)
	pushRemoteChange(t, bare, "content/test.md", "remote change\n", "remote conflict")
	makeCommit(t, workdir, "test.md", "local change\n", "local conflict")

	if err := g.Pull(); err == nil {
		t.Fatal("Pull() should fail on a rebase conflict")
	}
	if _, err := os.Stat(filepath.Join(workdir, ".git", "rebase-merge")); err != nil {
		t.Fatalf("rebase state should be preserved: %v", err)
	}
	assertMutationBlockedByConflict(t, g, workdir)
}

func TestPush_RebaseConflictUsesFetchClassification(t *testing.T) {
	workdir, bare := setupGitRepoWithBareRemote(t)
	g := NewGitOps(workdir)
	pushRemoteChange(t, bare, "content/test.md", "remote change\n", "remote conflict")
	makeCommit(t, workdir, "test.md", "local change\n", "local conflict")

	g.push()

	if rec := g.readLastPushError(); rec == nil || rec.Message != "Conflit local — intervention manuelle requise" {
		t.Fatalf("push error = %+v, want manual intervention", g.readLastPushError())
	}
	status, err := Status(workdir)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if !strings.Contains(status, "UU content/test.md") {
		t.Fatalf("rebase conflict state should be preserved, status = %q", status)
	}
	assertMutationBlockedByConflict(t, g, workdir)
}

func TestPush_ConcurrentSerialized(t *testing.T) {
	workdir, bare := setupGitRepoWithBareRemote(t)
	g := NewGitOps(workdir)

	// Commit A présent avant le 1er push.
	makeCommit(t, workdir, "a.md", "a", "commit A")

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		g.push()
	}()

	// Laisser #1 acquérir pushMu et entrer dans `git push`. Si #1 termine
	// avant que B soit créé, le test reste correct : #2 verra ahead=1 et
	// poussera B de toute façon. La sérialisation garantit seulement
	// qu'aucun commit ne peut se glisser entre deux résolutions de HEAD
	// au sein d'un même git push.
	time.Sleep(30 * time.Millisecond)

	// Commit B créé pendant (ou juste après) que #1 tourne.
	makeCommit(t, workdir, "b.md", "b", "commit B")

	go func() {
		defer wg.Done()
		g.push()
	}()

	wg.Wait()

	// Post-condition : tous les commits présents sur le bare, aucun sidecar.
	if gitHEAD(t, bare) != gitHEAD(t, workdir) {
		t.Fatalf("bare HEAD %s != local HEAD %s", gitHEAD(t, bare), gitHEAD(t, workdir))
	}
	if n, _ := g.ahead(); n != 0 {
		t.Errorf("ahead = %d, want 0", n)
	}
	if rec := g.readLastPushError(); rec != nil {
		t.Errorf("last-push-error.json should not exist, got %+v", rec)
	}
}

func TestPull_WritesFetchErrorSidecar_Network(t *testing.T) {
	dir := setupGitRepo(t)
	// Bogus remote — erreur classée comme réseau ou "does not appear...".
	bogus := filepath.Join(t.TempDir(), "nope")
	if out, err := exec.Command("git", "-C", dir, "remote", "add", "origin", bogus).CombinedOutput(); err != nil {
		t.Fatalf("remote add: %s", out)
	}

	g := NewGitOps(dir)
	if err := g.Pull(); err == nil {
		t.Fatal("Pull() should fail on bogus remote")
	}

	rec := g.readLastFetchError()
	if rec == nil {
		t.Fatalf("last-fetch-error.json should exist after failed Pull()")
	}
	if rec.Message == "" {
		t.Errorf("sanitized message should be non-empty")
	}
	// Fuite éventuelle : le chemin bogus ne doit pas apparaître.
	if strings.Contains(rec.Message, "nope") || strings.Contains(rec.Message, "/tmp/") {
		t.Errorf("sanitized message leaks path: %q", rec.Message)
	}
}

func TestPull_ClearsFetchErrorSidecar(t *testing.T) {
	workdir, _ := setupGitRepoWithBareRemote(t)
	g := NewGitOps(workdir)

	// Pré-existant : sidecar fetch présent d'une panne antérieure.
	g.setLastFetchError("Erreur réseau — remote injoignable")
	if rec := g.readLastFetchError(); rec == nil {
		t.Fatalf("pre-condition: sidecar should exist")
	}

	if err := g.Pull(); err != nil {
		t.Fatalf("Pull() on healthy remote: %v", err)
	}

	if rec := g.readLastFetchError(); rec != nil {
		t.Errorf("sidecar should be cleared after successful Pull(), got %+v", rec)
	}
}
