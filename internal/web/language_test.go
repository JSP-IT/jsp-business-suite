package web

import (
	"net/http"
	"strings"
	"testing"
)

// The person's language is one in the whole suite: a choice on the dashboard reaches the apps, and one in an app the
// dashboard.
func TestLanguageOfTheSuite(t *testing.T) {
	e := newTestEnv(t)
	e.notices()
	bar := func(method, path, token, body string) (*http.Response, string) {
		req, _ := http.NewRequest(method, e.ts.URL+path, strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		return e.browser().do(req)
	}
	page := func(b *browser) string {
		_, body := b.get("/")
		_, rest, _ := strings.Cut(body, `<html lang="`)
		lang, _, _ := strings.Cut(rest, `"`)
		return lang
	}

	// Nobody has chosen yet: the apps keep their own language.
	if resp, body := bar(http.MethodGet, "/api/suite-bar", barToken, ""); resp.StatusCode != http.StatusOK || strings.Contains(body, `"language"`) {
		t.Fatalf("before a choice: %d %s", resp.StatusCode, body)
	}

	// The language chosen on the way in is kept for the person, and the sign-in page and the links to the apps have it.
	b := e.browser()
	b.get("/language?lang=en&next=/")
	if resp, _ := b.get("/auth/login"); !strings.Contains(resp.Header.Get("Location"), "&ui_locales=en") {
		t.Errorf("sign-in address: %s", resp.Header.Get("Location"))
	}
	b.signIn("/")
	_, home := b.get("/")
	if page(b) != "en" || !strings.Contains(home, "/auth/oidc/login?next=%2F&amp;lang=en") || strings.Contains(home, `/auth/oidc/login?next=%2F"`) {
		t.Error("the dashboard's links do not have the language")
	}
	if _, body := bar(http.MethodGet, "/api/suite-bar", barToken, ""); !strings.Contains(body, `"language":"en"`) {
		t.Errorf("the apps get %s", body)
	}

	// The switch on the dashboard.
	b.get("/language?lang=fi&next=/")
	if _, body := bar(http.MethodGet, "/api/suite-bar", barToken, ""); page(b) != "fi" || !strings.Contains(body, `"language":"fi"`) {
		t.Errorf("after the switch: page %s, apps %s", page(b), body)
	}

	// The switch in an app. It is refused without the person's token and for a language the suite does not have.
	for _, c := range []struct {
		token, body string
		status      int
	}{{"", `{"language":"en"}`, http.StatusUnauthorized}, {"forged", `{"language":"en"}`, http.StatusUnauthorized},
		{barToken, `{"language":"sv"}`, http.StatusBadRequest}, {barToken, `{}`, http.StatusBadRequest}, {barToken, `en`, http.StatusBadRequest}} {
		if resp, _ := bar(http.MethodPut, "/api/suite-bar/language", c.token, c.body); resp.StatusCode != c.status || page(b) != "fi" {
			t.Errorf("PUT %s with %q: %d, want %d; page %s", c.body, c.token, resp.StatusCode, c.status, page(b))
		}
	}
	if resp, _ := bar(http.MethodPut, "/api/suite-bar/language", barToken, `{"language":"en"}`); resp.StatusCode != http.StatusNoContent || page(b) != "en" {
		t.Errorf("switch in an app: %d, the dashboard is in %s", resp.StatusCode, page(b))
	}

	// Another browser with an older choice follows the person after the sign-in, and stays so after signing out.
	other := e.browser()
	other.get("/language?lang=fi&next=/")
	other.signIn("/")
	if page(other) != "fi" || page(b) != "fi" {
		t.Errorf("a choice on the way in: %s and %s", page(other), page(b))
	}
	b.get("/language?lang=en&next=/")
	third := e.browser()
	third.signIn("/")
	if page(third) != "en" {
		t.Errorf("a new browser: %s", page(third))
	}
}
