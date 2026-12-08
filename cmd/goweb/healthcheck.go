package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"time"

	"github.com/bajankristof/goweb/config"
	"github.com/urfave/cli/v3"
)

const (
	flagURL     = "url"
	flagTimeout = "timeout"
)

var cmdHealthcheck = &cli.Command{
	Name:  "healthcheck",
	Usage: "Check the health of a running server",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:  flagURL,
			Usage: "Base URL of the server, defaults to the configured address",
		},
		&cli.DurationFlag{
			Name:  flagTimeout,
			Usage: "Maximum time to wait for a response",
			Value: 5 * time.Second,
		},
	},
	Action: healthcheck,
}

func healthcheck(ctx context.Context, cmd *cli.Command) error {
	base := cmd.String(flagURL)
	if base == "" {
		cfg, err := loadConfig(ctx, cmd)
		if err != nil {
			return err
		}
		base = "http://" + localAddr(cfg.Server)
	}

	u, err := url.JoinPath(base, "healthz")
	if err != nil {
		return fmt.Errorf("build healthcheck url: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, cmd.Duration(flagTimeout))
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return fmt.Errorf("create healthcheck request: %w", err)
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("check health: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return fmt.Errorf("check health: unexpected status %s", res.Status)
	}

	return nil
}

func localAddr(cfg config.ServerConfig) string {
	host := cfg.Host
	if ip, err := netip.ParseAddr(host); host == "" || (err == nil && ip.IsUnspecified()) {
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, strconv.Itoa(cfg.Port))
}
