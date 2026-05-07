package log

import (
	"io"
	"log/slog"
	"os"
)

var (
	// Info logs at the info level.
	Info  = slog.Info
	// Error logs at the error level.
	Error = slog.Error
	// Warn logs at the warning level.
	Warn  = slog.Warn
	// Debug logs at the debug level.
	Debug = slog.Debug
)

var defaultHandler = NewHashHandler(
	slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug}),
)

// Init configures the default logger to write JSON to w at the given level.
func Init(w io.Writer, level slog.Level) {
	defaultHandler = NewHashHandler(
		slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level}),
	)
	slog.SetDefault(slog.New(defaultHandler))
}

func init() {
	slog.SetDefault(slog.New(defaultHandler))
}
