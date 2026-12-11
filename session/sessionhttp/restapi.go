package sessionhttp

import (
	"github.com/bajankristof/goweb/restapi"
	"github.com/bajankristof/goweb/session"
	"github.com/google/uuid"
)

func newAPISession(s session.Session, currentID uuid.UUID) restapi.Session {
	return restapi.Session{
		ID:         s.ID,
		UserAgent:  s.UserAgent,
		Current:    s.ID == currentID,
		CreatedAt:  s.CreatedAt,
		LastSeenAt: s.LastSeenAt,
		ExpiresAt:  s.ExpiresAt,
	}
}

func newAPISessions(list []session.Session, currentID uuid.UUID) restapi.Sessions {
	sessions := make(restapi.Sessions, len(list))
	for i, s := range list {
		sessions[i] = newAPISession(s, currentID)
	}
	return sessions
}
