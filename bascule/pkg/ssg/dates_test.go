package ssg

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// The toml package takes the time zone of the computer when the program starts.
func TestDatesSurviveInAnyTimeZone(t *testing.T) {
	for _, zone := range []string{"UTC", "Asia/Tokyo", "America/New_York"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestDatesWithoutTimeZone$")
		cmd.Env = append(os.Environ(), "TZ="+zone)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%s : %v\n%s", zone, err, out)
		}
	}
}

func TestDatesWithoutTimeZone(t *testing.T) {
	const file = "+++\ndate = 2026-04-02\nhour = 01:30:00\nmoments = [2026-04-02T01:00:00, 2026-03-01T10:00:00Z]\nupdated = 2026-03-01T10:00:00+05:00\n\n[extra]\n  day = 2026-01-01\n+++\n"
	fm, _, err := ParseFrontMatter(file)
	if err != nil {
		t.Fatal(err)
	}
	got, err := SerializeFrontMatter(fm, "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(got) != strings.TrimSpace(file) {
		t.Errorf("dates modifiées :\n%s\nattendu :\n%s", got, file)
	}
}
