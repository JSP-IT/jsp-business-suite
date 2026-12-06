// Package auth signs people in to the portal through the suite's OpenID Connect provider (Keycloak) and keeps
// their sessions.
package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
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
	Name         string
	Email        string
	// Roles holds the person's client roles from the access token, by client id.
	Roles map[string][]string
}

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
	endSession string
}

// ErrNoProvider means discovery failed; the provider is probably still starting.
var ErrNoProvider = errors.New("sign-in service is not reachable")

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
	ctx, cancel := context.WithTimeout(p.ctx(ctx), 10*time.Second)
	defer cancel()
	prov, err := oidc.NewProvider(ctx, p.Issuer)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNoProvider, err)
	}
	var extra struct {
		EndSession string `json:"end_session_endpoint"`
	}
	if err := prov.Claims(&extra); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNoProvider, err)
	}
	p.provider, p.endSession = prov, extra.EndSession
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

// AuthCodeURL is where the browser goes to sign in.
func (p *Provider) AuthCodeURL(ctx context.Context, state, nonce, verifier string) (string, error) {
	prov, err := p.discover(ctx)
	if err != nil {
		return "", err
	}
	return p.oauth(prov).AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier)), nil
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
		return nil, fmt.Errorf("refresh: %w", err)
	}
	return p.check(ctx, prov, tok, "")
}

type claims struct {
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
