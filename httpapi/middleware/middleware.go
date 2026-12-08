package middleware

import (
	"net/http"

	"github.com/bajankristof/goweb"
	"github.com/bajankristof/goweb/auth"
	"github.com/bajankristof/goweb/httpapi/jsend"
	"github.com/bajankristof/goweb/principal"
	"github.com/bajankristof/goweb/slogcontext"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

type CredentialFunc func(r *http.Request) string

func Authenticate(read CredentialFunc, authenticator auth.Authenticator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, ok := principal.FromContext(r.Context()); ok {
				next.ServeHTTP(w, r)
				return
			}

			credential := read(r)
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

func RequestID(next http.Handler) http.Handler {
	return chimiddleware.RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if id := chimiddleware.GetReqID(r.Context()); id != "" {
			r = slogcontext.Inject(r, "http.request.id", id)
		}
		next.ServeHTTP(w, r)
	}))
}

func NoStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func SecurityHeaders(hsts bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("X-Frame-Options", "DENY")
			h.Set("Referrer-Policy", "same-origin")
			if hsts {
				h.Set("Strict-Transport-Security", "max-age=31536000")
			}
			next.ServeHTTP(w, r)
		})
	}
}
