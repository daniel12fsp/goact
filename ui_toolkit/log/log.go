package log

import (
	"io"
	"log/slog"
	"os"
)

var (
	Info  = slog.Info
	Error = slog.Error
	Warn  = slog.Warn
	Debug = slog.Debug
)

var defaultHandler = slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug})

func Init(w io.Writer, level slog.Level) {
	defaultHandler = slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level})
	slog.SetDefault(slog.New(defaultHandler))
}

func init() {
	slog.SetDefault(slog.New(defaultHandler))
}
