package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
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
			"id_token_signing_alg_values_supported": []string{"RS256"}})
	})
	mux.HandleFunc("GET /jwks", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "k", Algorithm: "RS256", Use: "sig"}}})
	})
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		if r.PostFormValue("grant_type") == "authorization_code" && (r.PostFormValue("code") != "good" || r.PostFormValue("code_verifier") == "") {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		resp := map[string]any{"access_token": p.sign(t, p.at), "token_type": "Bearer", "expires_in": 300, "refresh_token": "rt"}
		if p.id != nil {
			resp["id_token"] = p.sign(t, p.id)
		}
		_ = json.NewEncoder(w).Encode(resp)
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
	p.id = map[string]any{"sub": "s1", "aud": "suite-portal", "nonce": "nonce1"}
	p.at = map[string]any{"sub": "s1", "aud": []string{"contract-reminder"}, "azp": "suite-portal", "email": "a@example.com",
		"preferred_username": "anna", "resource_access": map[string]any{"suite-portal": map[string]any{"roles": []string{"admin"}},
			"contract-reminder": map[string]any{"roles": []string{"editor"}}}}
	tok, err := prov.Exchange(ctx, "good", "v", "nonce1")
	if err != nil {
		t.Fatal(err)
	}
	if tok.Subject != "s1" || tok.Name != "anna" || !tok.HasRoleNamed("suite-portal", "admin") || !tok.HasRole("contract-reminder") ||
		tok.HasRole("quotation-calculator") || tok.IDToken == "" || tok.RefreshToken != "rt" {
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
	if tok, err := prov.Refresh(ctx, "rt"); err != nil || tok.Subject != "s1" || tok.IDToken != "" {
		t.Errorf("refresh: %+v %v", tok, err)
	}

	if got := prov.LogoutURL(ctx, "idt", "http://suite.test/"); !strings.HasPrefix(got, p.URL+"/logout?") || !strings.Contains(got, "id_token_hint=idt") {
		t.Errorf("logout URL: %q", got)
	}

	down := &Provider{Issuer: "http://127.0.0.1:1", ClientID: "x"}
	if _, err := down.AuthCodeURL(ctx, "s", "n", "v"); !errors.Is(err, ErrNoProvider) {
		t.Errorf("unreachable provider: %v", err)
	}
	if down.LogoutURL(ctx, "i", "p") != "" {
		t.Error("logout URL without a provider")
	}
}
