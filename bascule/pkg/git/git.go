package git

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// IsGitRepo checks if the given directory is a git repository.
func IsGitRepo(root string) bool {
	cmd := exec.Command("git", "-C", root, "rev-parse", "--git-dir")
	return cmd.Run() == nil
}

// GitOps serializes git operations with a mutex.
// The mutex protects: write → git add → commit, and push-time rebase.
// Push is async (one goroutine per Do or per healing Pull).
type GitOps struct {
	root      string
	mu        sync.Mutex
	pushMu    sync.Mutex // serializes push() calls; see push() for why
	hasRemote bool
}

// NewGitOps creates a GitOps for the given project root.
// Reads once whether a remote is configured.
func NewGitOps(root string) *GitOps {
	hasRemote := false
	cmd := exec.Command("git", "-C", root, "remote")
	if out, err := cmd.Output(); err == nil && strings.TrimSpace(string(out)) != "" {
		hasRemote = true
	}

	return &GitOps{
		root:      root,
		hasRemote: hasRemote,
	}
}

// Do executes writeFn under mutex, stages the given paths, commits, and pushes async.
// writeFn runs inside the critical section — use it for hash checks + disk writes.
func (g *GitOps) Do(writeFn func() error, message string, paths []string) error {
	g.mu.Lock()
	committed, err := g.doLocked(writeFn, message, paths)
	g.mu.Unlock()

	if err != nil {
		return err
	}
	if committed && g.hasRemote {
		g.launchPush()
	}
	return nil
}

// launchPush clears the previous error synchronously so a post-mutation status
// refresh never mistakes a settled error for one from this new attempt.
func (g *GitOps) launchPush() {
	g.clearLastPushError()
	go g.push()
}

// doLocked runs the write+stage+commit sequence. Caller holds mu.
func (g *GitOps) doLocked(writeFn func() error, message string, paths []string) (bool, error) {
	if err := g.checkNoConflict(); err != nil {
		return false, err
	}
	if err := writeFn(); err != nil {
		return false, err
	}
	if len(paths) == 0 {
		return false, nil
	}

	// Restrict every index operation to the mutation paths. In particular,
	// unrelated changes that were already staged must stay out of this commit.
	stageArgs := append([]string{"-C", g.root, "add", "-A", "--"}, paths...)
	stageCmd := exec.Command("git", stageArgs...)
	if output, err := stageCmd.CombinedOutput(); err != nil {
		return false, fmt.Errorf("git add : %s", strings.TrimSpace(string(output)))
	}

	// Nothing staged for these paths? Other staged changes do not make this
	// mutation a commit.
	statusArgs := append([]string{"-C", g.root, "diff", "--cached", "--quiet", "--"}, paths...)
	statusCmd := exec.Command("git", statusArgs...)
	if statusCmd.Run() == nil {
		return false, nil
	}

	// --only preserves unrelated staged changes instead of including them.
	commitArgs := append([]string{"-C", g.root, "commit", "--only", "-m", message, "--"}, paths...)
	commitCmd := exec.Command("git", commitArgs...)
	if output, err := commitCmd.CombinedOutput(); err != nil {
		return false, fmt.Errorf("git commit : %s", strings.TrimSpace(string(output)))
	}

	return true, nil
}

// push pushes to remote with retry. On non-fast-forward, pulls --rebase --autostash under mutex.
// On success, clears the last-push-error sidecar. On failure, writes a sanitized
// message to the sidecar (raw stderr stays in server logs for diagnosis).
//
// pushMu sérialise les push() concurrents : `git push` résout HEAD à son
// démarrage, donc un commit créé pendant qu'un push tourne n'est pas inclus
// dans ce push. Sans sérialisation, un spawn concurrent qui serait *skip*
// laisserait son commit orphelin. Avec sérialisation, le 2e push attend et
// relance `git push` avec HEAD frais. Ordre : pushMu → g.mu.
func (g *GitOps) push() {
	g.pushMu.Lock()
	defer g.pushMu.Unlock()

	// Rien à pousser, rien à réparer : sortie rapide. Évite la rafale de
	// `git push` "Everything up-to-date" quand N goroutines s'empilent
	// pendant qu'un healer tourne — seule la 1re débloquée voit ahead>0
	// et pousse, les suivantes sortent ici. hasUpstream=false signifie
	// que l'upstream n'est pas (encore) configuré — dans ce cas on laisse
	// `git push` tourner, il produira un sidecar d'erreur lisible.
	if count, hasUpstream := g.ahead(); hasUpstream && count == 0 && g.readLastPushError() == nil {
		return
	}

	for attempt := 0; attempt < 3; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		pushCmd := exec.CommandContext(ctx, "git", "-C", g.root, "push")
		output, err := pushCmd.CombinedOutput()
		timedOut := gitCommandTimedOut(ctx)
		cancel()

		if err == nil {
			g.clearLastPushError()
			return
		}
		if timedOut {
			log.Printf("git push : %s", gitTimeoutMessage)
			g.setLastPushError(gitTimeoutMessage)
			return
		}
		outStr := string(output)
		if !strings.Contains(outStr, "non-fast-forward") &&
			!strings.Contains(outStr, "fetch first") {
			trimmed := strings.TrimSpace(outStr)
			log.Printf("git push : %s", trimmed)
			g.setLastPushError(sanitizePushError(trimmed))
			return
		}

		// Rebase under mutex to prevent concurrent commits during rebase.
		// Autostash preserves unrelated local edits; conflicts are left for
		// manual intervention, including any stash retained by Git.
		g.mu.Lock()
		rebaseCtx, rebaseCancel := context.WithTimeout(context.Background(), 30*time.Second)
		rebaseCmd := exec.CommandContext(rebaseCtx, "git", "-C", g.root, "pull", "--rebase", "--autostash")
		rebaseOut, rebaseErr := rebaseCmd.CombinedOutput()
		rebaseTimedOut := gitCommandTimedOut(rebaseCtx)
		hasConflicts := g.hasUnmergedPaths()
		rebaseCancel()
		if rebaseErr != nil || hasConflicts {
			g.mu.Unlock()
			if rebaseTimedOut {
				log.Printf("git pull --rebase --autostash : %s", gitTimeoutMessage)
				g.setLastPushError(gitTimeoutMessage)
				return
			}
			trimmed := strings.TrimSpace(string(rebaseOut))
			log.Printf("git pull --rebase --autostash : %s", trimmed)
			if hasConflicts {
				g.setLastPushError(gitConflictMessage)
				return
			}
			g.setLastPushError(sanitizeFetchError(trimmed))
			return
		}
		g.mu.Unlock()
	}
	log.Printf("git push : échec après 3 tentatives")
	g.setLastPushError("Erreur de synchronisation distante (3 tentatives échouées)")
}

// ahead returns (count, hasUpstream). count is the number of local commits
// not yet pushed ; hasUpstream=false signals that no upstream is configured
// (in which case count is meaningless). Reuses resolveUpstream from state.go.
func (g *GitOps) ahead() (int, bool) {
	upstream, ok := g.resolveUpstream()
	if !ok {
		return 0, false
	}
	return parseCount(runGitWithTimeout(g.root, "rev-list", "--count", upstream+"..HEAD")), true
}

const gitConflictMessage = "Conflit local — intervention manuelle requise"

// CheckNoConflict returns an error when content mutations or builds would be
// unsafe because Git needs manual recovery. Non-Git sites remain buildable.
func CheckNoConflict(root string) error {
	if !IsGitRepo(root) {
		return nil
	}
	g := &GitOps{root: root}
	return g.checkNoConflict()
}

func (g *GitOps) checkNoConflict() error {
	gitDir := runGitWithTimeout(g.root, "rev-parse", "--git-dir")
	if gitDir == "" {
		return errors.New("État Git indisponible — réessayer")
	}
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(g.root, gitDir)
	}
	for _, name := range []string{"rebase-merge", "rebase-apply"} {
		_, err := os.Stat(filepath.Join(gitDir, name))
		if err == nil {
			return errors.New(gitConflictMessage)
		}
		if !os.IsNotExist(err) {
			return fmt.Errorf("vérification de l'état Git : %w", err)
		}
	}
	unmerged, err := g.unmergedPaths()
	if err != nil {
		return fmt.Errorf("vérification de l'état Git : %w", err)
	}
	if unmerged {
		return errors.New(gitConflictMessage)
	}
	return nil
}

func (g *GitOps) unmergedPaths() (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), stateCmdTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "-C", g.root, "diff", "--name-only", "--diff-filter=U")
	output, err := cmd.Output()
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(output)) != "", nil
}

// hasUnmergedPaths also catches autostash reapplication conflicts on Git
// versions that report them while returning a successful pull exit status.
func (g *GitOps) hasUnmergedPaths() bool {
	unmerged, err := g.unmergedPaths()
	return err == nil && unmerged
}

const gitTimeoutMessage = "Dépassement du délai de synchronisation Git"

// gitCommandTimedOut must be checked before cancel(), which would otherwise
// make every completed command look canceled.
func gitCommandTimedOut(ctx context.Context) bool {
	return errors.Is(ctx.Err(), context.DeadlineExceeded)
}

// Pull runs git pull --rebase --autostash under mutex (blocks commits during pull).
// No-op if the repo has no remote configured. Alimente last-fetch-error.json
// pour que l'UI voie immédiatement une panne au login. Sur succès, si des
// commits locaux n'ont pas été poussés (séquelle d'une panne précédente),
// spawn un push asynchrone pour auto-réparer au retour de l'admin.
func (g *GitOps) Pull() error {
	if !g.hasRemote {
		return nil
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", "-C", g.root, "pull", "--rebase", "--autostash")
	output, err := cmd.CombinedOutput()
	timedOut := gitCommandTimedOut(ctx)
	hasConflicts := g.hasUnmergedPaths()
	if err != nil || hasConflicts {
		// Do not abort or resolve a rebase/autostash conflict automatically:
		// Git leaves enough state (and possibly a stash) for manual recovery.
		if timedOut {
			log.Printf("git pull --rebase --autostash : %s", gitTimeoutMessage)
			g.setLastFetchError(gitTimeoutMessage)
			return fmt.Errorf("git pull : %s", gitTimeoutMessage)
		}
		trimmed := strings.TrimSpace(string(output))
		log.Printf("git pull --rebase --autostash : %s", trimmed)
		if hasConflicts {
			g.setLastFetchError(gitConflictMessage)
			return fmt.Errorf("git pull : %s", gitConflictMessage)
		}
		g.setLastFetchError(sanitizeFetchError(trimmed))
		return fmt.Errorf("git pull : %s", trimmed)
	}
	g.clearLastFetchError()
	if count, ok := g.ahead(); ok && count > 0 {
		g.launchPush()
	}
	return nil
}

// ActivityEntry represents a single git log entry.
type ActivityEntry struct {
	Hash    string   `json:"hash"`
	Author  string   `json:"author"`
	Date    string   `json:"date"`
	Message string   `json:"message"`
	Files   []string `json:"files"`
}

// RecentActivity returns recent git log entries that touch content/ or medias/.
func RecentActivity(root string, limit int) ([]ActivityEntry, error) {
	if !IsGitRepo(root) {
		return []ActivityEntry{}, nil
	}

	cmd := exec.Command("git", "-C", root, "log",
		fmt.Sprintf("--pretty=format:%%H%%x00%%an%%x00%%aI%%x00%%s%%x00"),
		"--name-only",
		"--relative",
		fmt.Sprintf("-n%d", limit),
		"--", "content/", "medias/",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return []ActivityEntry{}, nil
	}

	raw := strings.TrimSpace(string(output))
	if raw == "" {
		return []ActivityEntry{}, nil
	}

	entries := []ActivityEntry{}
	// Commits are separated by blank lines
	blocks := strings.Split(raw, "\n\n")
	for _, block := range blocks {
		block = strings.TrimSpace(block)
		if block == "" {
			continue
		}
		lines := strings.Split(block, "\n")
		if len(lines) == 0 {
			continue
		}
		// First line: hash\x00author\x00date\x00message\x00
		parts := strings.Split(lines[0], "\x00")
		if len(parts) < 4 {
			continue
		}
		entry := ActivityEntry{
			Hash:    parts[0],
			Author:  parts[1],
			Date:    parts[2],
			Message: parts[3],
			Files:   []string{},
		}
		// Remaining lines are file paths
		for _, line := range lines[1:] {
			f := strings.TrimSpace(line)
			if f != "" && (strings.HasPrefix(f, "content/") || strings.HasPrefix(f, "medias/")) {
				entry.Files = append(entry.Files, f)
			}
		}
		// Only include entries with relevant files
		if len(entry.Files) > 0 {
			entries = append(entries, entry)
		}
	}

	return entries, nil
}

// Status returns the git status output.
func Status(root string) (string, error) {
	if !IsGitRepo(root) {
		return "pas un dépôt git", nil
	}
	cmd := exec.Command("git", "-C", root, "status", "--short")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git status : %s", strings.TrimSpace(string(output)))
	}
	return strings.TrimSpace(string(output)), nil
}

// --- Error persistence (push & fetch) ---

// pushErrorRecord is the payload written to .bascule/last-push-error.json and
// .bascule/last-fetch-error.json. File present = last operation failed.
type pushErrorRecord struct {
	Message string `json:"message"`
	At      string `json:"at"` // RFC3339
}

func (g *GitOps) pushErrorPath() string {
	return filepath.Join(g.root, ".bascule", "last-push-error.json")
}

func (g *GitOps) fetchErrorPath() string {
	return filepath.Join(g.root, ".bascule", "last-fetch-error.json")
}

func writeErrorFile(path, msg string) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		log.Printf("git error persistence : mkdir %s : %v", filepath.Dir(path), err)
		return
	}
	rec := pushErrorRecord{Message: msg, At: time.Now().UTC().Format(time.RFC3339)}
	data, err := json.Marshal(rec)
	if err != nil {
		log.Printf("git error persistence : marshal : %v", err)
		return
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		log.Printf("git error persistence : write %s : %v", path, err)
	}
}

func removeErrorFile(path string) {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("git error persistence : remove %s : %v", path, err)
	}
}

func readErrorFile(path string) *pushErrorRecord {
	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("git error persistence : read %s : %v", path, err)
		}
		return nil
	}
	var rec pushErrorRecord
	if err := json.Unmarshal(data, &rec); err != nil {
		log.Printf("git error persistence : invalid JSON in %s : %v", path, err)
		return nil
	}
	return &rec
}

func (g *GitOps) setLastPushError(msg string)         { writeErrorFile(g.pushErrorPath(), msg) }
func (g *GitOps) clearLastPushError()                 { removeErrorFile(g.pushErrorPath()) }
func (g *GitOps) readLastPushError() *pushErrorRecord { return readErrorFile(g.pushErrorPath()) }

func (g *GitOps) setLastFetchError(msg string)         { writeErrorFile(g.fetchErrorPath(), msg) }
func (g *GitOps) clearLastFetchError()                 { removeErrorFile(g.fetchErrorPath()) }
func (g *GitOps) readLastFetchError() *pushErrorRecord { return readErrorFile(g.fetchErrorPath()) }

// --- Error sanitization ---

// sanitizePushError classifies a raw `git push` stderr into a short,
// user-safe message. Leaks no URLs, filesystem paths, or verbose stderr.
// The raw message still lives in server logs via log.Printf for admin
// diagnosis; only the sanitized form is persisted and returned via the API.
func sanitizePushError(raw string) string {
	lower := strings.ToLower(raw)
	switch {
	case strings.Contains(lower, "could not resolve host"),
		strings.Contains(lower, "connection refused"),
		strings.Contains(lower, "network is unreachable"),
		strings.Contains(lower, "timed out"):
		return "Erreur réseau — remote injoignable"
	case strings.Contains(lower, "host key verification failed"):
		return "Hôte SSH non reconnu — vérifier known_hosts"
	case strings.Contains(lower, "terminal prompts disabled"),
		strings.Contains(lower, "could not read username"),
		strings.Contains(lower, "could not read password"),
		strings.Contains(lower, "invalid username or password"),
		strings.Contains(lower, "invalid credentials"):
		return "Authentification Git non interactive à corriger"
	case strings.Contains(lower, "permission denied"),
		strings.Contains(lower, "authentication failed"),
		strings.Contains(lower, "publickey"):
		return "Erreur d'authentification — vérifier la clé SSH"
	case strings.Contains(lower, "unstaged changes"),
		strings.Contains(lower, "cannot rebase"):
		return "Modifications locales à committer ou stasher"
	case strings.Contains(lower, "no tracking information"),
		strings.Contains(lower, "no upstream"):
		return "Configuration de branche requise — upstream absent"
	case strings.Contains(lower, "non-fast-forward"),
		strings.Contains(lower, "fetch first"),
		strings.Contains(lower, "rejected"):
		return "Conflit avec le remote — rebase requis"
	case strings.Contains(lower, "no configured push destination"),
		strings.Contains(lower, "does not appear to be a git repository"),
		strings.Contains(lower, "repository not found"):
		return "Remote non configuré correctement"
	default:
		return "Erreur de synchronisation distante"
	}
}

// sanitizeFetchError classifies a raw `git fetch` stderr into a short,
// user-safe message. Same contract as sanitizePushError.
func sanitizeFetchError(raw string) string {
	lower := strings.ToLower(raw)
	switch {
	case strings.Contains(lower, "could not resolve host"),
		strings.Contains(lower, "connection refused"),
		strings.Contains(lower, "network is unreachable"),
		strings.Contains(lower, "timed out"):
		return "Erreur réseau — remote injoignable"
	case strings.Contains(lower, "host key verification failed"):
		return "Hôte SSH non reconnu — vérifier known_hosts"
	case strings.Contains(lower, "terminal prompts disabled"),
		strings.Contains(lower, "could not read username"),
		strings.Contains(lower, "could not read password"),
		strings.Contains(lower, "invalid username or password"),
		strings.Contains(lower, "invalid credentials"):
		return "Authentification Git non interactive à corriger"
	case strings.Contains(lower, "permission denied"),
		strings.Contains(lower, "authentication failed"),
		strings.Contains(lower, "publickey"):
		return "Erreur d'authentification — vérifier la clé SSH"
	case strings.Contains(lower, "unstaged changes"),
		strings.Contains(lower, "cannot rebase"):
		return "Modifications locales à committer ou stasher"
	case strings.Contains(lower, "no tracking information"),
		strings.Contains(lower, "no upstream"):
		return "Configuration de branche requise — upstream absent"
	case strings.Contains(lower, "does not appear to be a git repository"),
		strings.Contains(lower, "repository not found"):
		return "Remote non configuré correctement"
	case strings.Contains(lower, "conflict"),
		strings.Contains(lower, "could not apply"),
		strings.Contains(lower, "would be overwritten"):
		return "Conflit local — intervention manuelle requise"
	default:
		return "Erreur de récupération distante"
	}
}
