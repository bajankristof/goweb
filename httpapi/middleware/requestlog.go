package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-chi/httplog/v3"
)

const redacted = "REDACTED"

var redactedKeys = []string{
	httplog.SchemaOTEL.RequestURL,
	httplog.SchemaOTEL.RequestReferer,
}

func RequestLogger(logger *slog.Logger) func(http.Handler) http.Handler {
	return httplog.RequestLogger(slog.New(redactHandler{logger.Handler()}), &httplog.Options{
		Level:  slog.LevelInfo,
		Schema: httplog.SchemaOTEL,
		Skip: func(req *http.Request, _ int) bool {
			return errors.Is(req.Context().Err(), context.Canceled)
		},
	})
}

type redactHandler struct {
	slog.Handler
}

func (h redactHandler) Handle(ctx context.Context, r slog.Record) error {
	method, rest, _ := strings.Cut(r.Message, " ")
	target, rest, _ := strings.Cut(rest, " ")
	nr := slog.NewRecord(r.Time, r.Level, method+" "+redactQuery(target)+" "+rest, r.PC)

	r.Attrs(func(a slog.Attr) bool {
		for _, key := range redactedKeys {
			if a.Key == key {
				a.Value = slog.StringValue(redactQuery(a.Value.String()))
			}
		}
		nr.AddAttrs(a)
		return true
	})

	return h.Handler.Handle(ctx, nr)
}

func (h redactHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return redactHandler{h.Handler.WithAttrs(attrs)}
}

func (h redactHandler) WithGroup(name string) slog.Handler {
	return redactHandler{h.Handler.WithGroup(name)}
}

func redactQuery(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return redacted
	}
	if u.RawQuery == "" {
		return raw
	}

	q := u.Query()
	for key := range q {
		q[key] = []string{redacted}
	}
	u.RawQuery = q.Encode()

	return u.String()
}
