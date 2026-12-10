package httpserver

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/bajankristof/goweb"
	"github.com/bajankristof/goweb/auth/authhttp"
	"github.com/bajankristof/goweb/frontend"
	"github.com/bajankristof/goweb/httpapi"
	"github.com/bajankristof/goweb/httpapi/httplog"
	"github.com/bajankristof/goweb/httpapi/jsend"
	"github.com/bajankristof/goweb/httpapi/middleware"
	"github.com/bajankristof/goweb/platform"
	"github.com/bajankristof/goweb/session/sessionhttp"
	"github.com/bajankristof/goweb/user/userhttp"
	"github.com/bajankristof/trustedproxy"
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func NewHandler(p *platform.Platform) (http.Handler, error) {
	cfg := p.Config.Server

	cop := http.NewCrossOriginProtection()
	for _, origin := range cfg.AllowedOrigins {
		if err := cop.AddTrustedOrigin(origin); err != nil {
			return nil, fmt.Errorf("add trusted origin %q: %w", origin, err)
		}
	}

	trust, err := trustedproxy.New(trustedproxy.WithPrefixes(cfg.TrustedProxies...))
	if err != nil {
		return nil, fmt.Errorf("create trusted proxy: %w", err)
	}

	fe, err := frontend.NewHandler()
	if err != nil {
		return nil, err
	}

	authenticate := authhttp.Authenticate(p.AuthService)

	r := chi.NewRouter()
	r.Use(chimiddleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(trust.Handler)
	r.Use(httplog.RequestLogger(slog.Default()))
	r.Use(cop.Handler)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))
	r.Use(middleware.SecurityHeaders(cfg.IsSecure()))
	r.Use(chimiddleware.RequestSize(cfg.MaxBodySize.Int64()))

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := p.DB.Ping(ctx); err != nil {
			slog.ErrorContext(r.Context(), "readiness check failed", "err", err)
			http.Error(w, http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	r.Group(func(r chi.Router) {
		r.Use(middleware.NoStore)

		r.With(authenticate).Get(authhttp.PathSignIn, authhttp.SignInHandler(p.OIDCFlow, cfg.PublicURL.Unwrap()))
		r.Get(authhttp.PathCallback, authhttp.CallbackHandler(p.OIDCFlow, p.AuthService))
		r.With(authenticate).Post(authhttp.PathSignOut, authhttp.SignOutHandler(p.AuthService))

		r.Route("/api/v1", func(r chi.Router) {
			r.Use(authenticate)

			r.Get("/info", func(w http.ResponseWriter, r *http.Request) {
				jsend.Write(w, r, httpapi.Info{
					Version: goweb.Version,
					Auth:    httpapi.AuthInfo{Providers: p.OIDCFlow.Providers()},
				})
			})
			r.Get("/users/me", userhttp.GetCurrentHandler(p.UserService))
			r.Get("/sessions", sessionhttp.ListHandler(p.SessionService))
			r.Delete("/sessions/{sessionID}", sessionhttp.RevokeHandler(p.SessionService))

			r.HandleFunc("/*", func(w http.ResponseWriter, r *http.Request) {
				jsend.WriteError(w, r, goweb.Errorf(goweb.ErrorCodeNotFound, "route not found"))
			})
		})
	})

	r.Mount("/", fe)

	return r, nil
}
