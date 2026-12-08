package httpapi

import (
	"time"

	"github.com/google/uuid"
	"github.com/guregu/null/v6"
)

type Session struct {
	ID         uuid.UUID `json:"id"`
	UserAgent  string    `json:"userAgent"`
	Current    bool      `json:"current"`
	CreatedAt  time.Time `json:"createdAt"`
	LastSeenAt time.Time `json:"lastSeenAt"`
	ExpiresAt  null.Time `json:"expiresAt"`
}

type Sessions []Session

func (Sessions) JSendKey() string {
	return "sessions"
}
