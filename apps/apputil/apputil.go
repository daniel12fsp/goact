// Package apputil provides shared application utilities for framework runtime setup.
package apputil

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	display "toolkit/displayer"
	_ "toolkit/displayer/png" // register PNG display backend
	_ "toolkit/displayer/x11" // register X11 display backend
	"toolkit/log"
	"toolkit/render"
	"toolkit/ui"
)

// DepsBuilder abstracts construction of framework dependencies so tests can
// substitute mocks without touching real display backends or font loading.
type DepsBuilder interface {
	BuildFontManager(font string) (render.FontManager, error)
	BuildCanvasRenderer(fonts render.FontManager, images render.ImageProvider) (render.CanvasRenderer, error)
	BuildDisplayBackend(target string) (display.DisplayBackend, error)
}

type defaultDepsBuilder struct{}

func (defaultDepsBuilder) BuildFontManager(font string) (render.FontManager, error) {
	return render.NewFontManager(font)
}

func (defaultDepsBuilder) BuildCanvasRenderer(fonts render.FontManager, images render.ImageProvider) (render.CanvasRenderer, error) {
	return render.NewCanvasRendererWithImages(fonts, images)
}

func (defaultDepsBuilder) BuildDisplayBackend(target string) (display.DisplayBackend, error) {
	return display.NewDisplayBackend(target)
}

// EnsureDisplayBackendsRegistered forces linking the apputil package so its
// backend registration side-effects (blank imports) run.
func EnsureDisplayBackendsRegistered() {}

// RuntimeConfig holds configuration for the framework runtime.
type RuntimeConfig struct {
	BackendTarget string
	Font          string
	MonitorID     string
}

// ParseLogLevel converts a string log level to slog.Level.
func ParseLogLevel(level string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug, nil
	case "info", "":
		return slog.LevelInfo, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("invalid log level %q (valid: debug, info, warn, error)", level)
	}
}

// ContextWithSignals returns a context that is cancelled on SIGINT/SIGTERM/SIGHUP/SIGQUIT.
func ContextWithSignals() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	go func() {
		sig := <-sigChan
		log.Info("shutdown signal received", "signal", sig.String())
		cancel()
		signal.Stop(sigChan)
		close(sigChan)
	}()
	return ctx, cancel
}

// NewFrameworkRuntime builds dependencies and creates a FrameworkRuntime.
func NewFrameworkRuntime(provider ui.RuntimeProvider, images render.ImageProvider, cfg RuntimeConfig) (*ui.FrameworkRuntime, error) {
	return NewFrameworkRuntimeWithBuilder(provider, images, cfg, defaultDepsBuilder{})
}

// NewFrameworkRuntimeWithBuilder is like NewFrameworkRuntime but accepts a
// DepsBuilder so tests can inject mocked dependencies.
func NewFrameworkRuntimeWithBuilder(provider ui.RuntimeProvider, images render.ImageProvider, cfg RuntimeConfig, builder DepsBuilder) (*ui.FrameworkRuntime, error) {
	deps, err := BuildFrameworkDeps(provider, images, cfg, builder)
	if err != nil {
		return nil, err
	}

	rt, err := ui.NewFrameworkRuntime(provider, deps)
	if err != nil {
		if cerr := deps.Backend.Close(); cerr != nil {
			err = fmt.Errorf("%w; backend close: %w", err, cerr)
		}
		if ferr := deps.FontManager.Close(); ferr != nil {
			err = fmt.Errorf("%w; font close: %w", err, ferr)
		}
		return nil, err
	}

	return rt, nil
}

// BuildFrameworkDeps constructs the dependency bundle (backend, font manager, canvas renderer) for a FrameworkRuntime.
func BuildFrameworkDeps(provider ui.RuntimeProvider, images render.ImageProvider, cfg RuntimeConfig, builder DepsBuilder) (ui.FrameworkDeps, error) {
	if provider == nil {
		return ui.FrameworkDeps{}, fmt.Errorf("runtime provider is nil")
	}
	if builder == nil {
		return ui.FrameworkDeps{}, fmt.Errorf("deps builder is nil")
	}

	root := provider.RuntimeRoot()
	font := firstNonEmpty(cfg.Font, extractFont(root), "DejaVu Sans Mono")
	backendTarget := firstNonEmpty(cfg.BackendTarget, extractBackendTarget(root), display.DisplayAuto)

	fonts, err := builder.BuildFontManager(font)
	if err != nil {
		return ui.FrameworkDeps{}, fmt.Errorf("initialize font manager: %w", err)
	}

	canvasRenderer, err := builder.BuildCanvasRenderer(fonts, images)
	if err != nil {
		if ferr := fonts.Close(); ferr != nil {
			err = fmt.Errorf("%w; font close: %w", err, ferr)
		}
		return ui.FrameworkDeps{}, fmt.Errorf("initialize canvas renderer: %w", err)
	}

	backend, err := builder.BuildDisplayBackend(backendTarget)
	if err != nil {
		if ferr := fonts.Close(); ferr != nil {
			err = fmt.Errorf("%w; font close: %w", err, ferr)
		}
		return ui.FrameworkDeps{}, fmt.Errorf("create display backend: %w", err)
	}

	return ui.FrameworkDeps{Backend: backend, FontManager: fonts, CanvasRender: canvasRenderer}, nil
}

func extractFont(root interface{ GetProp(string) any }) string {
	if v := firstProp(root, "font"); v != "" {
		return v
	}
	style, ok := root.GetProp("style").(map[string]any)
	if !ok || style == nil {
		return ""
	}
	if v := styleStrVal(style, "font"); v != "" {
		return v
	}
	if fontCfg, ok := style["font"].(map[string]any); ok {
		if family, ok := fontCfg["family"].(string); ok && family != "" {
			return family
		}
	}
	return ""
}

func extractBackendTarget(root interface{ GetProp(string) any }) string {
	if v := firstProp(root, "backendTarget"); v != "" {
		return v
	}
	style, ok := root.GetProp("style").(map[string]any)
	if !ok || style == nil {
		return ""
	}
	if v := styleStrVal(style, "backendTarget"); v != "" {
		return v
	}
	if backend, ok := style["backend"].(map[string]any); ok {
		if target, ok := backend["target"].(string); ok && target != "" {
			return target
		}
	}
	return ""
}

func firstProp(root interface{ GetProp(string) any }, key string) string {
	if root == nil {
		return ""
	}
	v, ok := root.GetProp(key).(string)
	if ok && v != "" {
		return v
	}
	return ""
}

func styleStrVal(style map[string]any, key string) string {
	v, ok := style[key].(string)
	if ok && v != "" {
		return v
	}
	return ""
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
