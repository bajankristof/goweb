package config

import (
	"crypto/tls"
	"fmt"
	"net"
	"strconv"
)

type ListenerConfig struct {
	Host              string   `toml:"host" env:"HOST"`
	Port              int      `toml:"port" env:"PORT"`
	TLSCert           PEM      `toml:"tls_cert" env:"TLS_CERT"`
	TLSKey            PEM      `toml:"tls_key" env:"TLS_KEY"`
	ReadHeaderTimeout Duration `toml:"read_header_timeout" env:"-"`
	ReadTimeout       Duration `toml:"read_timeout" env:"-"`
	WriteTimeout      Duration `toml:"write_timeout" env:"-"`
	IdleTimeout       Duration `toml:"idle_timeout" env:"-"`
	ShutdownTimeout   Duration `toml:"shutdown_timeout" env:"-"`
}

func (c ListenerConfig) Addr() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

func (c ListenerConfig) TLSCertificate() (tls.Certificate, bool, error) {
	if len(c.TLSCert) == 0 && len(c.TLSKey) == 0 {
		return tls.Certificate{}, false, nil
	}
	cert, err := tls.X509KeyPair(c.TLSCert, c.TLSKey)
	if err != nil {
		return tls.Certificate{}, false, fmt.Errorf("load tls certificate: %w", err)
	}
	return cert, true, nil
}

func (c ListenerConfig) validate(prefix string) []error {
	if (len(c.TLSCert) == 0) != (len(c.TLSKey) == 0) {
		return []error{fmt.Errorf("%s.tls_cert and %s.tls_key must be set together", prefix, prefix)}
	}
	if _, _, err := c.TLSCertificate(); err != nil {
		return []error{fmt.Errorf("%s.tls_cert: %w", prefix, err)}
	}
	return nil
}
