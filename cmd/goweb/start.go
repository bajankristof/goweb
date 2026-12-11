package main

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/bajankristof/goweb/api"
	"github.com/bajankristof/goweb/config"
	"github.com/bajankristof/goweb/httpserver"
	"github.com/bajankristof/goweb/platform"
	"github.com/urfave/cli/v3"
	"golang.org/x/sync/errgroup"
)

const flagMigrate = "migrate"

type Runnable interface {
	Run(ctx context.Context) error
}

var cmdStart = &cli.Command{
	Name:      "start",
	Usage:     "Start the server",
	UsageText: "goweb start [--[no-]migrate]",
	Flags:     startFlags(),
	Action:    start,
}

func startFlags() []cli.Flag {
	return []cli.Flag{
		&cli.BoolWithInverseFlag{Name: flagMigrate, Usage: "Migrate the database schema to the latest version on startup"},
	}
}

func start(ctx context.Context, cmd *cli.Command) error {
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

	handler, err := api.NewHandler(plat)
	if err != nil {
		return err
	}
	srv, err := newServer(handler, cfg.Server.ListenerConfig)
	if err != nil {
		return err
	}
	runnables := []Runnable{srv}

	g, gctx := errgroup.WithContext(ctx)
	for _, r := range runnables {
		g.Go(func() error { return r.Run(gctx) })
	}
	return g.Wait()
}

func newServer(handler http.Handler, cfg config.ListenerConfig) (*httpserver.Server, error) {
	opts := []httpserver.Option{
		httpserver.WithReadHeaderTimeout(cfg.ReadHeaderTimeout.Unwrap()),
		httpserver.WithReadTimeout(cfg.ReadTimeout.Unwrap()),
		httpserver.WithWriteTimeout(cfg.WriteTimeout.Unwrap()),
		httpserver.WithIdleTimeout(cfg.IdleTimeout.Unwrap()),
		httpserver.WithShutdownTimeout(cfg.ShutdownTimeout.Unwrap()),
	}

	cert, ok, err := cfg.TLSCertificate()
	if err != nil {
		return nil, err
	} else if ok {
		opts = append(opts, httpserver.WithTLS(cert))
	}

	return httpserver.New(handler, cfg.Addr(), opts...), nil
}
