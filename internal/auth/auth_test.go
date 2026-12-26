package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
)

func TestStore(t *testing.T) {
	now := time.Unix(10000, 0)
	st := NewStore(time.Hour, 3*time.Hour)
	st.Now = func() time.Time { return now }
	s := st.Create(&Tokens{Subject: "a"})
	if s.ID == "" || s.CSRF == "" || s.ID == s.CSRF {
		t.Fatal("weak session tokens")
	}
	now = now.Add(50 * time.Minute)
	if _, ok := st.Get(s.ID); !ok {
		t.Fatal("session expired early")
	}
	now = now.Add(61 * time.Minute)
	if _, ok := st.Get(s.ID); ok {
		t.Error("idle session still alive")
	}
	s = st.Create(&Tokens{Subject: "b"})
	for i := 0; i < 4; i++ {
		now = now.Add(50 * time.Minute)
		st.Get(s.ID)
	}
	if _, ok := st.Get(s.ID); ok {
		t.Error("session outlived its maximum age")
	}
	if _, ok := st.Get(""); ok {
		t.Error("empty id found a session")
	}

	if !st.Begin(Pending{State: "st", Nonce: "n"}) {
		t.Fatal("begin refused")
	}
	if p, ok := st.Finish("st"); !ok || p.Nonce != "n" {
		t.Fatal("finish failed")
	}
	if _, ok := st.Finish("st"); ok {
		t.Error("state reused")
	}
	st.Begin(Pending{State: "old"})
	now = now.Add(11 * time.Minute)
	if _, ok := st.Finish("old"); ok {
		t.Error("expired pending sign-in accepted")
	}
	st.Create(&Tokens{})
	now = now.Add(2 * time.Hour)
	st.Sweep()
	if st.Len() != 0 {
		t.Errorf("sweep left %d sessions", st.Len())
	}
}

func TestSetTokensKeepsIDToken(t *testing.T) {
	s := &Session{tokens: &Tokens{IDToken: "old"}}
	s.SetTokens(&Tokens{AccessToken: "new"})
	if s.Tokens().IDToken != "old" || s.Tokens().AccessToken != "new" {
		t.Errorf("tokens: %+v", s.Tokens())
	}
}

// provider is a minimal OpenID Connect provider for the tests.
type provider struct {
	*httptest.Server
	key *rsa.PrivateKey
	id  map[string]any
	at  map[string]any
	// keyFetches counts the fetches of the keys; noKeys makes them fail.
	keyFetches atomic.Int64
	noKeys     atomic.Bool

	mu      sync.Mutex
	revoked []string // token and client of each revocation
}

func newProvider(t *testing.T) *provider {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	p := &provider{key: key}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"issuer": p.URL, "authorization_endpoint": p.URL + "/auth",
			"token_endpoint": p.URL + "/token", "jwks_uri": p.URL + "/jwks", "end_session_endpoint": p.URL + "/logout",
			"revocation_endpoint":                   p.URL + "/revoke",
			"id_token_signing_alg_values_supported": []string{"RS256"}})
	})
	mux.HandleFunc("GET /jwks", func(w http.ResponseWriter, _ *http.Request) {
		p.keyFetches.Add(1)
		if p.noKeys.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "k", Algorithm: "RS256", Use: "sig"}}})
	})
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		if r.PostFormValue("grant_type") == "authorization_code" && (r.PostFormValue("code") != "good" || r.PostFormValue("code_verifier") == "") {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
			return
		}
		switch r.PostFormValue("refresh_token") {
		case "revoked":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"invalid_grant","error_description":"Offline user session not found"}`))
			return
		case "starting":
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		resp := map[string]any{"access_token": p.sign(t, p.at), "token_type": "Bearer", "expires_in": 300, "refresh_token": "rt",
			"scope": "openid profile email offline_access"}
		if p.id != nil {
			resp["id_token"] = p.sign(t, p.id)
		}
		_ = json.NewEncoder(w).Encode(resp)
	})
	mux.HandleFunc("POST /revoke", func(w http.ResponseWriter, r *http.Request) {
		id, secret, _ := r.BasicAuth()
		if r.PostFormValue("token_type_hint") != "refresh_token" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		p.mu.Lock()
		p.revoked = append(p.revoked, r.PostFormValue("token")+" "+id+":"+secret)
		p.mu.Unlock()
	})
	p.Server = httptest.NewServer(mux)
	t.Cleanup(p.Close)
	return p
}

func (p *provider) sign(t *testing.T, claims map[string]any) string {
	full := map[string]any{"iss": p.URL, "iat": time.Now().Unix(), "exp": time.Now().Add(5 * time.Minute).Unix()}
	for k, v := range claims {
		full[k] = v
	}
	payload, _ := json.Marshal(full)
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: jose.JSONWebKey{Key: p.key, KeyID: "k"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	obj, err := signer.Sign(payload)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := obj.CompactSerialize()
	return s
}

func TestProvider(t *testing.T) {
	p := newProvider(t)
	prov := &Provider{Issuer: p.URL, ClientID: "suite-portal", ClientSecret: "s", RedirectURL: "http://suite.test/auth/oidc/callback"}
	ctx := context.Background()

	u, err := prov.AuthCodeURL(ctx, "state1", "nonce1", "verifier-verifier-verifier-verifier-verifier")
	if err != nil || !strings.Contains(u, "code_challenge_method=S256") || !strings.Contains(u, "nonce=nonce1") || !strings.Contains(u, "state=state1") {
		t.Fatalf("auth URL: %q %v", u, err)
	}
	p.id = map[string]any{"sub": "s1", "aud": "suite-portal", "nonce": "nonce1", "sid": "kc-1"}
	p.at = map[string]any{"sub": "s1", "aud": []string{"contract-reminder"}, "azp": "suite-portal", "email": "a@example.com",
		"preferred_username": "anna", "resource_access": map[string]any{"suite-portal": map[string]any{"roles": []string{"admin"}},
			"contract-reminder": map[string]any{"roles": []string{"editor"}}}}
	tok, err := prov.Exchange(ctx, "good", "v", "nonce1")
	if err != nil {
		t.Fatal(err)
	}
	if tok.Subject != "s1" || tok.Name != "anna" || !tok.HasRoleNamed("suite-portal", "admin") || !tok.HasRole("contract-reminder") ||
		tok.HasRole("quotation-calculator") || tok.IDToken == "" || tok.RefreshToken != "rt" || tok.SessionID != "kc-1" {
		t.Errorf("tokens: %+v", tok)
	}
	if _, err := prov.Exchange(ctx, "good", "v", "other-nonce"); err == nil {
		t.Error("wrong nonce accepted")
	}
	if _, err := prov.Exchange(ctx, "bad", "v", "nonce1"); err == nil {
		t.Error("bad code accepted")
	}
	p.id["aud"] = "someone-else"
	if _, err := prov.Exchange(ctx, "good", "v", "nonce1"); err == nil {
		t.Error("ID token for another client accepted")
	}

	// A refresh may come without an ID token.
	p.id = nil
	if tok, err := prov.Refresh(ctx, "rt"); err != nil || tok.Subject != "s1" || tok.IDToken != "" || !tok.HasScope("offline_access") || tok.HasScope("offline") {
		t.Errorf("refresh: %+v %v", tok, err)
	}
	// A refused token is told apart from a provider that does not answer.
	if _, err := prov.Refresh(ctx, "revoked"); !errors.Is(err, ErrRefused) || errors.Is(err, ErrNoProvider) {
		t.Errorf("refused refresh: %v", err)
	}
	if _, err := prov.Refresh(ctx, "starting"); !errors.Is(err, ErrNoProvider) || errors.Is(err, ErrRefused) {
		t.Errorf("refresh while the provider is starting: %v", err)
	}

	// The calendar subscription asks for an offline token.
	u, err = prov.AuthCodeURL(ctx, "state2", "nonce2", "verifier-verifier-verifier-verifier-verifier", "offline_access")
	if err != nil || !strings.Contains(u, "scope=openid+profile+email+offline_access") {
		t.Errorf("auth URL with offline_access: %q %v", u, err)
	}
	if u, _ := prov.AuthCodeURL(ctx, "state3", "nonce3", "verifier-verifier-verifier-verifier-verifier"); strings.Contains(u, "offline_access") {
		t.Error("a sign-in asks for an offline token")
	}

	// Revocation authenticates as the client (RFC 7009).
	prov.ClientSecret = "s&cret"
	if err := prov.Revoke(ctx, "offline-rt"); err != nil {
		t.Fatal(err)
	}
	if len(p.revoked) != 1 || p.revoked[0] != "offline-rt suite-portal:s%26cret" {
		t.Errorf("revoked %v", p.revoked)
	}

	if got := prov.LogoutURL(ctx, "idt", "http://suite.test/"); !strings.HasPrefix(got, p.URL+"/logout?") || !strings.Contains(got, "id_token_hint=idt") {
		t.Errorf("logout URL: %q", got)
	}

	down := &Provider{Issuer: "http://127.0.0.1:1", ClientID: "x"}
	if _, err := down.AuthCodeURL(ctx, "s", "n", "v"); !errors.Is(err, ErrNoProvider) {
		t.Errorf("unreachable provider: %v", err)
	}
	if _, err := down.VerifyAccess(ctx, "x"); !errors.Is(err, ErrNoProvider) {
		t.Errorf("verifying without a provider: %v", err)
	}
	if down.LogoutURL(ctx, "i", "p") != "" {
		t.Error("logout URL without a provider")
	}
}

// An app's suite bar sends the person's own access token, which the app got for itself.
func TestVerifyAccess(t *testing.T) {
	p := newProvider(t)
	prov := &Provider{Issuer: p.URL, ClientID: "suite-portal", ClientSecret: "s"}
	ctx := context.Background()
	good := map[string]any{"sub": "s1", "typ": "Bearer", "azp": "equipment-checkout", "aud": []string{"equipment-checkout", "suite-portal"},
		"email": "a@example.com", "name": "Anna Example", "resource_access": map[string]any{"suite-portal": map[string]any{"roles": []string{"user"}}}}
	tok, err := prov.VerifyAccess(ctx, p.sign(t, good))
	if err != nil {
		t.Fatal(err)
	}
	if tok.Subject != "s1" || tok.Email != "a@example.com" || tok.Name != "Anna Example" || !tok.HasRoleNamed("suite-portal", "user") ||
		tok.AccessToken == "" || tok.Expiry.IsZero() {
		t.Errorf("tokens %+v", tok)
	}
	with := func(k string, v any) map[string]any {
		c := map[string]any{}
		for kk, vv := range good {
			c[kk] = vv
		}
		c[k] = v
		return c
	}
	for name, claims := range map[string]map[string]any{
		"another audience": with("aud", []string{"equipment-checkout"}),
		"an ID token":      with("typ", "ID"),
		"expired":          with("exp", time.Now().Add(-time.Minute).Unix()),
		"another issuer":   with("iss", "https://other.example.com/realms/x"),
		"no subject":       with("sub", ""),
	} {
		if _, err := prov.VerifyAccess(ctx, p.sign(t, claims)); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := prov.VerifyAccess(ctx, "not-a-token"); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("garbage: %v", err)
	}
	// A token signed with another key.
	other := newProvider(t)
	other.URL = p.URL
	if _, err := prov.VerifyAccess(ctx, other.sign(t, good)); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("another key: %v", err)
	}
}

// Keycloak tells of a sign-out with a logout token. An ID token or an access token must not end anybody's session.
func TestVerifyLogout(t *testing.T) {
	p := newProvider(t)
	prov := &Provider{Issuer: p.URL, ClientID: "suite-portal", ClientSecret: "s"}
	ctx := context.Background()
	event := map[string]any{"http://schemas.openid.net/event/backchannel-logout": map[string]any{}}
	with := func(changes map[string]any) map[string]any {
		c := map[string]any{"sub": "s1", "sid": "kc-1", "aud": "suite-portal", "typ": "Logout", "events": event}
		for k, v := range changes {
			if v == nil {
				delete(c, k)
				continue
			}
			c[k] = v
		}
		return c
	}
	if out, err := prov.VerifyLogout(ctx, p.sign(t, with(nil))); err != nil || *out != (SignedOut{SessionID: "kc-1", Subject: "s1"}) {
		t.Errorf("logout token: %+v %v", out, err)
	}
	if out, err := prov.VerifyLogout(ctx, p.sign(t, with(map[string]any{"sid": nil}))); err != nil || *out != (SignedOut{Subject: "s1"}) {
		t.Errorf("logout token of a subject: %+v %v", out, err)
	}
	for name, changes := range map[string]map[string]any{
		"another client":         {"aud": "contract-reminder"},
		"another issuer":         {"iss": "https://other.example.com/realms/x"},
		"expired":                {"exp": time.Now().Add(-time.Minute).Unix()},
		"from the future":        {"iat": time.Now().Add(time.Hour).Unix()},
		"no event":               {"events": nil},
		"another event":          {"events": map[string]any{"https://example.com/event": map[string]any{}}},
		"an ID token":            {"events": nil, "nonce": "n1", "typ": "ID"},
		"a nonce":                {"nonce": "n1"},
		"no session, no subject": {"sid": nil, "sub": nil},
	} {
		if _, err := prov.VerifyLogout(ctx, p.sign(t, with(changes))); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("%s: %v", name, err)
		}
	}
	other := newProvider(t)
	other.URL = p.URL
	if _, err := prov.VerifyLogout(ctx, other.sign(t, with(nil))); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("another key: %v", err)
	}
	// Made-up tokens must not make the dashboard ask Keycloak for its keys over and over.
	for range 20 {
		_, _ = prov.VerifyLogout(ctx, other.sign(t, with(nil)))
	}
	if n := p.keyFetches.Load(); n > 1 {
		t.Errorf("the keys were fetched %d times", n)
	}
	// Without the keys nothing can be said about the token, so Keycloak gets another answer than for a wrong one.
	p.noKeys.Store(true)
	if _, err := (&Provider{Issuer: p.URL, ClientID: "suite-portal"}).VerifyLogout(ctx, p.sign(t, with(nil))); !errors.Is(err, ErrNoProvider) {
		t.Errorf("without the keys: %v", err)
	}
	if _, err := (&Provider{Issuer: "http://127.0.0.1:1", ClientID: "x"}).VerifyLogout(ctx, "x"); !errors.Is(err, ErrNoProvider) {
		t.Errorf("without a provider: %v", err)
	}
}

func TestEnd(t *testing.T) {
	start := func() (*Store, map[string]string) {
		st, ids := NewStore(time.Hour, time.Hour), map[string]string{}
		for name, tok := range map[string]*Tokens{"anna": {Subject: "s1", SessionID: "kc-1"}, "anna's phone": {Subject: "s1", SessionID: "kc-2"},
			"bert": {Subject: "s2", SessionID: "kc-3"}, "no sid": {Subject: "s3"}} {
			ids[name] = st.Create(tok).ID
		}
		return st, ids
	}
	for _, c := range []struct {
		out  SignedOut
		ends []string
	}{
		{SignedOut{SessionID: "kc-1", Subject: "s1"}, []string{"anna"}},
		{SignedOut{Subject: "s1"}, []string{"anna", "anna's phone"}},
		{SignedOut{SessionID: "unknown", Subject: "s1"}, nil},
		{SignedOut{}, nil},
	} {
		st, ids := start()
		ended := st.End(c.out)
		if len(ended) != len(c.ends) {
			t.Errorf("%+v ended %d sessions, not %d", c.out, len(ended), len(c.ends))
		}
		for name, id := range ids {
			if _, ok := st.Get(id); ok == slices.Contains(c.ends, name) {
				t.Errorf("%+v: %s signed in: %v", c.out, name, ok)
			}
		}
	}
	// A refresh without an ID token keeps the session's id at the provider.
	st, ids := start()
	s, _ := st.Get(ids["anna"])
	s.SetTokens(&Tokens{Subject: "s1"})
	if len(st.End(SignedOut{SessionID: "kc-1"})) != 1 {
		t.Error("the session is not found after a refresh")
	}
}
