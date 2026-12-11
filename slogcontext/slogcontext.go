package slogcontext

import (
	"context"
	"log/slog"
	"slices"
	"sync"
)

type handler struct {
	inner slog.Handler
}

func NewHandler(h slog.Handler) slog.Handler {
	return &handler{inner: h}
}

func (h *handler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}

func (h *handler) Handle(ctx context.Context, r slog.Record) error {
	if args, ok := ctx.Value(argsKey{}).([]any); ok {
		r.Add(args...)
	}
	if s, ok := ctx.Value(scopeKey{}).(*scope); ok {
		r.Add(s.snapshot()...)
	}

	return h.inner.Handle(ctx, r)
}

func (h *handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &handler{inner: h.inner.WithAttrs(attrs)}
}

func (h *handler) WithGroup(name string) slog.Handler {
	return &handler{inner: h.inner.WithGroup(name)}
}

type argsKey struct{}

type injectable[T any] interface {
	Context() context.Context
	WithContext(context.Context) T
}

type scope struct {
	mu   sync.Mutex
	args []any
}

func (s *scope) add(args []any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.args = append(s.args, args...)
}

func (s *scope) snapshot() []any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.args)
}

type scopeKey struct{}

func WithScope(ctx context.Context) context.Context {
	return context.WithValue(ctx, scopeKey{}, &scope{})
}

func With(ctx context.Context, args ...any) context.Context {
	if s, ok := ctx.Value(scopeKey{}).(*scope); ok {
		s.add(args)
		return ctx
	}

	a, ok := ctx.Value(argsKey{}).([]any)
	if !ok {
		a = []any{}
	}

	a = append(slices.Clip(a), args...)

	return context.WithValue(ctx, argsKey{}, a)
}

func Inject[T any](i injectable[T], args ...any) T {
	ctx := With(i.Context(), args...)
	return i.WithContext(ctx)
}
