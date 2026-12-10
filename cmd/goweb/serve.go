package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"

	"github.com/bajankristof/goweb/httpserver"
	"github.com/bajankristof/goweb/platform"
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

	router, err := httpserver.NewHandler(plat)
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
