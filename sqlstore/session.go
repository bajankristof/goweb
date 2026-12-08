package sqlstore

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"

	"github.com/bajankristof/goweb/session"
	"github.com/google/uuid"
)

type SessionStore struct {
	queries *Queries
}

var _ session.Store = (*SessionStore)(nil)

func NewSessionStore(dbtx DBTX) *SessionStore {
	return &SessionStore{queries: New(dbtx)}
}

func (st *SessionStore) Create(ctx context.Context, params session.CreateParams) (session.Session, error) {
	ds, err := st.queries.CreateSession(ctx, CreateSessionParams{
		ID:        uuid.New(),
		UserID:    params.UserID,
		TokenHash: params.TokenHash,
		UserAgent: params.UserAgent,
		ExpiresAt: params.ExpiresAt,
	})
	if err != nil {
		return session.Session{}, fmt.Errorf("create session: %w", err)
	}

	return newSessionFromDB(ds), nil
}

func (st *SessionStore) GetByTokenHash(ctx context.Context, hash string) (session.Session, error) {
	ds, err := st.queries.GetSessionByTokenHash(ctx, hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return session.Session{}, session.ErrNotFound
	} else if err != nil {
		return session.Session{}, fmt.Errorf("get session by token hash: %w", err)
	}

	return newSessionFromDB(ds), nil
}

func (st *SessionStore) List(ctx context.Context, userID uuid.UUID) ([]session.Session, error) {
	dss, err := st.queries.ListSessions(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}

	sessions := make([]session.Session, len(dss))
	for i, ds := range dss {
		sessions[i] = newSessionFromDB(ds)
	}

	return sessions, nil
}

func (st *SessionStore) Touch(ctx context.Context, id uuid.UUID) error {
	if err := st.queries.TouchSession(ctx, id); err != nil {
		return fmt.Errorf("touch session: %w", err)
	}

	return nil
}

func (st *SessionStore) Revoke(ctx context.Context, userID, id uuid.UUID) error {
	n, err := st.queries.RevokeSession(ctx, RevokeSessionParams{ID: id, UserID: userID})
	if err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}

	if n == 0 {
		return session.ErrNotFound
	}

	return nil
}

func newSessionFromDB(ds Session) session.Session {
	return session.Session{
		ID:         ds.ID,
		UserID:     ds.UserID,
		TokenHash:  ds.TokenHash,
		UserAgent:  ds.UserAgent,
		ExpiresAt:  ds.ExpiresAt,
		LastSeenAt: ds.LastSeenAt,
		CreatedAt:  ds.CreatedAt,
		RevokedAt:  ds.RevokedAt,
	}
}
