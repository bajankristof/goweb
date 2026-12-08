package frontend

import (
	"bytes"
	"crypto/rand"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"strings"
)

const noncePlaceholder = "NONCEPLACEHOLDER"

//go:embed all:dist
var FS embed.FS

type Handler struct {
	fs         fs.FS
	next       http.Handler
	htmlChunks [][]byte
}

func NewHandler() (http.Handler, error) {
	sub, err := fs.Sub(FS, "dist")
	if err != nil {
		return nil, fmt.Errorf("open dist: %w", err)
	}

	html, err := fs.ReadFile(sub, "index.html")
	if errors.Is(err, fs.ErrNotExist) {
		slog.Warn("frontend not built, serving 503 for frontend routes")
		return http.HandlerFunc(notBuilt), nil
	}
	if err != nil {
		return nil, fmt.Errorf("read index.html: %w", err)
	}

	return &Handler{
		fs:         sub,
		next:       http.FileServerFS(sub),
		htmlChunks: bytes.Split(html, []byte(noncePlaceholder)),
	}, nil
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	name = strings.TrimSuffix(name, "/")
	if name == "index.html" {
		http.Redirect(w, r, "/", http.StatusFound)
	} else if info, err := fs.Stat(h.fs, name); err == nil && !info.IsDir() && !strings.HasPrefix(path.Base(name), ".") {
		h.next.ServeHTTP(w, r)
	} else {
		h.Index(w, r)
	}
}

func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	nonce := rand.Text()

	w.Header().Set("Content-Security-Policy", CSP(nonce))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	for i, chunk := range h.htmlChunks {
		if i > 0 {
			w.Write([]byte(nonce))
		}

		w.Write(chunk)
	}
}

func notBuilt(w http.ResponseWriter, _ *http.Request) {
	http.Error(w, http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
}

func CSP(nonce string) string {
	return "default-src 'self'; " +
		"script-src 'self' 'nonce-" + nonce + "'; " +
		"style-src 'self' 'nonce-" + nonce + "'; " +
		"img-src 'self' data:; " +
		"connect-src 'self'; " +
		"manifest-src 'self'; " +
		"worker-src 'self'; " +
		"frame-src 'none'; " +
		"frame-ancestors 'none'; " +
		"object-src 'none'; " +
		"base-uri 'self'; " +
		"form-action 'self';"
}
