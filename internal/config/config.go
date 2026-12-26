// Package config reads the portal's settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/JSP-IT/jsp-business-suite/internal/modules"
)

// Enabled is a module that this installation serves.
type Enabled struct {
	modules.Module
	URL         string // public base URL, without a trailing slash
	InternalURL string // base URL the portal uses for the summary request
}

// In gives the app with its name in lang.
func (e Enabled) In(lang string) Enabled {
	e.Module = e.Module.In(lang)
	return e
}

// SignInURL opens a page of a server app through its single sign-on, so a person who is signed in to the suite
// gets there without the app's own sign-in page. target is a URL in the app; anything else opens the start page. The
// app opens in lang; with "" it asks the dashboard for the person's language.
func (e Enabled) SignInURL(target, lang string) string {
	next := "/"
	if rest, ok := strings.CutPrefix(target, e.URL); ok && strings.HasPrefix(rest, "/") {
		next = rest
	}
	u := e.URL + "/auth/oidc/login?next=" + url.QueryEscape(next)
	if lang != "" {
		u += "&lang=" + url.QueryEscape(lang)
	}
	return u
}

// Config holds every setting.
type Config struct {
	Host         string
	Port         int
	PublicURL    string // the portal's own public base URL, without a trailing slash
	CookieSecure bool
	Language     string // default language: fi or en
	Organization string // optional organization name shown in the header
	Issuer       string
	ClientID     string
	ClientSecret string
	SessionIdle  time.Duration
	SessionMax   time.Duration
	SummaryTTL   time.Duration
	DatabasePath string         // the dashboard's own SQLite database (layouts)
	TimeZone     *time.Location // defines "today" for the feed
	Downloads    bool
	ReleaseCheck bool // the download page reads the apps' latest releases from the GitHub API
	LogLevel     string
	Modules      []Enabled
}

// Getenv reads one setting; tests replace it.
type Getenv func(string) string

// Load reads and checks the settings.
func Load(getenv Getenv) (Config, error) {
	var errs []error
	c := Config{
		Host:         or(getenv("HOST"), "0.0.0.0"),
		Language:     strings.ToLower(or(getenv("SUITE_LANGUAGE"), "fi")),
		Organization: strings.TrimSpace(getenv("SUITE_ORGANIZATION")),
		Issuer:       strings.TrimRight(strings.TrimSpace(getenv("OIDC_ISSUER")), "/"),
		ClientID:     or(getenv("OIDC_CLIENT_ID"), "suite-portal"),
		LogLevel:     strings.ToLower(or(getenv("LOG_LEVEL"), "info")),
		DatabasePath: or(getenv("PORTAL_DATABASE_PATH"), "/data/portal.db"),
	}
	var err error
	if c.Port, err = intSetting(getenv, "PORT", 8080, 1, 65535); err != nil {
		errs = append(errs, err)
	}
	if c.PublicURL, err = baseURL(getenv("PORTAL_URL")); err != nil {
		errs = append(errs, fmt.Errorf("PORTAL_URL: %w", err))
	}
	if c.Issuer == "" {
		errs = append(errs, errors.New("OIDC_ISSUER is required"))
	} else if _, err := baseURL(c.Issuer); err != nil {
		errs = append(errs, fmt.Errorf("OIDC_ISSUER: %w", err))
	}
	if c.ClientSecret, err = secret(getenv, "OIDC_CLIENT_SECRET"); err != nil {
		errs = append(errs, err)
	} else if c.ClientSecret == "" {
		errs = append(errs, errors.New("OIDC_CLIENT_SECRET or OIDC_CLIENT_SECRET_FILE is required"))
	}
	zone := or(getenv("SUITE_TIME_ZONE"), "Europe/Helsinki")
	if c.TimeZone, err = time.LoadLocation(zone); err != nil || zone == "Local" {
		c.TimeZone = time.UTC
		errs = append(errs, fmt.Errorf("SUITE_TIME_ZONE: %q is not a time zone name such as Europe/Helsinki", zone))
	}
	if c.Language != "fi" && c.Language != "en" {
		errs = append(errs, fmt.Errorf("SUITE_LANGUAGE must be fi or en, not %q", c.Language))
	}
	c.CookieSecure = strings.HasPrefix(c.PublicURL, "https://")
	if v := getenv("COOKIE_SECURE"); v != "" {
		if c.CookieSecure, err = strconv.ParseBool(v); err != nil {
			errs = append(errs, fmt.Errorf("COOKIE_SECURE: %q is not true or false", v))
		}
	}
	c.Downloads = true
	if v := getenv("SUITE_DOWNLOADS"); v != "" {
		if c.Downloads, err = strconv.ParseBool(v); err != nil {
			errs = append(errs, fmt.Errorf("SUITE_DOWNLOADS: %q is not true or false", v))
		}
	}
	c.ReleaseCheck = true
	if v := getenv("SUITE_RELEASE_CHECK"); v != "" {
		if c.ReleaseCheck, err = strconv.ParseBool(v); err != nil {
			errs = append(errs, fmt.Errorf("SUITE_RELEASE_CHECK: %q is not true or false", v))
		}
	}
	idle, err := intSetting(getenv, "SESSION_IDLE_HOURS", 8, 1, 24*30)
	errs = appendErr(errs, err)
	maxHours, err := intSetting(getenv, "SESSION_MAX_HOURS", 12, 1, 24*30)
	errs = appendErr(errs, err)
	ttl, err := intSetting(getenv, "SUMMARY_CACHE_SECONDS", 30, 0, 3600)
	errs = appendErr(errs, err)
	c.SessionIdle, c.SessionMax, c.SummaryTTL = time.Duration(idle)*time.Hour, time.Duration(maxHours)*time.Hour, time.Duration(ttl)*time.Second

	for _, m := range modules.All {
		if m.Kind == modules.Download {
			continue
		}
		raw := getenv(m.EnvPrefix() + "_URL")
		if strings.TrimSpace(raw) == "" {
			continue
		}
		u, err := baseURL(raw)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s_URL: %w", m.EnvPrefix(), err))
			continue
		}
		e := Enabled{Module: m, URL: u, InternalURL: u}
		if raw := getenv(m.EnvPrefix() + "_INTERNAL_URL"); strings.TrimSpace(raw) != "" {
			if e.InternalURL, err = baseURL(raw); err != nil {
				errs = append(errs, fmt.Errorf("%s_INTERNAL_URL: %w", m.EnvPrefix(), err))
			}
		}
		c.Modules = append(c.Modules, e)
	}
	return c, errors.Join(errs...)
}

// Module returns an enabled module by id.
func (c Config) Module(id string) (Enabled, bool) {
	for _, m := range c.Modules {
		if m.ID == id {
			return m, true
		}
	}
	return Enabled{}, false
}

func or(v, def string) string {
	if v = strings.TrimSpace(v); v == "" {
		return def
	}
	return v
}

func appendErr(errs []error, err error) []error {
	if err != nil {
		return append(errs, err)
	}
	return errs
}

func intSetting(getenv Getenv, name string, def, lo, hi int) (int, error) {
	v := strings.TrimSpace(getenv(name))
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < lo || n > hi {
		return def, fmt.Errorf("%s must be a whole number from %d to %d, not %q", name, lo, hi, v)
	}
	return n, nil
}

// secret reads NAME, or the file named by NAME_FILE.
func secret(getenv Getenv, name string) (string, error) {
	if path := strings.TrimSpace(getenv(name + "_FILE")); path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("%s_FILE: %w", name, err)
		}
		return strings.TrimSpace(string(b)), nil
	}
	return strings.TrimSpace(getenv(name)), nil
}

// baseURL checks an absolute http(s) URL without query or fragment and drops a trailing slash.
func baseURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("is required")
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return "", fmt.Errorf("%q is not an absolute http or https URL", raw)
	}
	return strings.TrimRight(raw, "/"), nil
}
