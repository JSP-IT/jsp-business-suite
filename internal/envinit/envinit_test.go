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
		"EQUIPMENT_URL": "http://equipment.localhost:8480", "HANDOVERS_URL": "http://handovers.localhost:8480",
		"CASHFLOW_URL": "http://cashflow.localhost:8480", "STAFF_URL": "http://staff.localhost:8480",
		"TIMESHEET_URL": "http://timesheet.localhost:8480", "CUSTOMERS_URL": "http://customers.localhost:8480",
		"PROJECTS_URL": "http://projects.localhost:8480", "INVOICES_URL": "http://invoices.localhost:8480",
		"SUITE_ADMIN_EMAIL": "admin@example.com", "SUITE_TIME_ZONE": "Europe/Helsinki",
	}
	for k, v := range want {
		if m[k] != v {
			t.Errorf("%s = %q, want %q", k, m[k], v)
		}
	}
	secrets := []string{"SUITE_ADMIN_PASSWORD", "KEYCLOAK_ADMIN_PASSWORD", "KEYCLOAK_DB_PASSWORD", "PORTAL_CLIENT_SECRET",
		"CHECKLISTS_CLIENT_SECRET", "MEETINGS_CLIENT_SECRET", "BOOKING_CLIENT_SECRET", "CONTRACTS_CLIENT_SECRET",
		"DOCUMENTS_CLIENT_SECRET", "ONBOARDING_CLIENT_SECRET", "QUOTES_CLIENT_SECRET", "CALENDAR_CLIENT_SECRET",
		"PRICELISTS_CLIENT_SECRET", "EQUIPMENT_CLIENT_SECRET", "HANDOVERS_CLIENT_SECRET", "CASHFLOW_CLIENT_SECRET",
		"STAFF_CLIENT_SECRET", "STAFF_DB_PASSWORD", "TIMESHEET_CLIENT_SECRET",
		"CUSTOMERS_CLIENT_SECRET", "PROJECTS_CLIENT_SECRET", "PROJECTS_DB_PASSWORD", "INVOICES_CLIENT_SECRET"}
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
	if n := strings.Count(b.String(), "_CLIENT_SECRET="); n != 18 {
		t.Errorf("%d client secrets, want the dashboard's and 17 server apps'", n)
	}

	// The portal's own settings load from the generated file.
	m["OIDC_CLIENT_SECRET"] = m["PORTAL_CLIENT_SECRET"]
	c, err := config.Load(func(k string) string { return m[k] })
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Modules) != 17 {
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

func TestUpdate(t *testing.T) {
	day := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	var full strings.Builder
	if err := Write(&full, Options{Domain: "apps.example.com", HTTPS: true, AdminEmail: "it@example.com", Organization: "Example Oy"}, day); err != nil {
		t.Fatal(err)
	}
	// A file from an earlier release: no time zone and no secrets for the apps that joined later.
	var old []string
	for line := range strings.SplitSeq(full.String(), "\n") {
		if !strings.HasPrefix(line, "SUITE_TIME_ZONE=") && !strings.HasPrefix(line, "CALENDAR_CLIENT_SECRET=") &&
			!strings.HasPrefix(line, "PRICELISTS_CLIENT_SECRET=") {
			old = append(old, line)
		}
	}
	oldFile := strings.Join(old, "\n")
	var add strings.Builder
	// Edited on Windows: a byte order mark and CRLF line ends.
	n, err := Update(strings.NewReader("\ufeff"+strings.ReplaceAll(oldFile, "\n", "\r\n")), &add, day)
	if err != nil {
		t.Fatal(err)
	}
	m := parse(t, add.String())
	if n != 3 || len(m) != 3 || m["SUITE_TIME_ZONE"] != "Europe/Helsinki" || len(m["CALENDAR_CLIENT_SECRET"]) != 43 ||
		len(m["PRICELISTS_CLIENT_SECRET"]) != 43 || m["CALENDAR_CLIENT_SECRET"] == m["PRICELISTS_CLIENT_SECRET"] {
		t.Fatalf("added %d: %q", n, add.String())
	}
	// Appending the output completes the file; the secrets already there are kept.
	merged := parse(t, oldFile+add.String())
	if want := parse(t, full.String()); merged["QUOTES_CLIENT_SECRET"] != want["QUOTES_CLIENT_SECRET"] || len(merged) != len(want) {
		t.Errorf("merged file has %d settings, want %d", len(merged), len(want))
	}
	add.Reset()
	if n, err := Update(strings.NewReader(full.String()), &add, day); err != nil || n != 0 || add.Len() != 0 {
		t.Errorf("complete file: %d %v %q", n, err, add.String())
	}
	// A file from 0.5: the apps of 0.6.0 get their addresses, and the server apps their client secrets.
	old = old[:0]
	for line := range strings.SplitSeq(full.String(), "\n") {
		if !strings.HasPrefix(line, "EQUIPMENT_") && !strings.HasPrefix(line, "HANDOVERS_") && !strings.HasPrefix(line, "CASHFLOW_") {
			old = append(old, line)
		}
	}
	add.Reset()
	n, err = Update(strings.NewReader(strings.Join(old, "\n")), &add, day)
	if err != nil {
		t.Fatal(err)
	}
	m = parse(t, add.String())
	if n != 6 || len(m) != 6 || m["EQUIPMENT_URL"] != "https://equipment.apps.example.com" ||
		m["HANDOVERS_URL"] != "https://handovers.apps.example.com" || m["CASHFLOW_URL"] != "https://cashflow.apps.example.com" ||
		len(m["EQUIPMENT_CLIENT_SECRET"]) != 43 || len(m["HANDOVERS_CLIENT_SECRET"]) != 43 ||
		m["EQUIPMENT_CLIENT_SECRET"] == m["HANDOVERS_CLIENT_SECRET"] || len(m["CASHFLOW_CLIENT_SECRET"]) != 43 {
		t.Fatalf("added to a 0.5 file %d: %q", n, add.String())
	}
	// A file from 0.6 or 0.7, when Cashflow Planner was a browser app: only its client secret is added.
	old = old[:0]
	for line := range strings.SplitSeq(full.String(), "\n") {
		if !strings.HasPrefix(line, "CASHFLOW_CLIENT_SECRET=") {
			old = append(old, line)
		}
	}
	add.Reset()
	n, err = Update(strings.NewReader(strings.Join(old, "\n")), &add, day)
	if err != nil {
		t.Fatal(err)
	}
	if m = parse(t, add.String()); n != 1 || len(m) != 1 || len(m["CASHFLOW_CLIENT_SECRET"]) != 43 {
		t.Fatalf("added to a 0.7 file %d: %q", n, add.String())
	}
	for _, bad := range []string{"", "FOO=bar\n", "SUITE_DOMAIN=x\nSUITE_PORT=abc\n", "S\x00U\x00"} {
		if _, err := Update(strings.NewReader(bad), &add, day); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}
