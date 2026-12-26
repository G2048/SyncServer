package config

import (
	"log/slog"
	"os"
)

func Logger(level slog.Level) *slog.Logger {
	var handler slog.Handler
	var opts = &slog.HandlerOptions{}

	opts.Level = level
	if level == slog.LevelDebug {
		opts.AddSource = true
		handler = slog.NewTextHandler(os.Stderr, opts)
	} else {

		handler = slog.NewJSONHandler(os.Stderr, opts)
	}
	l := slog.New(handler)
	slog.SetDefault(l)
	return l
}
