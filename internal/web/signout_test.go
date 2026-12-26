package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// Keycloak tells the dashboard when a person signs out in one of the apps.
func TestSignOutFromKeycloak(t *testing.T) {
	e := newTestEnv(t)
	signIn := func(sid string) *browser {
		e.oidc.mu.Lock()
		e.oidc.tokens.SessionID = sid
		e.oidc.mu.Unlock()
		b := e.browser()
		b.signIn("/")
		return b
	}
	signedIn := func(b *browser) bool {
		resp, page := b.get("/")
		return resp.StatusCode == http.StatusOK && strings.Contains(page, "Maija Meikäläinen")
	}
	tell := func(token string) (*http.Response, string) {
		// Keycloak has no cookies.
		return e.browser().post("/auth/oidc/backchannel-logout", url.Values{"logout_token": {token}})
	}
	office, phone := signIn("kc-1"), signIn("kc-2")
	if !signedIn(office) || !signedIn(phone) {
		t.Fatal("not signed in")
	}

	for _, token := range []string{"", "forged"} {
		resp, body := tell(token)
		if resp.StatusCode != http.StatusBadRequest || !strings.Contains(body, "invalid_request") || resp.Header.Get("Cache-Control") != "no-store" {
			t.Errorf("token %q: %d %q", token, resp.StatusCode, body)
		}
	}
	if resp, _ := tell("sid:unknown"); resp.StatusCode != http.StatusOK {
		t.Errorf("an unknown session: %d", resp.StatusCode)
	}
	e.oidc.mu.Lock()
	e.oidc.down = true
	e.oidc.mu.Unlock()
	if resp, _ := tell("sid:kc-1"); resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("without the provider's keys: %d", resp.StatusCode)
	}
	e.oidc.mu.Lock()
	e.oidc.down = false
	e.oidc.mu.Unlock()
	if !signedIn(office) || !signedIn(phone) {
		t.Fatal("a refused token ended a session")
	}

	if resp, body := tell("sid:kc-1"); resp.StatusCode != http.StatusOK || body != "" || resp.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("sign-out: %d %q", resp.StatusCode, body)
	}
	if signedIn(office) {
		t.Error("the session stays after the sign-out")
	}
	if !signedIn(phone) {
		t.Error("the person's other browser was signed out too")
	}
	if tell("sub:sub-1"); signedIn(phone) {
		t.Error("a sign-out of the whole person leaves a session")
	}
}
