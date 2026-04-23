package log

import (
	"context"
	"io"
	"log/slog"
	"os"
	"strings"
)

//nolint:gochecknoglobals // package-level logger configuration is process-wide by design
var (
	logger          *slog.Logger
	debugModuleName string
	pid             int = os.Getpid()
)

type pidHandler struct {
	slog.Handler
}

func (h *pidHandler) Handle(ctx context.Context, r slog.Record) error {
	r.AddAttrs(slog.Int("pid", pid))
	return h.Handler.Handle(ctx, r)
}

func (h *pidHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &pidHandler{Handler: h.Handler.WithAttrs(attrs)}
}

func (h *pidHandler) WithGroup(name string) slog.Handler {
	return &pidHandler{Handler: h.Handler.WithGroup(name)}
}

type moduleFilterHandler struct {
	handler     slog.Handler
	debugModule string
	baseLevel   slog.Level
}

func (h *moduleFilterHandler) Enabled(ctx context.Context, level slog.Level) bool {
	if level == slog.LevelDebug && h.debugModule != "" {
		return true
	}
	return level >= h.baseLevel
}

func (h *moduleFilterHandler) Handle(ctx context.Context, r slog.Record) error {
	if r.Level == slog.LevelDebug && h.debugModule != "" {
		if !strings.HasPrefix(r.Message, h.debugModule+":") {
			return nil
		}
	}
	return h.handler.Handle(ctx, r)
}

func (h *moduleFilterHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &moduleFilterHandler{
		handler:     h.handler.WithAttrs(attrs),
		debugModule: h.debugModule,
		baseLevel:   h.baseLevel,
	}
}

func (h *moduleFilterHandler) WithGroup(name string) slog.Handler {
	return &moduleFilterHandler{
		handler:     h.handler.WithGroup(name),
		debugModule: h.debugModule,
		baseLevel:   h.baseLevel,
	}
}

func Init(w io.Writer, level slog.Level) {
	opts := &slog.HandlerOptions{Level: level}
	baseHandler := slog.NewTextHandler(w, opts)

	pidHandler := &pidHandler{Handler: baseHandler}

	filteredHandler := &moduleFilterHandler{
		handler:     pidHandler,
		debugModule: debugModuleName,
		baseLevel:   level,
	}

	logger = slog.New(filteredHandler)
	slog.SetDefault(logger)
}

func SetDebugModule(module string) {
	debugModuleName = module
}

func Debug(msg string, args ...any) {
	if !strings.HasPrefix(msg, "font:") {
		slog.Debug(msg, args...)
	}
}

func Info(msg string, args ...any) {
	slog.Info(msg, args...)
}

func Warn(msg string, args ...any) {
	slog.Warn(msg, args...)
}

func Error(msg string, args ...any) {
	slog.Error(msg, args...)
}

func With(args ...any) *slog.Logger {
	return slog.With(args...)
}

func SetLevel(level slog.Level) {
	Init(os.Stderr, level)
}
