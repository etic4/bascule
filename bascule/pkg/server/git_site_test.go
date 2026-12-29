package server

import (
	"os/exec"
	"strings"
	"testing"

	"bascule/pkg/git"
)

func (c *apiClient) git(args ...string) string {
	c.t.Helper()
	out, err := exec.Command("git", append([]string{"-C", c.dir}, args...)...).CombinedOutput()
	if err != nil {
		c.t.Fatalf("git %v : %s", args, out)
	}
	return strings.TrimSpace(string(out))
}

// useGit turns the test site into a git repository.
func (c *apiClient) useGit() {
	c.t.Helper()
	c.git("init")
	c.git("config", "user.name", "Test")
	c.git("config", "user.email", "test@example.com")
	c.git("add", "-A")
	c.git("commit", "-m", "initial")
	c.srv.GitOps = git.NewGitOps(c.dir)
}

// Les commits désignent les fichiers réellement écrits, dont le nom peut
// différer de celui demandé.
func TestMediaCommitsUseSavedName(t *testing.T) {
	c := newAPIClient(t)
	c.useGit()
	check := func(want string) {
		t.Helper()
		if got := c.git("log", "-1", "--format=%s", "--name-only"); got != want {
			t.Errorf("commit = %q, attendu %q", got, want)
		}
	}
	c.upload("ma photo.png", pngBytes(t, 40, 20))
	check("Upload média ma-photo.png par admin\n\nmedias/ma-photo.png")
	c.call("POST", "/api/medias/ma-photo.png/edit", `{"rotate":90,"save_as":"ma copie.png"}`, 200)
	check("Édition média ma-copie.png par admin\n\nmedias/ma-copie.png")
}
