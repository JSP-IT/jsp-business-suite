// Package envinit writes a new .env file for the suite's Compose setup, with fresh random secrets.
package envinit

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/JSP-IT/jsp-business-suite/internal/modules"
)

// Options are the choices of the person setting up the suite.
type Options struct {
	Domain       string // base domain, e.g. localhost or apps.example.com
	Port         int    // public port of the reverse proxy
	HTTPS        bool
	AdminEmail   string
	Language     string
	Organization string
	TimeZone     string // IANA time zone that defines "today" on the dashboard
	Version      string // image tag of the suite's own images
}

var domainPattern = regexp.MustCompile(`^(?i)[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)*$`)

// Defaults fills in what the options leave open.
func (o *Options) Defaults() {
	o.Domain = strings.ToLower(strings.TrimSpace(o.Domain))
	if o.Domain == "" {
		o.Domain = "localhost"
	}
	if o.Port == 0 {
		if o.HTTPS {
			o.Port = 443
		} else {
			o.Port = 8480
		}
	}
	if o.Language == "" {
		o.Language = "fi"
	}
	if o.TimeZone == "" {
		o.TimeZone = "Europe/Helsinki"
	}
	if o.AdminEmail == "" && o.Domain == "localhost" {
		o.AdminEmail = "admin@example.com"
	}
}

// Check validates the options.
func (o Options) Check() error {
	var errs []error
	if !domainPattern.MatchString(o.Domain) || len(o.Domain) > 200 {
		errs = append(errs, fmt.Errorf("domain %q is not a valid host name", o.Domain))
	}
	if o.Port < 1 || o.Port > 65535 {
		errs = append(errs, fmt.Errorf("port %d is out of range", o.Port))
	}
	if a, err := mail.ParseAddress(o.AdminEmail); err != nil || a.Address != o.AdminEmail {
		errs = append(errs, fmt.Errorf("admin email %q is not a plain email address", o.AdminEmail))
	}
	if o.Language != "fi" && o.Language != "en" {
		errs = append(errs, fmt.Errorf("language must be fi or en, not %q", o.Language))
	}
	if _, err := time.LoadLocation(o.TimeZone); err != nil || o.TimeZone == "Local" || o.TimeZone == "" {
		errs = append(errs, fmt.Errorf("time zone %q is not a time zone name such as Europe/Helsinki", o.TimeZone))
	}
	if strings.ContainsAny(o.Organization, "\r\n\"$`\\") {
		errs = append(errs, errors.New("organization name must not contain line breaks, quotes, $, ` or \\"))
	}
	return errors.Join(errs...)
}

// URL is the public base URL of a host under the domain ("" for the dashboard itself).
func (o Options) URL(sub string) string {
	scheme, defPort := "http", 80
	if o.HTTPS {
		scheme, defPort = "https", 443
	}
	host := o.Domain
	if sub != "" {
		host = sub + "." + o.Domain
	}
	if o.Port != defPort {
		host = fmt.Sprintf("%s:%d", host, o.Port)
	}
	return scheme + "://" + host
}

// Secret returns a random secret with 32 bytes of entropy, safe in .env files and URLs.
// It never starts with "-", so command-line tools do not read it as an option.
func Secret() (string, error) {
	b := make([]byte, 32)
	for {
		if _, err := rand.Read(b); err != nil {
			return "", err
		}
		if s := base64.RawURLEncoding.EncodeToString(b); s[0] != '-' {
			return s, nil
		}
	}
}

// Write writes the .env file.
func Write(w io.Writer, o Options, now time.Time) error {
	o.Defaults()
	if err := o.Check(); err != nil {
		return err
	}
	var b strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	secret := func(name string) error {
		s, err := Secret()
		if err != nil {
			return err
		}
		line("%s=%s", name, s)
		return nil
	}
	line("# Business Suite settings, written by `suite-portal init` on %s.", now.UTC().Format("2006-01-02"))
	line("# This file holds secrets: keep it private and out of version control.")
	line("")
	line("# Where the suite is served")
	line("SUITE_DOMAIN=%s", o.Domain)
	line("SUITE_PORT=%d", o.Port)
	if o.Domain == "localhost" {
		line("# Only this computer can reach the suite. Use 0.0.0.0 to serve other computers too.")
		line("SUITE_BIND=127.0.0.1")
	} else {
		line("SUITE_BIND=0.0.0.0")
	}
	line("# true when the addresses below are https: the apps then use secure cookies.")
	line("SUITE_HTTPS=%t", o.HTTPS)
	line("SUITE_LANGUAGE=%s", o.Language)
	line("SUITE_ORGANIZATION=\"%s\"", o.Organization)
	line("# Defines \"today\" on the dashboard")
	line("SUITE_TIME_ZONE=%s", o.TimeZone)
	if o.Version != "" {
		line("SUITE_VERSION=%s", o.Version)
	}
	line("")
	line("# Public addresses (derived from the settings above)")
	line("PORTAL_URL=%s", o.URL(""))
	line("AUTH_URL=%s", o.URL("auth"))
	line("OIDC_ISSUER=%s/realms/jsp-suite", o.URL("auth"))
	for _, m := range modules.All {
		if m.Kind != modules.Download {
			line("%s_URL=%s", m.EnvPrefix(), o.URL(m.ID))
		}
	}
	line("")
	line("# First suite administrator. The password is temporary: Keycloak asks for a new one at the first sign-in.")
	line("SUITE_ADMIN_EMAIL=%s", o.AdminEmail)
	if err := secret("SUITE_ADMIN_PASSWORD"); err != nil {
		return err
	}
	line("")
	line("# Keycloak's own administrator (master realm) and its database")
	line("KEYCLOAK_ADMIN_USER=kcadmin")
	for _, name := range []string{"KEYCLOAK_ADMIN_PASSWORD", "KEYCLOAK_DB_PASSWORD"} {
		if err := secret(name); err != nil {
			return err
		}
	}
	line("")
	line("# Databases of Staff Manager and Project Management")
	for _, name := range []string{"STAFF_DB_PASSWORD", "PROJECTS_DB_PASSWORD"} {
		if err := secret(name); err != nil {
			return err
		}
	}
	line("")
	line("# Client secrets shared by Keycloak and each app")
	if err := secret("PORTAL_CLIENT_SECRET"); err != nil {
		return err
	}
	for _, m := range modules.All {
		if m.Kind == modules.Server {
			if err := secret(m.EnvPrefix() + "_CLIENT_SECRET"); err != nil {
				return err
			}
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// Update reads an existing .env file and writes only the settings it lacks, such as the client secret of an app
// that joined the suite in a later release. Addresses are derived from the file's own SUITE_* settings, and secrets
// are fresh. It returns how many settings it wrote; with none missing it writes nothing.
func Update(r io.Reader, w io.Writer, now time.Time) (int, error) {
	have, err := readEnv(r)
	if err != nil {
		return 0, err
	}
	if have["SUITE_DOMAIN"] == "" || have["SUITE_PORT"] == "" {
		return 0, errors.New("the input is not a suite .env file: SUITE_DOMAIN and SUITE_PORT are missing")
	}
	o := Options{
		Domain:       have["SUITE_DOMAIN"],
		HTTPS:        have["SUITE_HTTPS"] == "true",
		AdminEmail:   have["SUITE_ADMIN_EMAIL"],
		Language:     have["SUITE_LANGUAGE"],
		Organization: have["SUITE_ORGANIZATION"],
		TimeZone:     have["SUITE_TIME_ZONE"],
		Version:      have["SUITE_VERSION"],
	}
	if _, err := fmt.Sscanf(have["SUITE_PORT"], "%d", &o.Port); err != nil {
		return 0, fmt.Errorf("SUITE_PORT %q is not a number", have["SUITE_PORT"])
	}
	var full strings.Builder
	if err := Write(&full, o, now); err != nil {
		return 0, err
	}
	var missing []string
	for line := range strings.SplitSeq(full.String(), "\n") {
		if k, _, ok := strings.Cut(line, "="); ok && !strings.HasPrefix(line, "#") {
			if _, found := have[k]; !found {
				missing = append(missing, line)
			}
		}
	}
	if len(missing) == 0 {
		return 0, nil
	}
	_, err = fmt.Fprintf(w, "\n# Added by `suite-portal env-update` on %s.\n%s\n", now.UTC().Format("2006-01-02"),
		strings.Join(missing, "\n"))
	return len(missing), err
}

// readEnv reads the settings of a .env file. Comments and blank lines are skipped; quotes around values are removed.
func readEnv(r io.Reader) (map[string]string, error) {
	b, err := io.ReadAll(io.LimitReader(r, 1<<20))
	if err != nil {
		return nil, err
	}
	s := strings.TrimPrefix(string(b), "\ufeff")
	if strings.Contains(s, "\x00") {
		return nil, errors.New("the input is not text; on Windows PowerShell 5, write .env with cmd /c (see the README)")
	}
	m := map[string]string{}
	for line := range strings.SplitSeq(s, "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
			v = v[1 : len(v)-1]
		}
		m[strings.TrimSpace(k)] = v
	}
	return m, nil
}
