package envinit

import (
	"bufio"
	"strings"
	"testing"
	"time"

	"github.com/JSP-IT/jsp-business-suite/internal/config"
)

func parse(t *testing.T, s string) map[string]string {
	t.Helper()
	m := map[string]string{}
	sc := bufio.NewScanner(strings.NewReader(s))
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			t.Fatalf("bad line %q", line)
		}
		if _, dup := m[k]; dup {
			t.Fatalf("duplicate %s", k)
		}
		m[k] = strings.Trim(v, `"`)
	}
	return m
}

func TestSecretNeverStartsWithDash(t *testing.T) {
	// About one random secret in 64 would start with "-" without the guard.
	for range 2000 {
		s, err := Secret()
		if err != nil {
			t.Fatal(err)
		}
		if len(s) != 43 || strings.HasPrefix(s, "-") {
			t.Fatalf("bad secret %q", s)
		}
	}
}

func TestLocalDefaults(t *testing.T) {
	var b strings.Builder
	if err := Write(&b, Options{}, time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	m := parse(t, b.String())
	want := map[string]string{
		"SUITE_DOMAIN": "localhost", "SUITE_PORT": "8480", "SUITE_BIND": "127.0.0.1", "SUITE_LANGUAGE": "fi", "SUITE_HTTPS": "false",
		"PORTAL_URL": "http://localhost:8480", "AUTH_URL": "http://auth.localhost:8480",
		"OIDC_ISSUER":   "http://auth.localhost:8480/realms/jsp-suite",
		"CONTRACTS_URL": "http://contracts.localhost:8480", "PRICELISTS_URL": "http://pricelists.localhost:8480",
		"SUITE_ADMIN_EMAIL": "admin@example.com", "SUITE_TIME_ZONE": "Europe/Helsinki",
	}
	for k, v := range want {
		if m[k] != v {
			t.Errorf("%s = %q, want %q", k, m[k], v)
		}
	}
	secrets := []string{"SUITE_ADMIN_PASSWORD", "KEYCLOAK_ADMIN_PASSWORD", "KEYCLOAK_DB_PASSWORD", "PORTAL_CLIENT_SECRET",
		"CHECKLISTS_CLIENT_SECRET", "MEETINGS_CLIENT_SECRET", "BOOKING_CLIENT_SECRET", "CONTRACTS_CLIENT_SECRET",
		"DOCUMENTS_CLIENT_SECRET", "ONBOARDING_CLIENT_SECRET", "QUOTES_CLIENT_SECRET"}
	seen := map[string]bool{}
	for _, k := range secrets {
		if len(m[k]) < 40 || seen[m[k]] {
			t.Errorf("%s is missing, short or repeated", k)
		}
		seen[m[k]] = true
	}
	if _, ok := m["EXPENSES_URL"]; ok {
		t.Error("download modules get no URL")
	}

	// The portal's own settings load from the generated file.
	m["OIDC_CLIENT_SECRET"] = m["PORTAL_CLIENT_SECRET"]
	c, err := config.Load(func(k string) string { return m[k] })
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Modules) != 9 {
		t.Errorf("modules from the generated file: %d", len(c.Modules))
	}
}

func TestHTTPS(t *testing.T) {
	var b strings.Builder
	o := Options{Domain: "Apps.Example.com", HTTPS: true, AdminEmail: "it@example.com", Language: "en", Organization: "Example Oy"}
	if err := Write(&b, o, time.Now()); err != nil {
		t.Fatal(err)
	}
	m := parse(t, b.String())
	if m["PORTAL_URL"] != "https://apps.example.com" || m["AUTH_URL"] != "https://auth.apps.example.com" ||
		m["SUITE_PORT"] != "443" || m["SUITE_BIND"] != "0.0.0.0" || m["SUITE_HTTPS"] != "true" || m["SUITE_ORGANIZATION"] != "Example Oy" {
		t.Errorf("https settings: %v", m)
	}
	o = Options{Domain: "apps.example.com", HTTPS: true, Port: 8443, AdminEmail: "it@example.com"}
	if got := (&o).URL("auth"); got != "https://auth.apps.example.com:8443" {
		t.Errorf("URL with a port: %q", got)
	}
}

func TestInvalidOptions(t *testing.T) {
	bad := []Options{
		{Domain: "exa mple.com", AdminEmail: "a@example.com"},
		{Domain: "example.com"}, // no admin email outside localhost
		{Domain: "example.com", AdminEmail: "Admin <a@example.com>"},
		{Domain: "example.com", AdminEmail: "a@example.com", Port: 70000},
		{Domain: "example.com", AdminEmail: "a@example.com", Language: "sv"},
		{Domain: "example.com", AdminEmail: "a@example.com", Organization: "Bad\"Name"},
		{Domain: "example.com", AdminEmail: "a@example.com", TimeZone: "Mars/Olympus"},
	}
	for _, o := range bad {
		var b strings.Builder
		if err := Write(&b, o, time.Now()); err == nil {
			t.Errorf("accepted %+v", o)
		}
		if b.Len() != 0 {
			t.Errorf("wrote output for %+v", o)
		}
	}
}
