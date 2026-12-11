package session

import (
	"context"
	"time"

	"github.com/bajankristof/goweb/principal"
	"github.com/google/uuid"
)

type Service struct {
	store       Store
	idleTimeout time.Duration
}

func NewService(store Store, opts ...ServiceOption) *Service {
	s := &Service{store: store, idleTimeout: 30 * 24 * time.Hour}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *Service) List(ctx context.Context) ([]Session, error) {
	p, err := principal.Require(ctx)
	if err != nil {
		return nil, err
	}

	all, err := s.store.List(ctx, p.UserID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	active := make([]Session, 0, len(all))
	for _, sess := range all {
		if sess.IsActive(now, s.idleTimeout) {
			active = append(active, sess)
		}
	}

	return active, nil
}

func (s *Service) Revoke(ctx context.Context, id uuid.UUID) error {
	p, err := principal.Require(ctx)
	if err != nil {
		return err
	}

	return s.store.Revoke(ctx, p.UserID, id)
}

type ServiceOption func(*Service)

func WithIdleTimeout(d time.Duration) ServiceOption {
	return func(s *Service) {
		s.idleTimeout = d
	}
}
