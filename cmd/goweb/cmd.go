package main

import (
	"context"
	"log/slog"

	"github.com/bajankristof/goweb"
	"github.com/bajankristof/goweb/config"
	"github.com/bajankristof/goweb/httpapi/cookieutil"
	"github.com/urfave/cli/v3"
)

const (
	flagConfig      = "config"
	flagAliasConfig = "c"
)

var cmd = &cli.Command{
	Name:    "goweb",
	Version: goweb.Version,
	Flags: []cli.Flag{
		&cli.StringSliceFlag{
			Name:    flagConfig,
			Aliases: []string{flagAliasConfig},
			Usage:   "Path to configuration file(s)",
			Value:   []string{"goweb.toml"},
		},
	},
	Commands: []*cli.Command{
		cmdServe,
		cmdDB,
		cmdHealthcheck,
	},
}

func loadConfig(ctx context.Context, cmd *cli.Command) (*config.Config, error) {
	cfg, err := config.Load(ctx, cmd.StringSlice(flagConfig)...)
	if err != nil {
		return nil, err
	}

	slog.SetDefault(slog.New(cfg.Log.Handler()))
	cookieutil.SetDefaultPolicy(cookieutil.Policy{Secure: cfg.Server.IsSecure()})

	return cfg, nil
}
