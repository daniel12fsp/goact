package log

import (
	"log/slog"
	"os"
)

var (
	Info  = slog.Info
	Error = slog.Error
	Warn  = slog.Warn
	Debug = slog.Debug
)

func init() {
	handler := slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug})
	slog.SetDefault(slog.New(handler))
}
