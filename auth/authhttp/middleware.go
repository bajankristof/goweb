package authhttp

import (
	"net/http"

	"github.com/bajankristof/goweb"
	"github.com/bajankristof/goweb/auth"
	"github.com/bajankristof/goweb/principal"
	"github.com/bajankristof/goweb/restapi/jsend"
	"github.com/bajankristof/goweb/slogcontext"
)

func SessionAuth(authenticator auth.Authenticator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, ok := principal.FromContext(r.Context()); ok {
				next.ServeHTTP(w, r)
				return
			}

			credential := readSessionCookie(r)
			if credential == "" {
				next.ServeHTTP(w, r)
				return
			}

			p, err := authenticator.Authenticate(r.Context(), credential)
			if goweb.ErrorCodeOf(err) == goweb.ErrorCodeUnauthenticated {
				next.ServeHTTP(w, r)
				return
			} else if err != nil {
				jsend.WriteError(w, r, err)
				return
			}

			ctx := principal.NewContext(r.Context(), p)
			ctx = slogcontext.With(ctx, "user.id", p.UserID, "session.id", p.SessionID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
