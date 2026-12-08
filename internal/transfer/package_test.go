package transfer

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"os"
	"regexp"
	"testing"
	"time"

	"filippo.io/age"
)

func TestMain(m *testing.M) {
	// Fast scrypt in tests; the format is the same.
	WorkFactor = 10
	os.Exit(m.Run())
}

func samplePackage() *Package {
	return &Package{
		Format: Format, FormatVersion: FormatVersion, ExportID: NewExportID(),
		ExportedAt: time.Date(2026, 12, 8, 10, 15, 0, 0, time.UTC), SuiteVersion: "0.5.0",
		Source:   Source{PortalURL: "https://old.example", Apps: map[string]string{"contract-reminder": "https://contracts.old.example"}},
		Keycloak: Keycloak{Realm: "jsp-suite", Users: []User{{Username: "maija@example.com", Email: "maija@example.com", Enabled: true}}},
		Portal:   Portal{Layouts: []Layout{{Email: "maija@example.com", Layout: json.RawMessage(`{"hidden":["quotes"]}`)}}},
		Apps:     map[string]json.RawMessage{"contract-reminder": json.RawMessage(`{"contract":1,"app":"contract-reminder","data":{"x":"ä"}}`)},
		Counts:   map[string]map[string]int{"contract-reminder": {"contracts": 3}},
	}
}

func TestSealAndOpen(t *testing.T) {
	p := samplePackage()
	var buf bytes.Buffer
	if err := Seal(&buf, "correct horse battery", p); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(buf.Bytes(), []byte("maija")) {
		t.Fatal("the file is not encrypted")
	}
	got, err := Open(bytes.NewReader(buf.Bytes()), "correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	want, _ := json.Marshal(p)
	have, _ := json.Marshal(got)
	if !bytes.Equal(want, have) {
		t.Errorf("round trip:\n%s\n%s", want, have)
	}

	// Without the suite: age, then gunzip, then plain JSON.
	id, _ := age.NewScryptIdentity("correct horse battery")
	plain, err := age.Decrypt(bytes.NewReader(buf.Bytes()), id)
	if err != nil {
		t.Fatal(err)
	}
	zr, err := gzip.NewReader(plain)
	if err != nil {
		t.Fatal(err)
	}
	doc, _ := io.ReadAll(zr)
	var m map[string]any
	if err := json.Unmarshal(doc, &m); err != nil || m["format"] != Format {
		t.Errorf("plain document: %v %v", m["format"], err)
	}

	if _, err := Open(bytes.NewReader(buf.Bytes()), "wrong horse battery"); !errors.Is(err, ErrPassphrase) {
		t.Errorf("wrong passphrase: %v", err)
	}
	if _, err := Open(bytes.NewReader(buf.Bytes()), ""); !errors.Is(err, ErrPassphrase) {
		t.Errorf("empty passphrase: %v", err)
	}
	if _, err := Open(bytes.NewReader([]byte("PK\x03\x04 not an age file")), "correct horse battery"); !errors.Is(err, ErrNotExport) {
		t.Errorf("not age: %v", err)
	}
}

// seal encrypts arbitrary content the way Seal does.
func seal(t *testing.T, pass string, content []byte, gz bool) []byte {
	t.Helper()
	r, _ := age.NewScryptRecipient(pass)
	r.SetWorkFactor(WorkFactor)
	var buf bytes.Buffer
	w, _ := age.Encrypt(&buf, r)
	if gz {
		zw := gzip.NewWriter(w)
		zw.Write(content)
		zw.Close()
	} else {
		w.Write(content)
	}
	w.Close()
	return buf.Bytes()
}

func TestOpenRefusesOtherFiles(t *testing.T) {
	const pass = "correct horse battery"
	cases := map[string]struct {
		content []byte
		gz      bool
		want    error
	}{
		"not gzip":       {[]byte(`{"format":"jsp-it-business-suite-export"}`), false, ErrNotExport},
		"not JSON":       {[]byte("hello"), true, ErrNotExport},
		"other format":   {[]byte(`{"format":"something-else","formatVersion":1,"exportId":"x"}`), true, ErrNotExport},
		"newer format":   {[]byte(`{"format":"jsp-it-business-suite-export","formatVersion":2,"exportId":"x"}`), true, ErrNewer},
		"no export id":   {[]byte(`{"format":"jsp-it-business-suite-export","formatVersion":1}`), true, ErrNotExport},
		"app not object": {[]byte(`{"format":"jsp-it-business-suite-export","formatVersion":1,"exportId":"x","apps":{"a":null}}`), true, ErrNotExport},
	}
	for name, c := range cases {
		if _, err := Open(bytes.NewReader(seal(t, pass, c.content, c.gz)), pass); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
	// A file encrypted to a key, not a passphrase, is not an export.
	key, _ := age.GenerateX25519Identity()
	var buf bytes.Buffer
	w, _ := age.Encrypt(&buf, key.Recipient())
	w.Write([]byte("x"))
	w.Close()
	if _, err := Open(&buf, pass); !errors.Is(err, ErrNotExport) {
		t.Errorf("key-encrypted: %v", err)
	}
}

func TestPassphraseAndID(t *testing.T) {
	if CheckPassphrase("elevenchars") || !CheckPassphrase("twelve chars") || !CheckPassphrase("ääääääääääää") {
		t.Error("CheckPassphrase")
	}
	id := NewExportID()
	if !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(id) || id == NewExportID() {
		t.Errorf("export id %q", id)
	}
}

func TestNewPassword(t *testing.T) {
	seen := map[string]bool{}
	for range 200 {
		p := NewPassword()
		if !regexp.MustCompile(`^[a-km-np-zA-HJ-NP-Z2-9]{5}(-[a-km-np-zA-HJ-NP-Z2-9]{5}){3}$`).MatchString(p) {
			t.Fatalf("password %q", p)
		}
		if seen[p] {
			t.Fatalf("repeated password %q", p)
		}
		seen[p] = true
	}
}
