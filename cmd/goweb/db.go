package main

import (
	"context"
	"errors"

	"github.com/bajankristof/goweb/platform"
	"github.com/bajankristof/goweb/sqlstore"
	"github.com/urfave/cli/v3"
)

var cmdDB = &cli.Command{
	Name:  "db",
	Usage: "Manage the database schema",
	Commands: []*cli.Command{
		{
			Name:   "migrate",
			Usage:  "Apply all pending migrations",
			Action: withDatabase((*sqlstore.DB).Migrate),
		},
		{
			Name:   "rollback",
			Usage:  "Revert the most recent migration",
			Action: withDatabase((*sqlstore.DB).Rollback),
		},
	},
}

func withDatabase(f func(*sqlstore.DB, context.Context) error) cli.ActionFunc {
	return func(ctx context.Context, cmd *cli.Command) (err error) {
		cfg, err := loadConfig(ctx, cmd)
		if err != nil {
			return err
		}

		db, err := platform.ConnectDB(ctx, cfg.Database)
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, db.Close()) }()

		return f(db, ctx)
	}
}
