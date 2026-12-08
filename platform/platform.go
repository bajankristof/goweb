package platform

import (
	"context"
	"errors"
	"fmt"
	"slices"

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
	DB           *sqlstore.DB
	UserStore    user.Store
	SessionStore session.Store
	AuthUoW      auth.UnitOfWork
	JWTSigner    *jwt.Signer
	OIDCRegistry oidc.Registry

	closers []func() error
}

func New(ctx context.Context, cfg *config.Config) (*Platform, error) {
	p := &Platform{Config: cfg}
	shutdown := func(err error) (*Platform, error) {
		return nil, errors.Join(err, p.Close())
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

	p.JWTSigner, err = jwt.NewSigner(cfg.JWT.SigningKey.Unwrap())
	if err != nil {
		return shutdown(fmt.Errorf("create jwt signer: %w", err))
	}

	p.OIDCRegistry = oidc.NewRegistry()
	for name, c := range cfg.OIDC {
		p.OIDCRegistry.Add(name, oidc.NewProvider(
			c.IssuerURL.String(),
			c.ClientID,
			c.ClientSecret,
			oidc.WithTimeout(c.Timeout.Unwrap()),
			oidc.WithAllowedEmails(c.AllowedEmails...),
		))
	}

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
