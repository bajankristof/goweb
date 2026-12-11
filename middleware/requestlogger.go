package middleware

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/bajankristof/goweb/slogcontext"
	chihttplog "github.com/go-chi/httplog/v3"
)

var redactedLogAttrs = []string{
	chihttplog.SchemaOTEL.RequestURL,
	chihttplog.SchemaOTEL.RequestReferer,
}

func RequestLogger(logger *slog.Logger) func(http.Handler) http.Handler {
	log := chihttplog.RequestLogger(slog.New(logRedactor{logger.Handler()}), &chihttplog.Options{
		Level:  slog.LevelInfo,
		Schema: chihttplog.SchemaOTEL,
		Skip: func(req *http.Request, _ int) bool {
			return errors.Is(req.Context().Err(), context.Canceled)
		},
	})

	return func(next http.Handler) http.Handler {
		h := log(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// The scope lets attributes added further down the chain reach the request's log line.
			h.ServeHTTP(w, r.WithContext(slogcontext.WithScope(r.Context())))
		})
	}
}

type logRedactor struct {
	slog.Handler
}

func (h logRedactor) Handle(ctx context.Context, r slog.Record) error {
	method, rest, _ := strings.Cut(r.Message, " ")
	target, rest, _ := strings.Cut(rest, " ")
	nr := slog.NewRecord(r.Time, r.Level, method+" "+redactQuery(target)+" "+rest, r.PC)

	r.Attrs(func(a slog.Attr) bool {
		for _, key := range redactedLogAttrs {
			if a.Key == key {
				a.Value = slog.StringValue(redactQuery(a.Value.String()))
			}
		}
		nr.AddAttrs(a)
		return true
	})

	return h.Handler.Handle(ctx, nr)
}

func (h logRedactor) WithAttrs(attrs []slog.Attr) slog.Handler {
	return logRedactor{h.Handler.WithAttrs(attrs)}
}

func (h logRedactor) WithGroup(name string) slog.Handler {
	return logRedactor{h.Handler.WithGroup(name)}
}

func redactQuery(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "[REDACTED]"
	}
	if u.RawQuery == "" {
		return raw
	}

	keys := slices.Sorted(maps.Keys(u.Query()))
	query := make([]string, len(keys))
	for i, key := range keys {
		query[i] = url.QueryEscape(key) + "=[REDACTED]"
	}
	u.RawQuery = strings.Join(query, "&")

	return u.String()
}
