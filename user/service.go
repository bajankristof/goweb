package user

import (
	"context"

	"github.com/bajankristof/goweb/principal"
)

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) GetCurrent(ctx context.Context) (User, error) {
	p, err := principal.Require(ctx)
	if err != nil {
		return User{}, err
	}

	return s.store.Get(ctx, p.UserID)
}
