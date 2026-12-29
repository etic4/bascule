package git

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// GitState is the observable git sync state exposed via /api/git/status.
// All fields except LastPushError/LastFetchError are derived from git itself
// at each call — no in-memory caching, no loss on restart.
type GitState struct {
	Enabled          bool      `json:"enabled"`
	HasRemote        bool      `json:"hasRemote"`
	HasUpstream      bool      `json:"hasUpstream"`
	LastCommitAt     time.Time `json:"lastCommitAt"`
	LastPushAt       time.Time `json:"lastPushAt"`
	LastPushError    string    `json:"lastPushError"`
	LastPushErrorAt  time.Time `json:"lastPushErrorAt"`
	LastFetchError   string    `json:"lastFetchError"`
	LastFetchErrorAt time.Time `json:"lastFetchErrorAt"`
	Ahead            int       `json:"ahead"`
}

const stateCmdTimeout = 2 * time.Second

// ComputeState reads the current git state from the repository and from the
// .bascule/last-*-error.json sidecars. Safe to call concurrently.
func (g *GitOps) ComputeState() GitState {
	if !IsGitRepo(g.root) {
		return GitState{Enabled: false}
	}

	st := GitState{
		Enabled:   true,
		HasRemote: g.hasRemote,
	}

	// Resolve upstream ref first — subsequent calls depend on it.
	upstream, hasUpstream := g.resolveUpstream()
	st.HasUpstream = hasUpstream

	// Run the independent git queries in parallel.
	var wg sync.WaitGroup
	var lastCommitAt, lastPushAt time.Time
	var ahead int

	wg.Add(1)
	go func() {
		defer wg.Done()
		lastCommitAt = parseCommitTime(runGitWithTimeout(g.root, "log", "-1", "--format=%cI", "HEAD"))
	}()

	if hasUpstream {
		wg.Add(2)
		go func() {
			defer wg.Done()
			lastPushAt = parseCommitTime(runGitWithTimeout(g.root, "log", "-1", "--format=%cI", upstream))
		}()
		go func() {
			defer wg.Done()
			ahead = parseCount(runGitWithTimeout(g.root, "rev-list", "--count", upstream+"..HEAD"))
		}()
	}

	wg.Wait()

	st.LastCommitAt = lastCommitAt
	st.LastPushAt = lastPushAt
	st.Ahead = ahead

	if rec := g.readLastPushError(); rec != nil {
		st.LastPushError = rec.Message
		if t, err := time.Parse(time.RFC3339, rec.At); err == nil {
			st.LastPushErrorAt = t
		}
	}
	if rec := g.readLastFetchError(); rec != nil {
		st.LastFetchError = rec.Message
		if t, err := time.Parse(time.RFC3339, rec.At); err == nil {
			st.LastFetchErrorAt = t
		}
	}

	return st
}

func (g *GitOps) resolveUpstream() (string, bool) {
	out := runGitWithTimeout(g.root, "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}")
	ref := strings.TrimSpace(out)
	if ref == "" {
		return "", false
	}
	return ref, true
}

func runGitWithTimeout(root string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), stateCmdTimeout)
	defer cancel()
	full := append([]string{"-C", root}, args...)
	cmd := exec.CommandContext(ctx, "git", full...)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func parseCommitTime(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}
	}
	return t
}

func parseCount(s string) int {
	if s == "" {
		return 0
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}
