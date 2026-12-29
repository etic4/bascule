package migrate

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, root, name, content string) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func assertContent(t *testing.T, root, name, want string) {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(root, name))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("%s = %q, attendu %q", name, got, want)
	}
}

func assertAbsent(t *testing.T, root, name string) {
	t.Helper()
	if _, err := os.Lstat(filepath.Join(root, name)); !os.IsNotExist(err) {
		t.Errorf("%s devrait être absent (err=%v)", name, err)
	}
}

func TestFromMargo_RenamesData(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".margo/users.json", "comptes")
	write(t, root, "margo.defaults.toml", "schema")

	// Le second appel vérifie qu'un site migré n'est plus modifié.
	for i := 0; i < 2; i++ {
		if err := FromMargo(root); err != nil {
			t.Fatal(err)
		}
		assertContent(t, root, ".bascule/users.json", "comptes")
		assertContent(t, root, "bascule.defaults.toml", "schema")
		assertAbsent(t, root, ".margo")
		assertAbsent(t, root, "margo.defaults.toml")
	}

	info, err := os.Stat(filepath.Join(root, ".bascule", "users.json"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("permissions de users.json = %o, attendu 0600", info.Mode().Perm())
	}
}

func TestFromMargo_NewSiteUntouched(t *testing.T) {
	root := t.TempDir()
	if err := FromMargo(root); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("aucun fichier ne devrait être créé, trouvé %v", entries)
	}
}

func TestFromMargo_FillsExistingDir(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".margo/users.json", "comptes")
	if err := os.Mkdir(filepath.Join(root, ".bascule"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := FromMargo(root); err != nil {
		t.Fatal(err)
	}
	assertContent(t, root, ".bascule/users.json", "comptes")
	assertAbsent(t, root, ".margo")
}

func TestFromMargo_NeverOverwrites(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".margo/users.json", "anciens")
	write(t, root, ".bascule/users.json", "nouveaux")
	if err := FromMargo(root); err != nil {
		t.Fatal(err)
	}
	assertContent(t, root, ".bascule/users.json", "nouveaux")
	assertContent(t, root, ".margo/users.json", "anciens")
}

func TestFromMargo_ReportsFailure(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".margo/users.json", "comptes")
	write(t, root, ".bascule", "un fichier, pas un dossier")
	if err := FromMargo(root); err == nil {
		t.Fatal("une migration impossible doit renvoyer une erreur")
	}
	assertContent(t, root, ".margo/users.json", "comptes")
}
