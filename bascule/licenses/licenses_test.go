package licenses

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestThirdPartyListsEveryModule(t *testing.T) {
	list := exec.Command("go", "list", "-deps", "-f", "{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}{{end}}{{end}}", "bascule/cmd/bascule")
	out, err := list.Output()
	if err != nil {
		t.Fatal(err)
	}
	modules := strings.Fields(strings.ReplaceAll(strings.TrimSpace(string(out)), " ", "@"))
	if len(modules) == 0 {
		t.Fatal("no module")
	}
	for _, module := range modules {
		if !strings.Contains(ThirdParty, "\n"+strings.ReplaceAll(module, "@", " ")+"\n") {
			t.Errorf("%s is missing: run tools/licenses.sh", module)
		}
	}
	for _, file := range []string{"../ui/icons.LICENSE.txt", "../ui/static/vendor/prosemirror.LICENSES.txt"} {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(ThirdParty, string(text)) {
			t.Errorf("%s has changed: run tools/licenses.sh", file)
		}
	}
}

func TestLicenseIsTheOneOfTheRepository(t *testing.T) {
	text, err := os.ReadFile("../../LICENSE")
	if err != nil {
		t.Fatal(err)
	}
	if string(text) != AGPL {
		t.Error("AGPL-3.0.txt and LICENSE differ")
	}
}
