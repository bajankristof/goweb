package httplog

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	chihttplog "github.com/go-chi/httplog/v3"
)

const redacted = "REDACTED"

var redactedAttrs = []string{
	chihttplog.SchemaOTEL.RequestURL,
	chihttplog.SchemaOTEL.RequestReferer,
}

func RequestLogger(logger *slog.Logger) func(http.Handler) http.Handler {
	return chihttplog.RequestLogger(slog.New(redactor{logger.Handler()}), &chihttplog.Options{
		Level:  slog.LevelInfo,
		Schema: chihttplog.SchemaOTEL,
		Skip: func(req *http.Request, _ int) bool {
			return errors.Is(req.Context().Err(), context.Canceled)
		},
	})
}

type redactor struct {
	slog.Handler
}

func (h redactor) Handle(ctx context.Context, r slog.Record) error {
	method, rest, _ := strings.Cut(r.Message, " ")
	target, rest, _ := strings.Cut(rest, " ")
	nr := slog.NewRecord(r.Time, r.Level, method+" "+redactQuery(target)+" "+rest, r.PC)

	r.Attrs(func(a slog.Attr) bool {
		for _, key := range redactedAttrs {
			if a.Key == key {
				a.Value = slog.StringValue(redactQuery(a.Value.String()))
			}
		}
		nr.AddAttrs(a)
		return true
	})

	return h.Handler.Handle(ctx, nr)
}

func (h redactor) WithAttrs(attrs []slog.Attr) slog.Handler {
	return redactor{h.Handler.WithAttrs(attrs)}
}

func (h redactor) WithGroup(name string) slog.Handler {
	return redactor{h.Handler.WithGroup(name)}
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
