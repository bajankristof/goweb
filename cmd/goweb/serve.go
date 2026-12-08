package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/bajankristof/goweb"
	"github.com/bajankristof/goweb/app"
	"github.com/bajankristof/goweb/auth/authhttp"
	"github.com/bajankristof/goweb/config"
	"github.com/bajankristof/goweb/frontend"
	"github.com/bajankristof/goweb/httpapi"
	"github.com/bajankristof/goweb/httpapi/cookieutil"
	"github.com/bajankristof/goweb/httpapi/jsend"
	"github.com/bajankristof/goweb/httpapi/middleware"
	"github.com/bajankristof/goweb/platform"
	"github.com/bajankristof/goweb/session/sessionhttp"
	"github.com/bajankristof/goweb/user/userhttp"
	"github.com/bajankristof/trustedproxy"
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httplog/v3"
	"github.com/urfave/cli/v3"
	"golang.org/x/sync/errgroup"
)

const flagMigrate = "migrate"

var cmdServe = &cli.Command{
	Name:  "serve",
	Usage: "Start the server",
	Flags: []cli.Flag{
		&cli.BoolWithInverseFlag{
			Name:  flagMigrate,
			Usage: "Migrate the database schema to the latest version on startup",
		},
	},
	Action: serve,
}

func serve(ctx context.Context, cmd *cli.Command) error {
	cfg, err := loadConfig(ctx, cmd)
	if err != nil {
		return err
	}

	if cmd.IsSet(flagMigrate) {
		cfg.Database.AutoMigrate = cmd.Bool(flagMigrate)
	}

	plat, err := platform.New(ctx, cfg)
	if err != nil {
		return err
	}
	defer func() {
		if err := plat.Close(); err != nil {
			slog.ErrorContext(ctx, "failed to shut down cleanly", "err", err)
		}
	}()

	cookieutil.SetDefaultPolicy(cookieutil.Policy{Secure: cfg.Server.Secure()})

	router, err := newRouter(plat, cfg.Server)
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              cfg.Server.Addr(),
		Handler:           router,
		ReadHeaderTimeout: cfg.Server.ReadTimeout.Unwrap(),
		ReadTimeout:       cfg.Server.ReadTimeout.Unwrap(),
		WriteTimeout:      cfg.Server.WriteTimeout.Unwrap(),
		IdleTimeout:       cfg.Server.IdleTimeout.Unwrap(),
	}

	ln, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return err
	}

	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	})
	g.Go(func() error {
		<-gctx.Done()

		sctx, cancel := context.WithTimeout(context.WithoutCancel(gctx), cfg.Server.ShutdownTimeout.Unwrap())
		defer cancel()

		return srv.Shutdown(sctx)
	})
	slog.InfoContext(ctx, "server started", "addr", ln.Addr().String())

	return g.Wait()
}

func newRouter(plat *platform.Platform, cfg config.ServerConfig) (http.Handler, error) {
	a := app.New(plat)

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

	authenticate := authhttp.Authenticate(a.AuthService)

	r := chi.NewRouter()
	r.Use(chimiddleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(trust.Handler)
	r.Use(httplog.RequestLogger(slog.Default(), &httplog.Options{
		Level:  slog.LevelInfo,
		Schema: httplog.SchemaOTEL,
		Skip: func(req *http.Request, _ int) bool {
			return errors.Is(req.Context().Err(), context.Canceled)
		},
	}))
	r.Use(cop.Handler)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))
	r.Use(middleware.SecurityHeaders(cfg.Secure()))
	r.Use(chimiddleware.RequestSize(cfg.MaxBodySize.Int64()))

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := plat.DB.Ping(ctx); err != nil {
			slog.ErrorContext(r.Context(), "readiness check failed", "err", err)
			http.Error(w, http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	r.Get(authhttp.PathSignIn, authhttp.SignInHandler(a.OIDCFlow, cfg.PublicURL.Unwrap()))
	r.Get(authhttp.PathCallback, authhttp.CallbackHandler(a.OIDCFlow, a.AuthService))
	r.With(authenticate).Post(authhttp.PathSignOut, authhttp.SignOutHandler(a.AuthService))

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(authenticate)

		r.Get("/info", func(w http.ResponseWriter, r *http.Request) {
			jsend.Write(w, r, httpapi.Info{
				Version: goweb.Version,
				Auth:    httpapi.AuthInfo{Providers: a.OIDCFlow.Providers()},
			})
		})
		r.Get("/users/me", userhttp.GetCurrentHandler(a.UserService))
		r.Get("/sessions", sessionhttp.ListHandler(a.SessionService))
		r.Delete("/sessions/{id}", sessionhttp.RevokeHandler(a.SessionService))

		r.HandleFunc("/*", func(w http.ResponseWriter, r *http.Request) {
			jsend.WriteError(w, r, goweb.Errorf(goweb.ErrorCodeNotFound, "route not found"))
		})
	})

	r.Mount("/", fe)

	return r, nil
}
