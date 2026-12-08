package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/bajankristof/goweb/principal"
	"github.com/bajankristof/goweb/session"
	"github.com/bajankristof/goweb/user"
	"github.com/guregu/null/v6"
)

const (
	touchInterval      = time.Minute
	maxUserAgentLength = 512
)

type Service struct {
	stores Stores
	uow    UnitOfWork

	idleTimeout time.Duration
	maxAge      time.Duration
}

var _ Authenticator = (*Service)(nil)

func NewService(stores Stores, uow UnitOfWork, opts ...ServiceOption) *Service {
	s := &Service{
		stores:      stores,
		uow:         uow,
		idleTimeout: 30 * 24 * time.Hour,
		maxAge:      90 * 24 * time.Hour,
	}

	for _, opt := range opts {
		opt(s)
	}

	return s
}

func (s *Service) SignIn(ctx context.Context, params SignInParams) (user.User, session.Session, string, error) {
	var u user.User
	var sess session.Session

	token := rand.Text()
	expiresAt := null.Time{}
	if s.maxAge > 0 {
		expiresAt = null.TimeFrom(time.Now().Add(s.maxAge))
	}

	err := s.uow.Do(ctx, func(stores Stores) error {
		var err error
		u, err = stores.Users.GetByIdentity(ctx, params.Issuer, params.Subject)
		switch {
		case errors.Is(err, user.ErrNotFound):
			u, err = stores.Users.Create(ctx, user.CreateParams{
				Issuer:      params.Issuer,
				Subject:     params.Subject,
				Email:       params.Email,
				DisplayName: params.DisplayName,
			})
			if err != nil {
				return fmt.Errorf("create user: %w", err)
			}
		case err != nil:
			return fmt.Errorf("get user by identity: %w", err)
		case u.DeletedAt.Valid:
			return ErrUserDeleted
		default:
			u, err = stores.Users.Update(ctx, u.ID, user.UpdateParams{
				Email:       params.Email,
				DisplayName: params.DisplayName,
			})
			if err != nil {
				return fmt.Errorf("update user: %w", err)
			}
		}

		sess, err = stores.Sessions.Create(ctx, session.CreateParams{
			UserID:    u.ID,
			TokenHash: hashToken(token),
			UserAgent: truncateUserAgent(params.UserAgent),
			ExpiresAt: expiresAt,
		})
		if err != nil {
			return fmt.Errorf("create session: %w", err)
		}

		return nil
	})
	if err != nil {
		return user.User{}, session.Session{}, "", err
	}

	slog.InfoContext(ctx, "user signed in", "user.id", u.ID, "session.id", sess.ID, "auth.issuer", params.Issuer)

	return u, sess, token, nil
}

func (s *Service) SignOut(ctx context.Context) error {
	p, err := principal.Require(ctx)
	if err != nil {
		return err
	}

	err = s.stores.Sessions.Revoke(ctx, p.UserID, p.SessionID)
	if err != nil && !errors.Is(err, session.ErrNotFound) {
		return fmt.Errorf("revoke session: %w", err)
	}

	slog.InfoContext(ctx, "user signed out", "user.id", p.UserID, "session.id", p.SessionID)

	return nil
}

func (s *Service) Authenticate(ctx context.Context, token string) (principal.Principal, error) {
	if token == "" {
		return principal.Principal{}, ErrInvalidCredentials
	}

	sess, err := s.stores.Sessions.GetByTokenHash(ctx, hashToken(token))
	if errors.Is(err, session.ErrNotFound) {
		return principal.Principal{}, ErrInvalidCredentials
	} else if err != nil {
		return principal.Principal{}, fmt.Errorf("get session: %w", err)
	}

	now := time.Now()
	if sess.RevokedAt.Valid {
		slog.WarnContext(ctx, "revoked session token used", "user.id", sess.UserID, "session.id", sess.ID)
		return principal.Principal{}, ErrInvalidCredentials
	}
	if !sess.IsActive(now, s.idleTimeout) {
		return principal.Principal{}, ErrInvalidCredentials
	}

	if now.Sub(sess.LastSeenAt) >= touchInterval {
		if err := s.stores.Sessions.Touch(ctx, sess.ID); err != nil {
			slog.ErrorContext(ctx, "failed to touch session", "session.id", sess.ID, "err", err)
		}
	}

	return principal.Principal{UserID: sess.UserID, SessionID: sess.ID}, nil
}

type ServiceOption func(*Service)

func WithSessionIdleTimeout(d time.Duration) ServiceOption {
	return func(s *Service) {
		s.idleTimeout = d
	}
}

func WithSessionMaxAge(d time.Duration) ServiceOption {
	return func(s *Service) {
		s.maxAge = d
	}
}

type SignInParams struct {
	Issuer      string
	Subject     string
	Email       string
	DisplayName null.String
	UserAgent   string
}

func truncateUserAgent(ua string) string {
	if len(ua) > maxUserAgentLength {
		ua = ua[:maxUserAgentLength]
	}
	return strings.ToValidUTF8(ua, "")
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
