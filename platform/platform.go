package platform

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/bajankristof/goweb/auth"
	"github.com/bajankristof/goweb/config"
	"github.com/bajankristof/goweb/jwt"
	"github.com/bajankristof/goweb/oidc"
	"github.com/bajankristof/goweb/session"
	"github.com/bajankristof/goweb/sqlstore"
	"github.com/bajankristof/goweb/user"
)

type Platform struct {
	Config       *config.Config
	JWTSigner    *jwt.Signer
	OIDCRegistry oidc.Registry

	DB           *sqlstore.DB
	UserStore    user.Store
	SessionStore session.Store
	AuthUoW      auth.UnitOfWork

	OIDCFlow       *oidc.Flow
	AuthService    *auth.Service
	UserService    *user.Service
	SessionService *session.Service

	closers []func() error
}

func New(ctx context.Context, cfg *config.Config) (*Platform, error) {
	p := &Platform{Config: cfg}
	shutdown := func(err error) (*Platform, error) {
		return nil, errors.Join(err, p.Close())
	}

	shutdownOTel, err := setupOTel(ctx)
	if err != nil {
		return shutdown(fmt.Errorf("set up opentelemetry: %w", err))
	}
	p.closers = append(p.closers, func() error {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return shutdownOTel(ctx)
	})

	if p.JWTSigner, err = jwt.NewSigner(cfg.JWT.SigningKey.Unwrap()); err != nil {
		return shutdown(fmt.Errorf("create jwt signer: %w", err))
	}

	p.OIDCRegistry = oidc.NewRegistry()
	for name, c := range cfg.OIDC {
		p.OIDCRegistry.Add(name, oidc.NewProvider(
			c.IssuerURL.String(),
			c.ClientID,
			c.ClientSecret,
			oidc.WithAllowedEmails(c.AllowedEmails...),
			oidc.WithTimeout(c.Timeout.Unwrap()),
		))
	}

	db, err := ConnectDB(ctx, cfg.Database)
	if err != nil {
		return shutdown(err)
	}
	p.closers = append(p.closers, db.Close)
	p.DB = db

	if cfg.Database.AutoMigrate {
		if err := db.Migrate(ctx); err != nil {
			return shutdown(fmt.Errorf("migrate database: %w", err))
		}
	}

	p.UserStore = sqlstore.NewUserStore(db)
	p.SessionStore = sqlstore.NewSessionStore(db)
	p.AuthUoW = sqlstore.NewUnitOfWork(db, func(tx sqlstore.Tx) auth.Stores {
		return auth.Stores{
			Users:    sqlstore.NewUserStore(tx),
			Sessions: sqlstore.NewSessionStore(tx),
		}
	})

	p.OIDCFlow = oidc.NewFlow(p.JWTSigner, p.OIDCRegistry)
	p.AuthService = auth.NewService(
		auth.Stores{Users: p.UserStore, Sessions: p.SessionStore},
		p.AuthUoW,
		auth.WithSessionIdleTimeout(cfg.Auth.SessionIdleTimeout.Unwrap()),
		auth.WithSessionMaxAge(cfg.Auth.SessionMaxAge.Unwrap()),
	)
	p.UserService = user.NewService(p.UserStore)
	p.SessionService = session.NewService(p.SessionStore, session.WithIdleTimeout(cfg.Auth.SessionIdleTimeout.Unwrap()))

	return p, nil
}

func (p *Platform) Close() error {
	var err error
	for _, c := range slices.Backward(p.closers) {
		err = errors.Join(err, c())
	}
	p.closers = nil
	return err
}
