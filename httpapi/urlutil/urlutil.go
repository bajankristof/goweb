package urlutil

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/bajankristof/trustedproxy"
)

func Absolute(publicURL *url.URL, r *http.Request, path string) string {
	if publicURL != nil && publicURL.Host != "" {
		return publicURL.JoinPath(path).String()
	}

	scheme := "http"
	if trustedproxy.IsSecure(r) {
		scheme = "https"
	}

	return (&url.URL{Scheme: scheme, Host: r.Host, Path: path}).String()
}

func SafePath(path, fallback string) string {
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || strings.HasPrefix(path, "/\\") {
		return fallback
	}

	u, err := url.Parse(path)
	if err != nil || u.Scheme != "" || u.Host != "" {
		return fallback
	}

	return u.RequestURI()
}
