package app

import (
	"github.com/bajankristof/goweb/auth"
	"github.com/bajankristof/goweb/oidc"
	"github.com/bajankristof/goweb/platform"
	"github.com/bajankristof/goweb/session"
	"github.com/bajankristof/goweb/user"
)

type App struct {
	OIDCFlow       *oidc.Flow
	AuthService    *auth.Service
	UserService    *user.Service
	SessionService *session.Service
}

func New(p *platform.Platform) *App {
	cfg := p.Config

	return &App{
		OIDCFlow: oidc.NewFlow(p.JWTSigner, p.OIDCRegistry),
		AuthService: auth.NewService(
			auth.Stores{Users: p.UserStore, Sessions: p.SessionStore},
			p.AuthUoW,
			auth.WithSessionIdleTimeout(cfg.Auth.SessionIdleTimeout.Unwrap()),
			auth.WithSessionMaxAge(cfg.Auth.SessionMaxAge.Unwrap()),
		),
		UserService:    user.NewService(p.UserStore),
		SessionService: session.NewService(p.SessionStore, cfg.Auth.SessionIdleTimeout.Unwrap()),
	}
}
