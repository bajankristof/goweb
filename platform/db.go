package platform

import (
	"context"
	"fmt"

	"github.com/bajankristof/goweb/config"
	"github.com/bajankristof/goweb/sqlstore"
)

func ConnectDB(ctx context.Context, cfg config.DatabaseConfig) (*sqlstore.DB, error) {
	db, err := sqlstore.Connect(
		ctx,
		cfg.URL.Unwrap(),
		sqlstore.WithMigrationAttempts(cfg.MigrationAttempts),
		sqlstore.WithMigrationRetryDelay(cfg.MigrationRetryDelay.Unwrap()),
	)
	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}

	return db, nil
}
