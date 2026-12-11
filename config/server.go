package config

import (
	"net/netip"
)

type ServerConfig struct {
	ListenerConfig
	PublicURL      URL            `toml:"public_url" env:"PUBLIC_URL"`
	MaxBodySize    ByteSize       `toml:"max_body_size" env:"-"`
	AllowedOrigins []string       `toml:"allowed_origins" env:"-" envSeparator:","`
	TrustedProxies []netip.Prefix `toml:"trusted_proxies" env:"-"`
}

func (c ServerConfig) IsSecure() bool {
	return c.PublicURL.Scheme == "https"
}
