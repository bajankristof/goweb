package session

import (
	"context"
	"time"

	"github.com/bajankristof/goweb"
	"github.com/google/uuid"
	"github.com/guregu/null/v6"
)

var (
	ErrNotFound = goweb.Errorf(goweb.ErrorCodeNotFound, "session not found")
)

type Session struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	TokenHash  string
	UserAgent  string
	ExpiresAt  null.Time
	LastSeenAt time.Time
	CreatedAt  time.Time
	RevokedAt  null.Time
}

func (s Session) IsActive(now time.Time, idleTimeout time.Duration) bool {
	if s.RevokedAt.Valid {
		return false
	}
	if s.ExpiresAt.Valid && !now.Before(s.ExpiresAt.Time) {
		return false
	}
	if idleTimeout > 0 && !now.Before(s.LastSeenAt.Add(idleTimeout)) {
		return false
	}
	return true
}

type Store interface {
	Create(ctx context.Context, params CreateParams) (Session, error)
	GetByTokenHash(ctx context.Context, hash string) (Session, error)
	List(ctx context.Context, userID uuid.UUID) ([]Session, error)
	Touch(ctx context.Context, id uuid.UUID) error
	Revoke(ctx context.Context, userID, id uuid.UUID) error
}

type CreateParams struct {
	UserID    uuid.UUID
	TokenHash string
	UserAgent string
	ExpiresAt null.Time
}
