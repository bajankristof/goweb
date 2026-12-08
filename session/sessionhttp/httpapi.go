package sessionhttp

import (
	"github.com/bajankristof/goweb/httpapi"
	"github.com/bajankristof/goweb/session"
	"github.com/google/uuid"
)

func newAPISession(s session.Session, currentID uuid.UUID) httpapi.Session {
	return httpapi.Session{
		ID:         s.ID,
		UserAgent:  s.UserAgent,
		Current:    s.ID == currentID,
		CreatedAt:  s.CreatedAt,
		LastSeenAt: s.LastSeenAt,
		ExpiresAt:  s.ExpiresAt,
	}
}

func newAPISessions(list []session.Session, currentID uuid.UUID) httpapi.Sessions {
	sessions := make(httpapi.Sessions, len(list))
	for i, s := range list {
		sessions[i] = newAPISession(s, currentID)
	}
	return sessions
}
