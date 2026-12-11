package sessionhttp

import (
	"net/http"

	"github.com/bajankristof/goweb/principal"
	"github.com/bajankristof/goweb/restapi"
	"github.com/bajankristof/goweb/restapi/jsend"
	"github.com/bajankristof/goweb/session"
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

const ParamSessionID = "sessionID"

func RevokeHandler(svc *session.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := restapi.URLParamUUID(r, ParamSessionID)
		if err != nil {
			jsend.WriteError(w, r, err)
			return
		}

		if err := svc.Revoke(r.Context(), id); err != nil {
			jsend.WriteError(w, r, err)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
