package config

import (
	"crypto/ecdsa"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/bajankristof/goweb/jwt"
	"github.com/dustin/go-humanize"
)

type Duration time.Duration

func (d *Duration) UnmarshalText(text []byte) error {
	pd, err := time.ParseDuration(string(text))
	if err != nil {
		return err
	}

	*d = Duration(pd)
	return nil
}

func (d Duration) Unwrap() time.Duration {
	return time.Duration(d)
}

type PEM []byte

func (p *PEM) UnmarshalText(text []byte) error {
	if len(text) == 0 || strings.HasPrefix(string(text), "-----BEGIN") {
		*p = PEM(text)
		return nil
	}
	b, err := os.ReadFile(string(text))
	if err != nil {
		return fmt.Errorf("read pem file %q: %w", text, err)
	}
	*p = PEM(b)
	return nil
}

type ECDSAPrivateKey ecdsa.PrivateKey

func (k *ECDSAPrivateKey) UnmarshalText(text []byte) error {
	var pem PEM
	if err := pem.UnmarshalText(text); err != nil {
		return err
	}

	pk, err := jwt.ParsePrivateKeyFromPEM(pem)
	if err != nil {
		return fmt.Errorf("parse private key: %w", err)
	}

	*k = ECDSAPrivateKey(*pk)
	return nil
}

func (k *ECDSAPrivateKey) Unwrap() *ecdsa.PrivateKey {
	return (*ecdsa.PrivateKey)(k)
}

type URL url.URL

func (u *URL) String() string {
	return (*url.URL)(u).String()
}

func (u *URL) UnmarshalText(text []byte) error {
	pu, err := url.Parse(string(text))
	if err != nil {
		return err
	}

	*u = URL(*pu)
	return nil
}

func (u *URL) Unwrap() *url.URL {
	return (*url.URL)(u)
}

type ByteSize int64

func (b *ByteSize) UnmarshalText(text []byte) error {
	s, err := humanize.ParseBytes(string(text))
	if err != nil {
		return err
	}

	*b = ByteSize(s)
	return nil
}

func (b ByteSize) Int64() int64 {
	return int64(b)
}
