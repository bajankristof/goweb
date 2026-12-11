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
			ListenerConfig: ListenerConfig{
				Port:              8080,
				ReadHeaderTimeout: Duration(5 * time.Second),
				ReadTimeout:       Duration(15 * time.Second),
				WriteTimeout:      Duration(15 * time.Second),
				IdleTimeout:       Duration(60 * time.Second),
				ShutdownTimeout:   Duration(15 * time.Second),
			},
			MaxBodySize:    1 << 20,
			AllowedOrigins: []string{},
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

	pc := OIDCConfig{}
	if err := env.Parse(&pc); err != nil {
		return fmt.Errorf("parse oidc config env: %w", err)
	}

	if pc.IssuerURL.String() != "" {
		c.OIDC["default"] = pc
	}

	for name, pc := range c.OIDC {
		if pc.Timeout == 0 {
			pc.Timeout = Duration(10 * time.Second)
		}
		for i, pattern := range pc.AllowedEmails {
			pc.AllowedEmails[i] = strings.ToLower(pattern)
		}
		c.OIDC[name] = pc
	}

	return c.Validate()
}

func (c *Config) Validate() error {
	var errs []error

	if u := c.Server.PublicURL; u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		errs = append(errs, errors.New("server.public_url must be an absolute http or https url"))
	}
	errs = append(errs, c.Server.validate("server")...)

	for name, pc := range c.OIDC {
		for _, pattern := range pc.AllowedEmails {
			if _, err := path.Match(pattern, ""); err != nil || (pattern != "*" && !strings.Contains(pattern, "@")) {
				errs = append(errs, fmt.Errorf("oidc.%s.allowed_emails: invalid pattern %q", name, pattern))
			}
		}
	}

	return errors.Join(errs...)
}
