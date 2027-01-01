package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"bascule/pkg/auth"
)

// The test binary acts as bascule when it is started by bascule().
func TestMain(m *testing.M) {
	if os.Getenv("BASCULE_TEST_MAIN") != "" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// bascule runs the program in dir and returns its outputs and its exit code.
func bascule(t *testing.T, dir, input string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = append(os.Environ(), "BASCULE_TEST_MAIN=1")
	var out, errs bytes.Buffer
	cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr = dir, strings.NewReader(input), &out, &errs
	if err := cmd.Run(); err != nil && cmd.ProcessState == nil {
		t.Fatal(err)
	}
	return out.String(), errs.String(), cmd.ProcessState.ExitCode()
}

func newSite(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "site")
	if err := cmdInit([]string{dir}, io.Discard); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestProgram(t *testing.T) {
	site, empty := newSite(t), t.TempDir()
	for _, tc := range []struct {
		dir, args      string
		code           int
		stdout, stderr string // expected extracts
	}{
		{empty, "", 1, "", "Commandes :"},
		{empty, "help", 0, "Commandes :", ""},
		{empty, "--help", 0, "Commandes :", ""},
		{empty, "-h", 0, "Commandes :", ""},
		{empty, "help help", 0, "Commandes :", ""},
		{empty, "help init", 0, "--template <nom>", ""},
		{empty, "init --help", 0, "--template <nom>", ""},
		{empty, "init -h", 0, "--template <nom>", ""},
		{empty, "help snapshot list", 0, "--limit <nombre>", ""},
		{empty, "publier", 1, "", "commande inconnue : publier"},
		{empty, "help publier", 1, "", "commande inconnue : publier"},
		{empty, "licenses", 0, "GNU AFFERO GENERAL PUBLIC LICENSE", ""},
		{empty, "init x --template absent", 1, "", "absent"},
		{empty, "init", 1, "", "il manque le dossier"},
		{empty, "build mon-site", 1, "", "option --root"},
		{empty, "build", 1, "", "n'est pas un site Bascule"},
		{empty, "build --root absent", 1, "", "absent n'est pas un site Bascule"},
		{empty, "serve --port 0", 1, "", "n'est pas un site Bascule"},
		{empty, "create-admin", 1, "", "n'est pas un site Bascule"},
		{empty, "validate", 1, "n'est pas un site Bascule", ""},
		{empty, "snapshot", 1, "", "n'est pas un site Bascule"},
		{empty, "snapshot list", 1, "", "n'est pas un site Bascule"},
		{empty, "restore 1", 1, "", "n'est pas un site Bascule"},
		{empty, "backup x.db", 1, "", "n'est pas un site Bascule"},
		{site, "build", 0, "", ""},
		{site, "validate", 0, "Aucun problème trouvé.", ""},
		{site, "serve --port abc", 1, "", "--port doit être un nombre"},
		{site, "serve --port 70000", 1, "", "--port doit être un nombre"},
		{site, "snapshot --name essai", 0, "Snapshot 1 créé.", ""},
		{site, "snapshot list --limit 0", 1, "", "--limit"},
		{site, "restore", 1, "", "un numéro de snapshot est attendu"},
		{site, "restore abc", 1, "", "numéro de snapshot invalide"},
		{site, "restore 99", 1, "", "introuvable"},
	} {
		t.Run(strings.ReplaceAll(tc.args, " ", "_"), func(t *testing.T) {
			stdout, stderr, code := bascule(t, tc.dir, "", strings.Fields(tc.args)...)
			if code != tc.code || !strings.Contains(stdout, tc.stdout) || !strings.Contains(stderr, tc.stderr) {
				t.Errorf("code %d\nsortie : %s\nerreurs : %s", code, stdout, stderr)
			}
			if code != 0 && tc.stdout == "" && stdout != "" {
				t.Errorf("une erreur ne s'écrit pas sur la sortie : %s", stdout)
			}
		})
	}
	if entries, _ := os.ReadDir(empty); len(entries) > 0 {
		t.Errorf("une commande a écrit %s dans un dossier qui n'est pas un site", entries[0].Name())
	}
	if _, err := os.Stat(filepath.Join(site, "public", "index.html")); err != nil {
		t.Error(err)
	}
}

func TestCreateAdmin(t *testing.T) {
	site := newSite(t)
	create := func(input string) error {
		return cmdCreateAdmin([]string{"--root", site}, strings.NewReader(input), io.Discard)
	}
	for _, input := range []string{"", "\n\n", "alice\n", "\nsecret\n", "alice\n" + strings.Repeat("x", 73) + "\n"} {
		if err := create(input); err == nil {
			t.Errorf("%q doit être refusé", input)
		}
	}
	// With the line ends of Windows, and without the last one.
	for name, input := range map[string]string{"alice": " alice \r\n secret \r\n", "bob": "bob\n secret "} {
		if err := create(input); err != nil {
			t.Fatal(err)
		}
		store := auth.NewUserStore(site)
		if err := store.Load(); err != nil {
			t.Fatal(err)
		}
		if user := store.FindUser(name); user == nil || user.Role != "admin" || !auth.VerifyPassword(user.Hash, " secret ") {
			t.Errorf("compte %s : %+v", name, user)
		}
	}
	if err := create("alice\nautre\n"); err == nil {
		t.Error("le compte existe déjà")
	}

	accounts := filepath.Join(site, ".bascule", "users.json")
	write(t, accounts, "{")
	if err := create("carole\nsecret\n"); err == nil {
		t.Error("un fichier de comptes illisible doit être signalé")
	}
	if data, _ := os.ReadFile(accounts); string(data) != "{" {
		t.Error("le fichier de comptes illisible a été remplacé")
	}
}

// output can be read while the command writes.
type output struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (o *output) Write(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.buf.Write(p)
}

func (o *output) String() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.buf.String()
}

func TestServe(t *testing.T) {
	site := newSite(t)
	if err := cmdBuild([]string{"--root", site}); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	var out output
	done := make(chan error, 1)
	go func() { done <- cmdServe(ctx, []string{"--root", site, "--port", "0"}, &out) }()

	var address string
	for deadline := time.Now().Add(20 * time.Second); address == ""; time.Sleep(10 * time.Millisecond) {
		if strings.Contains(out.String(), "Code pour créer le premier") {
			address = regexp.MustCompile(`http://localhost:\d+/`).FindString(out.String())
		}
		select {
		case err := <-done:
			t.Fatalf("arrêt inattendu : %v", err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("pas d'adresse : %s", out.String())
		}
	}
	for _, path := range []string{"", "admin/"} {
		res, err := http.Get(address + path)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 200 {
			t.Errorf("/%s : %s", path, res.Status)
		}
	}
	stop()
	select {
	case err := <-done:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("le serveur ne s'arrête pas")
	}
}

func TestServePortInUse(t *testing.T) {
	busy, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	site := newSite(t)
	var out bytes.Buffer
	port := fmt.Sprint(busy.Addr().(*net.TCPAddr).Port)
	err = cmdServe(context.Background(), []string{"--root", site, "--port", port}, &out)
	if err == nil || !strings.Contains(err.Error(), "déjà utilisé") || out.Len() > 0 {
		t.Errorf("%v, sortie %q", err, &out)
	}
	if _, err := os.Stat(filepath.Join(site, ".bascule")); err == nil {
		t.Error("le site a été modifié")
	}
}

func TestFileOptionAcceptsEquivalentPaths(t *testing.T) {
	site := newSite(t)
	page := filepath.Join(site, "content", "_index.md")
	before, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}
	run(t, cmdSnapshot, "--root", site)
	write(t, page, "autre")
	if out := run(t, cmdSnapshotList, "--root", site, "--file", "./content//_index.md"); !strings.Contains(out, "automatique") && !strings.Contains(out, "manuel") {
		t.Errorf("historique du fichier : %s", out)
	}
	run(t, cmdRestore, "--root", site, "1", "--file", "./content/_index.md")
	if got, _ := os.ReadFile(page); !bytes.Equal(got, before) {
		t.Errorf("fichier non restauré : %s", got)
	}
}
