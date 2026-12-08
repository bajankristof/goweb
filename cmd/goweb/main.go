package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	var err error

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	errs := make(chan error, 1)
	go func() {
		errs <- cmd.Run(ctx, os.Args)
	}()

	select {
	case <-ctx.Done():
		slog.DebugContext(ctx, "interrupted, bye now...")
		cancel()
		<-errs
		err = ctx.Err()
	case err = <-errs:
	}

	if err != nil && !errors.Is(err, context.Canceled) {
		slog.ErrorContext(ctx, "fatal error", "err", err)
		os.Exit(1)
	}
}
