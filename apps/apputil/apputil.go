package apputil

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"my_bar_root/displayfactory"
	display "ui_toolkit/displayer"
	"ui_toolkit/log"
	"ui_toolkit/render"
	"ui_toolkit/ui"
)

type RuntimeConfig struct {
	BackendTarget string
	Font          string
	MonitorID     string
}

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

func NewFrameworkRuntime(provider ui.RuntimeProvider, images render.ImageProvider, cfg RuntimeConfig) (*ui.FrameworkRuntime, error) {
	deps, err := BuildFrameworkDeps(provider, images, cfg)
	if err != nil {
		return nil, err
	}

	rt, err := ui.NewFrameworkRuntime(provider, deps)
	if err != nil {
		_ = deps.Backend.Close()
		_ = deps.FontManager.Close()
		return nil, err
	}

	return rt, nil
}

func BuildFrameworkDeps(provider ui.RuntimeProvider, images render.ImageProvider, cfg RuntimeConfig) (ui.FrameworkDeps, error) {
	if provider == nil {
		return ui.FrameworkDeps{}, fmt.Errorf("runtime provider is nil")
	}

	root := provider.RuntimeRoot()
	font := firstNonEmpty(cfg.Font, extractFont(root), "DejaVu Sans Mono")
	backendTarget := firstNonEmpty(cfg.BackendTarget, extractBackendTarget(root), display.DisplayAuto)

	fonts, err := render.NewFontManager(font)
	if err != nil {
		return ui.FrameworkDeps{}, fmt.Errorf("initialize font manager: %w", err)
	}

	canvasRenderer, err := render.NewCanvasRendererWithImages(fonts, images)
	if err != nil {
		_ = fonts.Close()
		return ui.FrameworkDeps{}, fmt.Errorf("initialize canvas renderer: %w", err)
	}

	backend, err := displayfactory.NewDisplayBackend(backendTarget)
	if err != nil {
		_ = fonts.Close()
		return ui.FrameworkDeps{}, fmt.Errorf("create display backend: %w", err)
	}

	return ui.FrameworkDeps{Backend: backend, FontManager: fonts, CanvasRender: canvasRenderer}, nil
}

func extractFont(root interface{ GetProp(string) any }) string {
	if root == nil {
		return ""
	}
	if v, ok := root.GetProp("font").(string); ok && v != "" {
		return v
	}
	style, _ := root.GetProp("style").(map[string]any)
	if style == nil {
		return ""
	}
	if v, ok := style["font"].(string); ok && v != "" {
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
	if root == nil {
		return ""
	}
	if v, ok := root.GetProp("backendTarget").(string); ok && v != "" {
		return v
	}
	style, _ := root.GetProp("style").(map[string]any)
	if style == nil {
		return ""
	}
	if v, ok := style["backendTarget"].(string); ok && v != "" {
		return v
	}
	if backend, ok := style["backend"].(map[string]any); ok {
		if target, ok := backend["target"].(string); ok && target != "" {
			return target
		}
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
