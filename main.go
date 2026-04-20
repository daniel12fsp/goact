package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"my_bar/internal/bar"
	"my_bar/internal/config"
	"my_bar/internal/log"
	"my_bar/internal/sysutil"
	"my_bar/internal/ui_toolkit/ui"
)

func buildRuntimeConfig() *config.Config {
	return &config.Config{
		Bar: config.BarConfig{
			Display:        "x11",
			Position:       "bottom",
			Height:         30,
			Font:           "FiraCode Nerd Font",
			JustifyContent: "space-between",
			AlignItems:     "center",
			MaxUpdateHz:    30,
			TrayEnabled:    false,
			TrayWidth:      100,
			TrayPosition:   "right",
		},
		Theme: config.DefaultThemeConfig(),
		UI: config.UIConfig{
			Enabled: true,
			Height:  30,
		},
	}
}

func parseLogLevel(level string) (slog.Level, error) {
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

func main() {
	os.Exit(run())
}

func run() int {
	var logLevel string
	flag.StringVar(&logLevel, "log-level", "info", "Log level: debug, info, warn, error")
	flag.Parse()

	level, err := parseLogLevel(logLevel)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid startup options: %v\n", err)
		return 1
	}

	log.SetDebugModule("")
	log.Init(os.Stderr, level)

	instanceLock, err := sysutil.AcquireInstanceLock("my_bar")
	if err != nil {
		log.Error("startup blocked", "error", err)
		log.Error("disable i3bar/polybar tray feature", "hint", "my_bar fully supports traybar")
		return 1
	}
	defer func() {
		if releaseErr := instanceLock.Release(); releaseErr != nil {
			log.Warn("failed to release instance lock", "error", releaseErr)
		}
	}()

	cfg := buildRuntimeConfig()
	b := bar.New(cfg, false, false)
	if err := b.Start(context.Background()); err != nil {
		log.Error("start failed", "error", err)
		return 1
	}
	defer b.Stop()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	rt, err := ui.NewFrameworkRuntime(b)
	if err != nil {
		log.Error("framework runtime init failed", "error", err)
		return 1
	}
	defer rt.Close()

	renderTree, err := b.Render(ctx)
	if renderTree == nil || renderTree.Root == nil {
		log.Error("render failed", "error", "nil render tree")
		return 1
	}

	log.Info("dsl render complete", "root_type", renderTree.Root.Type, "children", len(renderTree.Root.Children), "log_level", strings.ToLower(logLevel))

	if err := rt.Run(ctx); err != nil && err != context.Canceled {
		log.Error("framework runtime failed", "error", err)
		return 1
	}
	return 0
}
