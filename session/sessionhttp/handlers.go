package sessionhttp

import (
	"fmt"
	"net/http"

	"github.com/bajankristof/goweb"
	"github.com/bajankristof/goweb/httpapi/jsend"
	"github.com/bajankristof/goweb/principal"
	"github.com/bajankristof/goweb/session"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func ListHandler(svc *session.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list, err := svc.List(r.Context())
		if err != nil {
			jsend.WriteError(w, r, err)
			return
		}

		p, _ := principal.FromContext(r.Context())
		jsend.Write(w, r, newAPISessions(list, p.SessionID))
	}
}

func RevokeHandler(svc *session.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			jsend.WriteError(w, r, fmt.Errorf("parse session id: %w: %w", goweb.Errorf(goweb.ErrorCodeInvalid, "invalid session id"), err))
			return
		}

		if err := svc.Revoke(r.Context(), id); err != nil {
			jsend.WriteError(w, r, err)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
