package oidc

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/bajankristof/goweb/jwt"
)

const (
	flowIssuer   = "goweb"
	flowAudience = "goweb-oidc-flow"
	flowTTL      = 5 * time.Minute
)

type Flow struct {
	signer   *jwt.Signer
	registry Registry
}

func NewFlow(signer *jwt.Signer, registry Registry) *Flow {
	return &Flow{signer: signer, registry: registry}
}

func (f *Flow) Providers() []string {
	return f.registry.Names()
}

func (f *Flow) TTL() time.Duration {
	return flowTTL
}

func (f *Flow) Begin(ctx context.Context, provider, redirectURL string) (authURL, token string, err error) {
	p, err := f.registry.Get(provider)
	if err != nil {
		return "", "", err
	}

	claims := FlowClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    flowIssuer,
			Audience:  []string{flowAudience},
			ExpiresAt: jwt.After(flowTTL),
			IssuedAt:  jwt.Now(),
		},
		Provider:     provider,
		State:        rand.Text(),
		Nonce:        rand.Text(),
		CodeVerifier: rand.Text(),
		RedirectURL:  redirectURL,
	}

	token, err = f.signer.Sign(claims)
	if err != nil {
		return "", "", fmt.Errorf("sign flow token: %w", err)
	}

	authURL, err = p.AuthCodeURL(ctx, redirectURL, claims.State, claims.Nonce, claims.CodeVerifier)
	if err != nil {
		return "", "", fmt.Errorf("build auth code url: %w", err)
	}

	return authURL, token, nil
}

func (f *Flow) Complete(ctx context.Context, token, state, code string) (Identity, error) {
	var claims FlowClaims
	err := f.signer.Verify(
		token,
		&claims,
		jwt.WithIssuer(flowIssuer),
		jwt.WithAudience(flowAudience),
	)
	if errors.Is(err, jwt.ErrTokenExpired) {
		return Identity{}, fmt.Errorf("verify flow token: %w: %w", ErrAuthorizationExpired, err)
	} else if err != nil {
		return Identity{}, fmt.Errorf("verify flow token: %w: %w", ErrInvalidFlow, err)
	}

	if subtle.ConstantTimeCompare([]byte(claims.State), []byte(state)) != 1 {
		slog.WarnContext(ctx, "oidc state mismatch", "auth.provider", claims.Provider)
		return Identity{}, fmt.Errorf("check state: %w", ErrInvalidFlow)
	}

	p, err := f.registry.Get(claims.Provider)
	if err != nil {
		return Identity{}, err
	}

	identity, err := p.Exchange(ctx, claims.RedirectURL, code, claims.Nonce, claims.CodeVerifier)
	if err != nil {
		return Identity{}, fmt.Errorf("exchange code with provider %q: %w", claims.Provider, err)
	}

	return identity, nil
}

type FlowClaims struct {
	jwt.RegisteredClaims
	Provider     string `json:"provider"`
	State        string `json:"state"`
	Nonce        string `json:"nonce"`
	CodeVerifier string `json:"code_verifier"`
	RedirectURL  string `json:"redirect_url"`
}
