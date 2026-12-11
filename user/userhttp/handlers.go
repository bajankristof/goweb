package userhttp

import (
	"net/http"

	"github.com/bajankristof/goweb/restapi/jsend"
	"github.com/bajankristof/goweb/user"
)

func GetCurrentHandler(svc *user.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := svc.GetCurrent(r.Context())
		if err != nil {
			jsend.WriteError(w, r, err)
			return
		}

		jsend.Write(w, r, newAPIUser(u))
	}
}
