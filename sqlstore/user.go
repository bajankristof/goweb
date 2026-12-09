package sqlstore

import (
	"context"
	"errors"
	"fmt"

	"github.com/bajankristof/goweb/user"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const pgUniqueViolation = "23505"

type UserStore struct {
	queries *Queries
}

var _ user.Store = (*UserStore)(nil)

func NewUserStore(dbtx DBTX) *UserStore {
	return &UserStore{queries: New(dbtx)}
}

func (s *UserStore) Get(ctx context.Context, id uuid.UUID) (user.User, error) {
	du, err := s.queries.GetUser(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return user.User{}, user.ErrNotFound
	} else if err != nil {
		return user.User{}, fmt.Errorf("get user: %w", err)
	}

	return newUserFromDB(du), nil
}

func (s *UserStore) GetByIdentity(ctx context.Context, issuer, subject string) (user.User, error) {
	du, err := s.queries.GetUserByIdentity(ctx, GetUserByIdentityParams{Issuer: issuer, Subject: subject})
	if errors.Is(err, pgx.ErrNoRows) {
		return user.User{}, user.ErrNotFound
	} else if err != nil {
		return user.User{}, fmt.Errorf("get user by identity: %w", err)
	}

	return newUserFromDB(du), nil
}

func (s *UserStore) Create(ctx context.Context, params user.CreateParams) (user.User, error) {
	du, err := s.queries.CreateUser(ctx, CreateUserParams{
		Email:       params.Email,
		DisplayName: params.DisplayName,
	})
	if pgErr := (*pgconn.PgError)(nil); errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
		return user.User{}, fmt.Errorf("create user: %w", user.ErrEmailExists)
	} else if err != nil {
		return user.User{}, fmt.Errorf("create user: %w", err)
	}

	err = s.queries.CreateIdentity(ctx, CreateIdentityParams{
		UserID:  du.ID,
		Issuer:  params.Issuer,
		Subject: params.Subject,
	})
	if pgErr := (*pgconn.PgError)(nil); errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
		return user.User{}, fmt.Errorf("create identity: %w", user.ErrIdentityExists)
	} else if err != nil {
		return user.User{}, fmt.Errorf("create identity: %w", err)
	}

	return newUserFromDB(du), nil
}

func (s *UserStore) Update(ctx context.Context, id uuid.UUID, params user.UpdateParams) (user.User, error) {
	du, err := s.queries.UpdateUser(ctx, UpdateUserParams{
		ID:          id,
		Email:       params.Email,
		DisplayName: params.DisplayName,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return user.User{}, user.ErrNotFound
	} else if pgErr := (*pgconn.PgError)(nil); errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
		return user.User{}, fmt.Errorf("update user: %w", user.ErrEmailExists)
	} else if err != nil {
		return user.User{}, fmt.Errorf("update user: %w", err)
	}

	return newUserFromDB(du), nil
}

func newUserFromDB(du User) user.User {
	return user.User{
		ID:          du.ID,
		Email:       du.Email,
		DisplayName: du.DisplayName,
		CreatedAt:   du.CreatedAt,
		UpdatedAt:   du.UpdatedAt,
		DeletedAt:   du.DeletedAt,
	}
}
