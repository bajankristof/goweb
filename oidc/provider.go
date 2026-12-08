package oidc

import (
	"context"
	"fmt"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const defaultTimeout = 10 * time.Second

type Provider struct {
	issuerURL     string
	clientID      string
	clientSecret  string
	scopes        []string
	client        *http.Client
	allowedEmails []string

	mu    sync.Mutex
	inner *oidc.Provider
}

func NewProvider(
	issuerURL,
	clientID,
	clientSecret string,
	opts ...ProviderOption,
) *Provider {
	p := &Provider{
		issuerURL:    issuerURL,
		clientID:     clientID,
		clientSecret: clientSecret,
		scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
		client:       &http.Client{Timeout: defaultTimeout},
	}

	for _, opt := range opts {
		opt(p)
	}

	return p
}

func (p *Provider) AuthCodeURL(
	ctx context.Context,
	redirectURL,
	state,
	nonce,
	codeVerifier string,
) (string, error) {
	dp, err := p.discover(ctx)
	if err != nil {
		return "", err
	}

	return p.config(dp, redirectURL).AuthCodeURL(
		state,
		oidc.Nonce(nonce),
		oauth2.S256ChallengeOption(codeVerifier),
	), nil
}

func (p *Provider) Exchange(
	ctx context.Context,
	redirectURL,
	code,
	nonce,
	codeVerifier string,
) (Identity, error) {
	dp, err := p.discover(ctx)
	if err != nil {
		return Identity{}, err
	}

	t, err := p.config(dp, redirectURL).Exchange(p.clientContext(ctx), code, oauth2.VerifierOption(codeVerifier))
	if err != nil {
		return Identity{}, fmt.Errorf("%w: %w", ErrCodeExchange, err)
	}

	raw, ok := t.Extra("id_token").(string)
	if !ok || raw == "" {
		return Identity{}, fmt.Errorf("%w: token response has no id_token", ErrInvalidIDToken)
	}

	id, err := dp.VerifierContext(ctx, &oidc.Config{ClientID: p.clientID}).Verify(ctx, raw)
	if err != nil {
		return Identity{}, fmt.Errorf("%w: %w", ErrInvalidIDToken, err)
	}

	if id.Nonce != nonce {
		return Identity{}, ErrNonceMismatch
	}

	var identity Identity
	if err := id.Claims(&identity); err != nil {
		return Identity{}, fmt.Errorf("%w: %w", ErrInvalidClaims, err)
	}

	if !identity.EmailVerified {
		return Identity{}, ErrEmailNotVerified
	}
	if !p.allows(identity.Email) {
		return Identity{}, ErrEmailNotAllowed
	}

	return identity, nil
}

func (p *Provider) allows(email string) bool {
	if len(p.allowedEmails) == 0 {
		return true
	}

	email = strings.ToLower(email)
	for _, pattern := range p.allowedEmails {
		if ok, _ := path.Match(pattern, email); ok || pattern == "*" {
			return true
		}
	}

	return false
}

func (p *Provider) discover(ctx context.Context) (*oidc.Provider, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.inner != nil {
		return p.inner, nil
	}

	dp, err := oidc.NewProvider(p.clientContext(context.WithoutCancel(ctx)), p.issuerURL)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrDiscovery, err)
	}

	p.inner = dp
	return dp, nil
}

func (p *Provider) clientContext(ctx context.Context) context.Context {
	return oidc.ClientContext(ctx, p.client)
}

func (p *Provider) config(dp *oidc.Provider, redirectURL string) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     p.clientID,
		ClientSecret: p.clientSecret,
		Endpoint:     dp.Endpoint(),
		Scopes:       p.scopes,
		RedirectURL:  redirectURL,
	}
}

type ProviderOption func(*Provider)

func WithScopes(scopes ...string) ProviderOption {
	return func(p *Provider) {
		p.scopes = scopes
	}
}

func WithAllowedEmails(patterns ...string) ProviderOption {
	return func(p *Provider) {
		p.allowedEmails = patterns
	}
}

func WithTimeout(d time.Duration) ProviderOption {
	return func(p *Provider) {
		p.client = &http.Client{Timeout: d}
	}
}
