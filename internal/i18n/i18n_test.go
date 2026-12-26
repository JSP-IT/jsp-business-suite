package i18n

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JSP-IT/jsp-business-suite/internal/modules"
)

func TestBothLanguagesHaveTheSameKeys(t *testing.T) {
	en, fi := Keys("en"), Keys("fi")
	slices.Sort(en)
	slices.Sort(fi)
	if !slices.Equal(en, fi) {
		t.Errorf("keys differ:\nen %v\nfi %v", en, fi)
	}
	for _, k := range en {
		if strings.TrimSpace(T("fi", k)) == "" || strings.TrimSpace(T("en", k)) == "" {
			t.Errorf("empty text for %s", k)
		}
	}
}

// Every key used in a template or in Go code exists.
func TestUsedKeysExist(t *testing.T) {
	used := regexp.MustCompile(`"((?:suite|nav|welcome|home|summary|tone|error|desc|feed|customize|demo|calendar|transfer|appset|setup|notify|message|api|download|apps)\.[a-z_.-]+)"`)
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(filepath.Join(root, "internal"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !(strings.HasSuffix(path, ".go") || strings.HasSuffix(path, ".html")) ||
			strings.HasSuffix(path, "i18n.go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range used.FindAllStringSubmatch(string(b), -1) {
			if strings.HasSuffix(m[1], ".html") {
				continue // a template file name, not a key
			}
			if strings.HasSuffix(m[1], ".") || strings.HasSuffix(m[1], "_") {
				continue // the start of a key that a template completes, as in (print "message.severity." .Severity)
			}
			if T("en", m[1]) == m[1] {
				t.Errorf("%s uses unknown key %s", path, m[1])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// The keys that templates complete from a value exist for every value.
func TestCompletedKeysExist(t *testing.T) {
	for _, k := range []string{"message.severity.info", "message.severity.warning", "message.state_active", "message.state_upcoming",
		"message.state_ended", "notify.severity.warning", "notify.severity.danger"} {
		if T("en", k) == k {
			t.Errorf("no key %s", k)
		}
	}
	// The download page: each system, processor and package format.
	for _, k := range []string{"windows", "macos", "linux", "android", "ios"} {
		if T("en", "download.os."+k) == "download.os."+k {
			t.Errorf("no key download.os.%s", k)
		}
	}
	for _, k := range []string{"x64", "arm64", "universal", "mac_x64", "mac_arm64"} {
		if T("en", "download.arch."+k) == "download.arch."+k {
			t.Errorf("no key download.arch.%s", k)
		}
	}
	for _, k := range []string{"msi", "msix", "exe", "zip", "dmg", "pkg", "deb", "rpm", "appimage", "tar.gz", "apk"} {
		if T("en", "download.format."+k) == "download.format."+k {
			t.Errorf("no key download.format.%s", k)
		}
	}
}

// Every module's tile has a description in both languages.
func TestEveryModuleHasADescription(t *testing.T) {
	for _, m := range modules.All {
		for _, lang := range Languages {
			if T(lang, "desc."+m.ID) == "desc."+m.ID {
				t.Errorf("%s: no %s description", m.ID, lang)
			}
		}
	}
}

func TestFromAcceptLanguage(t *testing.T) {
	cases := map[string]string{"": "fi", "en-GB,en;q=0.9": "en", "sv-FI, fi;q=0.8": "fi", "de": "fi", "EN": "en"}
	for h, want := range cases {
		if got := FromAcceptLanguage(h, "fi"); got != want {
			t.Errorf("%q: %q, want %q", h, got, want)
		}
	}
	if T("fi", "home.greeting", "Anna") != "Hei, Anna" || T("xx", "nav.signout") != "Sign out" || T("en", "no.such") != "no.such" {
		t.Error("T")
	}
}

func TestDateAndClock(t *testing.T) {
	d := time.Date(2026, 12, 7, 9, 5, 0, 0, time.UTC)
	if got := Date("fi", d); got != "maanantai 7.12." {
		t.Errorf("fi date %q", got)
	}
	if got := Date("en", d); got != "Monday 7 December" {
		t.Errorf("en date %q", got)
	}
	if Clock("fi", d) != "9.05" || Clock("en", d) != "09:05" {
		t.Errorf("clock %q %q", Clock("fi", d), Clock("en", d))
	}
	if DateTime("fi", d) != "7.12.2026 klo 9.05" || DateTime("en", d) != "7 December 2026 at 09:05" {
		t.Errorf("date and time %q %q", DateTime("fi", d), DateTime("en", d))
	}
	if Day("fi", d) != "7.12.2026" || Day("en", d) != "7 December 2026" {
		t.Errorf("day %q %q", Day("fi", d), Day("en", d))
	}
}
