package user

import (
	"context"
	"time"

	"github.com/bajankristof/goweb"
	"github.com/google/uuid"
	"github.com/guregu/null/v6"
)

var (
	ErrNotFound       = goweb.Errorf(goweb.ErrorCodeNotFound, "user not found")
	ErrIdentityExists = goweb.Errorf(goweb.ErrorCodeConflict, "identity already exists")
	ErrEmailExists    = goweb.Errorf(goweb.ErrorCodeConflict, "an account with this email already exists, sign in the way you did before")
)

type User struct {
	ID          uuid.UUID
	Email       string
	DisplayName null.String
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   null.Time
}

type Store interface {
	Get(ctx context.Context, id uuid.UUID) (User, error)
	GetByIdentity(ctx context.Context, issuer, subject string) (User, error)
	Create(ctx context.Context, params CreateParams) (User, error)
	Update(ctx context.Context, id uuid.UUID, params UpdateParams) (User, error)
}

type CreateParams struct {
	Issuer      string
	Subject     string
	Email       string
	DisplayName null.String
}

type UpdateParams struct {
	Email       string
	DisplayName null.String
}
