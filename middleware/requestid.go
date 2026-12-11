package middleware

import (
	"net/http"

	"github.com/bajankristof/goweb/slogcontext"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

func RequestID(next http.Handler) http.Handler {
	return chimiddleware.RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if id := chimiddleware.GetReqID(r.Context()); id != "" {
			r = slogcontext.Inject(r, "http.request.id", id)
		}
		next.ServeHTTP(w, r)
	}))
}
