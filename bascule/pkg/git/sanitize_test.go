package git

import (
	"context"
	"testing"
	"time"
)

func TestGitCommandTimedOut(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	if gitCommandTimedOut(ctx) {
		t.Fatal("active context must not be classified as timed out")
	}
	cancel()
	if gitCommandTimedOut(ctx) {
		t.Fatal("manual cancellation must not be classified as timed out")
	}

	deadlineCtx, deadlineCancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer deadlineCancel()
	if !gitCommandTimedOut(deadlineCtx) {
		t.Fatal("expired deadline must be classified as timed out")
	}
}

func TestSanitizePushError(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{"ssh: Could not resolve hostname github.com: Temporary failure", "Erreur réseau — remote injoignable"},
		{"fatal: unable to access 'https://example.com/r.git/': Failed to connect to example.com port 443: Connection refused", "Erreur réseau — remote injoignable"},
		{"fatal: unable to connect — Network is unreachable", "Erreur réseau — remote injoignable"},
		{"ssh: connect to host github.com port 22: Operation timed out", "Erreur réseau — remote injoignable"},

		{"Permission denied (publickey).\nfatal: Could not read from remote repository.", "Erreur d'authentification — vérifier la clé SSH"},
		{"remote: HTTP Basic: Access denied\nfatal: Authentication failed for 'https://...'", "Erreur d'authentification — vérifier la clé SSH"},
		{"Host key verification failed.\nfatal: Could not read from remote repository.", "Hôte SSH non reconnu — vérifier known_hosts"},
		{"fatal: could not read Username for 'https://example.com': terminal prompts disabled", "Authentification Git non interactive à corriger"},
		{"remote: Invalid username or password.", "Authentification Git non interactive à corriger"},

		{"error: cannot rebase: You have unstaged changes.", "Modifications locales à committer ou stasher"},
		{"fatal: The current branch main has no upstream branch.", "Configuration de branche requise — upstream absent"},

		{"! [rejected] main -> main (non-fast-forward)", "Conflit avec le remote — rebase requis"},
		{"hint: Updates were rejected because the remote contains work that you do not have\nhint: fetch first", "Conflit avec le remote — rebase requis"},

		{"fatal: No configured push destination.", "Remote non configuré correctement"},
		{"fatal: 'origin' does not appear to be a git repository", "Remote non configuré correctement"},
		{"remote: Repository not found.", "Remote non configuré correctement"},

		{"", "Erreur de synchronisation distante"},
		{"weird unknown error", "Erreur de synchronisation distante"},
	}
	for _, tc := range cases {
		got := sanitizePushError(tc.raw)
		if got != tc.want {
			t.Errorf("sanitizePushError(%q) = %q ; want %q", tc.raw, got, tc.want)
		}
	}
}

func TestSanitizeFetchError(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{"ssh: Could not resolve hostname github.com: Temporary failure", "Erreur réseau — remote injoignable"},
		{"Permission denied (publickey).", "Erreur d'authentification — vérifier la clé SSH"},
		{"Host key verification failed.", "Hôte SSH non reconnu — vérifier known_hosts"},
		{"fatal: could not read Password for 'https://example.com': terminal prompts disabled", "Authentification Git non interactive à corriger"},
		{"remote: Invalid username or password.", "Authentification Git non interactive à corriger"},
		{"fatal: 'origin' does not appear to be a git repository", "Remote non configuré correctement"},
		{"remote: Repository not found.", "Remote non configuré correctement"},
		{"error: cannot rebase: You have unstaged changes.", "Modifications locales à committer ou stasher"},
		{"There is no tracking information for the current branch.", "Configuration de branche requise — upstream absent"},
		{"CONFLICT (content): Merge conflict in content/test.md", "Conflit local — intervention manuelle requise"},
		{"error: could not apply abc123... edit", "Conflit local — intervention manuelle requise"},
		{"error: Your local changes to the following files would be overwritten by merge", "Conflit local — intervention manuelle requise"},
		{"", "Erreur de récupération distante"},
		{"weird unknown error", "Erreur de récupération distante"},
	}
	for _, tc := range cases {
		got := sanitizeFetchError(tc.raw)
		if got != tc.want {
			t.Errorf("sanitizeFetchError(%q) = %q ; want %q", tc.raw, got, tc.want)
		}
	}
}
