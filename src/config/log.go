package config

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

func Logger(level slog.Level) *slog.Logger {
	var handler slog.Handler
	var opts = &slog.HandlerOptions{}

	opts.Level = level
	if level == slog.LevelDebug {
		opts.AddSource = true
		opts.ReplaceAttr = func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.SourceKey {
				val := a.Value.Any()
				source := val.(*slog.Source)
				splitFunc := strings.Split(source.Function, "/")
				source.Function = splitFunc[len(splitFunc)-1]
				source.File = filepath.Base(source.File)
			}
			return a
		}
		handler = slog.NewTextHandler(os.Stderr, opts)
	} else {
		handler = slog.NewJSONHandler(os.Stderr, opts)
	}
	l := slog.New(handler)
	slog.SetDefault(l)
	return l
}
