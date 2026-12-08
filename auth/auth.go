package auth

import (
	"context"

	"github.com/bajankristof/goweb"
	"github.com/bajankristof/goweb/principal"
	"github.com/bajankristof/goweb/session"
	"github.com/bajankristof/goweb/user"
)

var (
	ErrInvalidCredentials = goweb.Errorf(goweb.ErrorCodeUnauthenticated, "invalid credentials")
	ErrUserDeleted        = goweb.Errorf(goweb.ErrorCodeForbidden, "user deleted")
)

type Authenticator interface {
	Authenticate(ctx context.Context, credential string) (principal.Principal, error)
}

type Stores struct {
	Users    user.Store
	Sessions session.Store
}

type UnitOfWork interface {
	Do(ctx context.Context, f func(s Stores) error) error
}
