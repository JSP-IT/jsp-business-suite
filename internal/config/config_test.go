package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) Getenv { return func(k string) string { return m[k] } }

func base() map[string]string {
	return map[string]string{
		"PORTAL_URL":             "https://apps.example.com/",
		"OIDC_ISSUER":            "https://auth.apps.example.com/realms/jsp-suite/",
		"OIDC_CLIENT_SECRET":     " secret ",
		"CONTRACTS_URL":          "https://contracts.apps.example.com",
		"DOCUMENTS_URL":          "https://documents.apps.example.com",
		"DOCUMENTS_INTERNAL_URL": "http://documents:8080/",
		"CALENDAR_URL":           "https://calendar.apps.example.com",
	}
}

func TestLoad(t *testing.T) {
	c, err := Load(env(base()))
	if err != nil {
		t.Fatal(err)
	}
	if c.PublicURL != "https://apps.example.com" || c.Issuer != "https://auth.apps.example.com/realms/jsp-suite" ||
		c.ClientID != "suite-portal" || c.ClientSecret != "secret" || !c.CookieSecure || c.Language != "fi" ||
		c.Port != 8080 || !c.Downloads || !c.ReleaseCheck || c.SessionIdle != 8*time.Hour || c.SummaryTTL != 30*time.Second {
		t.Errorf("config: %+v", c)
	}
	if len(c.Modules) != 3 {
		t.Fatalf("modules: %+v", c.Modules)
	}
	d, ok := c.Module("documents")
	if !ok || d.URL != "https://documents.apps.example.com" || d.InternalURL != "http://documents:8080" || d.Repo != "document-expiry-tracker" {
		t.Errorf("documents: %+v", d)
	}
	if ct, _ := c.Module("contracts"); ct.InternalURL != ct.URL {
		t.Errorf("internal URL should default to the public one: %+v", ct)
	}
	if _, ok := c.Module("quotes"); ok {
		t.Error("a module without a URL is enabled")
	}
	if c.DatabasePath != "/data/portal.db" || c.TimeZone.String() != "Europe/Helsinki" {
		t.Errorf("database %q, zone %v", c.DatabasePath, c.TimeZone)
	}
	m := base()
	m["SUITE_TIME_ZONE"] = "America/New_York"
	if c, err := Load(env(m)); err != nil || c.TimeZone.String() != "America/New_York" {
		t.Errorf("zone %v, %v", c.TimeZone, err)
	}
}

func TestNewAppsOf060(t *testing.T) {
	m := base()
	m["EQUIPMENT_URL"] = "https://equipment.apps.example.com"
	m["EQUIPMENT_INTERNAL_URL"] = "http://equipment:8080"
	m["HANDOVERS_URL"] = "https://handovers.apps.example.com"
	m["CASHFLOW_URL"] = "https://cashflow.apps.example.com/"
	m["CASHFLOW_INTERNAL_URL"] = "http://cashflow:8080"
	m["EXPENSES_URL"] = "https://expenses.apps.example.com" // a download is never served by the suite
	c, err := Load(env(m))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Modules) != 6 {
		t.Fatalf("modules: %+v", c.Modules)
	}
	if eq, ok := c.Module("equipment"); !ok || !eq.IsServer() || eq.Repo != "equipment-checkout" || eq.InternalURL != "http://equipment:8080" {
		t.Errorf("equipment: %+v", eq)
	}
	if hl, ok := c.Module("handovers"); !ok || !hl.IsServer() || hl.Repo != "handover-log" || hl.InternalURL != hl.URL {
		t.Errorf("handovers: %+v", hl)
	}
	// Since 0.8.0 Cashflow Planner is a server app (its server mode), like the others.
	if cf, ok := c.Module("cashflow"); !ok || !cf.IsServer() || cf.Repo != "cashflow-planner" || cf.URL != "https://cashflow.apps.example.com" ||
		cf.InternalURL != "http://cashflow:8080" {
		t.Errorf("cashflow: %+v", cf)
	}
	if _, ok := c.Module("expenses"); ok {
		t.Error("a download is enabled")
	}
}

func TestLoadErrors(t *testing.T) {
	cases := map[string]func(m map[string]string){
		"OIDC_ISSUER is required": func(m map[string]string) { delete(m, "OIDC_ISSUER") },
		"PORTAL_URL":              func(m map[string]string) { m["PORTAL_URL"] = "apps.example.com" },
		"OIDC_CLIENT_SECRET":      func(m map[string]string) { delete(m, "OIDC_CLIENT_SECRET") },
		"SUITE_LANGUAGE":          func(m map[string]string) { m["SUITE_LANGUAGE"] = "sv" },
		"PORT":                    func(m map[string]string) { m["PORT"] = "70000" },
		"COOKIE_SECURE":           func(m map[string]string) { m["COOKIE_SECURE"] = "maybe" },
		"CONTRACTS_URL":           func(m map[string]string) { m["CONTRACTS_URL"] = "https://x.example.com/?q=1" },
		"DOCUMENTS_INTERNAL_URL":  func(m map[string]string) { m["DOCUMENTS_INTERNAL_URL"] = "ftp://documents" },
		"SESSION_IDLE_HOURS":      func(m map[string]string) { m["SESSION_IDLE_HOURS"] = "0" },
		"SUITE_TIME_ZONE":         func(m map[string]string) { m["SUITE_TIME_ZONE"] = "Mars/Olympus" },
		"SUITE_RELEASE_CHECK":     func(m map[string]string) { m["SUITE_RELEASE_CHECK"] = "sometimes" },
		"OIDC_CLIENT_SECRET_FILE": func(m map[string]string) { m["OIDC_CLIENT_SECRET_FILE"] = filepath.Join(t.TempDir(), "missing") },
	}
	for want, mod := range cases {
		m := base()
		mod(m)
		if _, err := Load(env(m)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error %v", want, err)
		}
	}
}

func TestSecretFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(path, []byte("from-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m := base()
	m["OIDC_CLIENT_SECRET_FILE"] = path
	m["COOKIE_SECURE"] = "false"
	m["SUITE_LANGUAGE"] = "EN"
	m["SUITE_RELEASE_CHECK"] = "false"
	c, err := Load(env(m))
	if err != nil {
		t.Fatal(err)
	}
	if c.ClientSecret != "from-file" || c.CookieSecure || c.Language != "en" || c.ReleaseCheck {
		t.Errorf("config: %+v", c)
	}
}

func TestSignInURL(t *testing.T) {
	e := Enabled{URL: "https://contracts.apps.example.com"}
	for target, want := range map[string]string{
		"https://contracts.apps.example.com":                  "/auth/oidc/login?next=%2F",
		"https://contracts.apps.example.com/":                 "/auth/oidc/login?next=%2F",
		"https://contracts.apps.example.com/contracts?due=30": "/auth/oidc/login?next=%2Fcontracts%3Fdue%3D30",
		"https://contracts.apps.example.com.evil.example/x":   "/auth/oidc/login?next=%2F",
		"https://other.apps.example.com/contracts":            "/auth/oidc/login?next=%2F",
		"": "/auth/oidc/login?next=%2F",
	} {
		if got := e.SignInURL(target, ""); got != e.URL+want {
			t.Errorf("SignInURL(%q) = %q", target, got)
		}
		if got := e.SignInURL(target, "fi"); got != e.URL+want+"&lang=fi" {
			t.Errorf("SignInURL(%q) in Finnish = %q", target, got)
		}
	}
}
