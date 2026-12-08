package config

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"os"
	"path"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/caarlos0/env/v11"
)

type Config struct {
	Log      LogConfig             `toml:"log"`
	Server   ServerConfig          `toml:"server"`
	Database DatabaseConfig        `toml:"database"`
	Auth     AuthConfig            `toml:"auth"`
	JWT      JWTConfig             `toml:"jwt"`
	OIDC     map[string]OIDCConfig `toml:"oidc" env:"-"`
}

func Default() *Config {
	return &Config{
		Log: LogConfig{
			Level:  slog.LevelInfo,
			Format: LogFormatText,
		},
		Server: ServerConfig{
			Host:            "",
			Port:            8080,
			ReadTimeout:     Duration(15 * time.Second),
			WriteTimeout:    Duration(15 * time.Second),
			IdleTimeout:     Duration(60 * time.Second),
			ShutdownTimeout: Duration(15 * time.Second),
			MaxBodySize:     1 << 20,
			AllowedOrigins:  []string{},
			TrustedProxies: []netip.Prefix{
				netip.MustParsePrefix("127.0.0.1/32"),
				netip.MustParsePrefix("::1/128"),
			},
		},
		Database: DatabaseConfig{
			AutoMigrate:         true,
			MigrationAttempts:   3,
			MigrationRetryDelay: Duration(5 * time.Second),
		},
		Auth: AuthConfig{
			SessionIdleTimeout: Duration(30 * 24 * time.Hour),
			SessionMaxAge:      Duration(90 * 24 * time.Hour),
		},
		OIDC: make(map[string]OIDCConfig),
	}
}

func Load(ctx context.Context, paths ...string) (*Config, error) {
	cfg := Default()
	if err := cfg.Load(ctx, paths...); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) Load(ctx context.Context, paths ...string) error {
	for _, path := range paths {
		_, err := toml.DecodeFile(path, c)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("load config file %s: %w", path, err)
		}
	}

	if err := env.Parse(c); err != nil {
		return fmt.Errorf("parse config env: %w", err)
	}

	idpc := OIDCConfig{}
	if err := env.Parse(&idpc); err != nil {
		return fmt.Errorf("parse oidc config env: %w", err)
	}

	if idpc.IssuerURL.String() != "" {
		c.OIDC["default"] = idpc
	}

	for name, idpc := range c.OIDC {
		if idpc.Timeout == 0 {
			idpc.Timeout = Duration(10 * time.Second)
		}
		for i, pattern := range idpc.AllowedEmails {
			idpc.AllowedEmails[i] = strings.ToLower(pattern)
		}
		c.OIDC[name] = idpc
	}

	return nil
}

func (c *Config) Validate() error {
	var errs []error

	if u := c.Server.PublicURL; u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		errs = append(errs, errors.New("server.public_url must be an absolute http or https url"))
	}

	for name, idpc := range c.OIDC {
		for _, pattern := range idpc.AllowedEmails {
			if _, err := path.Match(pattern, ""); err != nil || (pattern != "*" && !strings.Contains(pattern, "@")) {
				errs = append(errs, fmt.Errorf("oidc.%s.allowed_emails: invalid pattern %q", name, pattern))
			}
		}
	}

	return errors.Join(errs...)
}
