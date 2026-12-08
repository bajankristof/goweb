package config

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/bajankristof/goweb/slogcontext"
	"github.com/lmittmann/tint"
)

type LogConfig struct {
	Level  slog.Level `toml:"level" env:"LOG_LEVEL"`
	Format LogFormat  `toml:"format" env:"LOG_FORMAT"`
}

func (c *LogConfig) Handler() slog.Handler {
	var handler slog.Handler

	switch c.Format {
	case LogFormatColor:
		handler = tint.NewHandler(os.Stderr, &tint.Options{Level: c.Level})
	case LogFormatJSON:
		handler = slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: c.Level})
	default:
		handler = slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: c.Level})
	}

	return slogcontext.NewHandler(handler)
}

type LogFormat string

const (
	LogFormatText  LogFormat = "text"
	LogFormatColor LogFormat = "color"
	LogFormatJSON  LogFormat = "json"
)

func (f *LogFormat) UnmarshalText(text []byte) error {
	switch LogFormat(text) {
	case LogFormatText, LogFormatColor, LogFormatJSON:
		*f = LogFormat(text)
		return nil
	default:
		return fmt.Errorf("invalid log format %q", text)
	}
}
