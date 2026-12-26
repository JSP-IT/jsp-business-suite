// Package auth signs people in to the portal through the suite's OpenID Connect provider (Keycloak) and keeps
// their sessions.
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// Tokens is what a sign-in or a refresh gives.
type Tokens struct {
	AccessToken  string
	RefreshToken string
	IDToken      string
	Expiry       time.Time
	Subject      string
	// SessionID is the provider's session (the claim sid), by which the provider tells of a sign-out.
	SessionID string
	// Scope is the scope the provider granted, as the token response gives it.
	Scope string
	Name  string
	Email string
	// Roles holds the person's client roles from the access token, by client id.
	Roles map[string][]string
}

// HasScope tells whether the provider granted the scope.
func (t *Tokens) HasScope(scope string) bool { return slices.Contains(strings.Fields(t.Scope), scope) }

// HasRole tells whether the person has any role in the client.
func (t *Tokens) HasRole(clientID string) bool { return len(t.Roles[clientID]) > 0 }

// HasRoleNamed tells whether the person has the named role in the client.
func (t *Tokens) HasRoleNamed(clientID, role string) bool {
	for _, r := range t.Roles[clientID] {
		if r == role {
			return true
		}
	}
	return false
}

// Provider talks to the OpenID Connect provider. Discovery happens on first use and is retried until it works,
// so the portal can start before Keycloak is ready.
type Provider struct {
	Issuer       string
	ClientID     string
	ClientSecret string
	RedirectURL  string
	HTTPClient   *http.Client

	mu         sync.Mutex
	provider   *oidc.Provider
	keys       *keyTransport
	endSession string
	revocation string
}

// ErrNoProvider means discovery failed or the provider did not answer; it is probably still starting.
var ErrNoProvider = errors.New("sign-in service is not reachable")

// ErrRefused means the provider refused a refresh token: the person was disabled or signed out everywhere, or
// the token was revoked or has expired.
var ErrRefused = errors.New("sign-in service refused the token")

func (p *Provider) ctx(ctx context.Context) context.Context {
	if p.HTTPClient != nil {
		return oidc.ClientContext(ctx, p.HTTPClient)
	}
	return ctx
}

func (p *Provider) discover(ctx context.Context) (*oidc.Provider, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.provider != nil {
		return p.provider, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	base := http.DefaultTransport
	if p.HTTPClient != nil && p.HTTPClient.Transport != nil {
		base = p.HTTPClient.Transport
	}
	keys := &keyTransport{base: base}
	// The provider keeps this client for fetching its keys.
	prov, err := oidc.NewProvider(oidc.ClientContext(ctx, &http.Client{Transport: keys, Timeout: 10 * time.Second}), p.Issuer)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNoProvider, err)
	}
	var extra struct {
		EndSession string `json:"end_session_endpoint"`
		Revocation string `json:"revocation_endpoint"`
	}
	if err := prov.Claims(&extra); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNoProvider, err)
	}
	p.provider, p.keys, p.endSession, p.revocation = prov, keys, extra.EndSession, extra.Revocation
	return prov, nil
}

func (p *Provider) oauth(prov *oidc.Provider) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     p.ClientID,
		ClientSecret: p.ClientSecret,
		RedirectURL:  p.RedirectURL,
		Endpoint:     prov.Endpoint(),
		Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
	}
}

// AuthCodeURL is where the browser goes to sign in. extraScopes are asked for besides openid, profile and email,
// such as offline_access.
func (p *Provider) AuthCodeURL(ctx context.Context, state, nonce, verifier string, extraScopes ...string) (string, error) {
	prov, err := p.discover(ctx)
	if err != nil {
		return "", err
	}
	o := p.oauth(prov)
	o.Scopes = append(o.Scopes, extraScopes...)
	return o.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier)), nil
}

// Exchange turns the callback's code into checked tokens.
func (p *Provider) Exchange(ctx context.Context, code, verifier, nonce string) (*Tokens, error) {
	prov, err := p.discover(ctx)
	if err != nil {
		return nil, err
	}
	tok, err := p.oauth(prov).Exchange(p.ctx(ctx), code, oauth2.VerifierOption(verifier))
	if err != nil {
		return nil, fmt.Errorf("code exchange: %w", err)
	}
	return p.check(ctx, prov, tok, nonce)
}

// Refresh gets new tokens with the refresh token.
func (p *Provider) Refresh(ctx context.Context, refreshToken string) (*Tokens, error) {
	prov, err := p.discover(ctx)
	if err != nil {
		return nil, err
	}
	src := p.oauth(prov).TokenSource(p.ctx(ctx), &oauth2.Token{RefreshToken: refreshToken, Expiry: time.Unix(1, 0)})
	tok, err := src.Token()
	if err != nil {
		// A 4xx answer (invalid_grant, invalid_client …) refuses this token for good; anything else, such as a
		// timeout or a 5xx while the provider restarts, may pass.
		var re *oauth2.RetrieveError
		if errors.As(err, &re) && re.Response != nil && re.Response.StatusCode >= 400 && re.Response.StatusCode < 500 {
			return nil, fmt.Errorf("%w: refresh: %s", ErrRefused, re.ErrorCode)
		}
		return nil, fmt.Errorf("%w: refresh: %v", ErrNoProvider, err)
	}
	return p.check(ctx, prov, tok, "")
}

// Revoke revokes a refresh token at the provider's revocation endpoint (RFC 7009), authenticating as the client.
// For an offline token this ends the offline session.
func (p *Provider) Revoke(ctx context.Context, refreshToken string) error {
	if _, err := p.discover(ctx); err != nil {
		return err
	}
	if p.revocation == "" {
		return errors.New("the sign-in service has no revocation endpoint")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	form := url.Values{"token": {refreshToken}, "token_type_hint": {"refresh_token"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.revocation, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	// client_secret_basic: RFC 6749 section 2.3.1 form-encodes the id and the secret first.
	req.SetBasicAuth(url.QueryEscape(p.ClientID), url.QueryEscape(p.ClientSecret))
	hc := p.HTTPClient
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		return fmt.Errorf("%w: revocation: %v", ErrNoProvider, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("revocation: status %d", resp.StatusCode)
	}
	return nil
}

// ErrInvalidToken means that an access token another app sent is not valid for the dashboard.
var ErrInvalidToken = errors.New("access token is not valid")

// VerifyAccess checks an access token that a suite app sends on the signed-in person's behalf, such as for its suite
// bar: the signature (with the provider's keys), the issuer, the expiry and that the audience includes the dashboard's
// client id, which Keycloak's roles client scope puts there for everyone who has a role in the dashboard. An ID token
// is refused. It reads the person and their client roles; the token itself becomes the access token, so the
// dashboard can ask the apps with the person's own token.
func (p *Provider) VerifyAccess(ctx context.Context, raw string) (*Tokens, error) {
	prov, err := p.discover(ctx)
	if err != nil {
		return nil, err
	}
	at, err := prov.Verifier(&oidc.Config{ClientID: p.ClientID}).Verify(p.ctx(ctx), raw)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	var c claims
	if err := at.Claims(&c); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	if c.Type != "" && !strings.EqualFold(c.Type, "Bearer") {
		return nil, fmt.Errorf("%w: token type %q", ErrInvalidToken, c.Type)
	}
	if c.Subject == "" {
		return nil, fmt.Errorf("%w: no subject", ErrInvalidToken)
	}
	out := &Tokens{AccessToken: raw, Expiry: at.Expiry, Subject: c.Subject, Email: c.Email, Name: c.Name, Roles: map[string][]string{}}
	if out.Name == "" {
		out.Name = c.PreferredUsername
	}
	for client, ra := range c.ResourceAccess {
		out.Roles[client] = ra.Roles
	}
	return out, nil
}

type claims struct {
	// Type is Keycloak's token type: Bearer for an access token, ID for an ID token.
	Type              string `json:"typ"`
	SessionID         string `json:"sid"`
	Subject           string `json:"sub"`
	Name              string `json:"name"`
	PreferredUsername string `json:"preferred_username"`
	Email             string `json:"email"`
	ResourceAccess    map[string]struct {
		Roles []string `json:"roles"`
	} `json:"resource_access"`
}

// check verifies the ID token (when there is one) and the access token, and reads their claims.
func (p *Provider) check(ctx context.Context, prov *oidc.Provider, tok *oauth2.Token, nonce string) (*Tokens, error) {
	ctx = p.ctx(ctx)
	out := &Tokens{AccessToken: tok.AccessToken, RefreshToken: tok.RefreshToken, Expiry: tok.Expiry, Roles: map[string][]string{}}
	out.Scope, _ = tok.Extra("scope").(string)
	rawID, _ := tok.Extra("id_token").(string)
	if rawID == "" && nonce != "" {
		return nil, errors.New("no ID token in the token response")
	}
	if rawID != "" {
		idt, err := prov.Verifier(&oidc.Config{ClientID: p.ClientID}).Verify(ctx, rawID)
		if err != nil {
			return nil, fmt.Errorf("ID token: %w", err)
		}
		if nonce != "" && idt.Nonce != nonce {
			return nil, errors.New("ID token: nonce does not match")
		}
		out.IDToken = rawID
		var c claims
		if err := idt.Claims(&c); err != nil {
			return nil, fmt.Errorf("ID token claims: %w", err)
		}
		out.SessionID = c.SessionID
	}
	// The access token came straight from the token endpoint, but checking it costs little and guards against
	// a misconfigured provider.
	at, err := prov.Verifier(&oidc.Config{SkipClientIDCheck: true}).Verify(ctx, tok.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("access token: %w", err)
	}
	var c claims
	if err := at.Claims(&c); err != nil {
		return nil, fmt.Errorf("access token claims: %w", err)
	}
	out.Subject, out.Email = c.Subject, c.Email
	out.Name = c.Name
	if out.Name == "" {
		out.Name = c.PreferredUsername
	}
	for client, ra := range c.ResourceAccess {
		out.Roles[client] = ra.Roles
	}
	if out.Subject == "" {
		return nil, errors.New("access token has no subject")
	}
	return out, nil
}

// SignedOut is what a logout token tells: whose sessions have ended. With a SessionID only the sessions of that session
// at the provider, otherwise all of the subject's.
type SignedOut struct {
	SessionID string
	Subject   string
}

const logoutEvent = "http://schemas.openid.net/event/backchannel-logout"

// VerifyLogout checks a logout token that the provider sends when a session ends (OpenID Connect Back-Channel Logout
// 1.0): like an ID token, and besides it has the logout event, a session or a subject, and no nonce, so that an ID
// token or an access token is never taken for one.
func (p *Provider) VerifyLogout(ctx context.Context, raw string) (*SignedOut, error) {
	prov, err := p.discover(ctx)
	if err != nil {
		return nil, err
	}
	failures := p.keys.failures.Load()
	tok, err := prov.Verifier(&oidc.Config{ClientID: p.ClientID}).Verify(p.ctx(ctx), raw)
	if err != nil {
		if p.keys.failures.Load() != failures {
			return nil, fmt.Errorf("%w: %v", ErrNoProvider, err)
		}
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	var c struct {
		SessionID string                     `json:"sid"`
		Nonce     *string                    `json:"nonce"`
		Events    map[string]json.RawMessage `json:"events"`
	}
	if err := tok.Claims(&c); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	event, ok := c.Events[logoutEvent]
	switch {
	case !ok || !strings.HasPrefix(string(event), "{"):
		return nil, fmt.Errorf("%w: no logout event", ErrInvalidToken)
	case c.Nonce != nil:
		return nil, fmt.Errorf("%w: it has a nonce", ErrInvalidToken)
	case c.SessionID == "" && tok.Subject == "":
		return nil, fmt.Errorf("%w: no session and no subject", ErrInvalidToken)
	case tok.IssuedAt.After(time.Now().Add(5 * time.Minute)):
		return nil, fmt.Errorf("%w: issued in the future", ErrInvalidToken)
	}
	return &SignedOut{SessionID: c.SessionID, Subject: tok.Subject}, nil
}

// LogoutURL is where the browser goes to end the provider session. It is empty if the provider has no end
// session endpoint.
func (p *Provider) LogoutURL(ctx context.Context, idToken, postLogout string) string {
	if _, err := p.discover(ctx); err != nil || p.endSession == "" {
		return ""
	}
	q := url.Values{"client_id": {p.ClientID}, "post_logout_redirect_uri": {postLogout}}
	if idToken != "" {
		q.Set("id_token_hint", idToken)
	}
	return p.endSession + "?" + q.Encode()
}
