package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"my_bar/internal/bar"
	"my_bar/internal/config"
	"my_bar/internal/log"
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
	var logLevel string
	flag.StringVar(&logLevel, "log-level", "info", "Log level: debug, info, warn, error")
	flag.Parse()

	level, err := parseLogLevel(logLevel)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid startup options: %v\n", err)
		os.Exit(1)
	}

	log.SetDebugModule("")
	log.Init(os.Stderr, level)

	cfg := buildRuntimeConfig()
	b := bar.New(cfg, false, false)
	if err := b.Start(context.Background()); err != nil {
		log.Error("start failed", "error", err)
		os.Exit(1)
	}
	defer b.Stop()

	renderTree, err := b.Render(context.Background())
	if renderTree == nil || renderTree.Root == nil {
		log.Error("render failed", "error", "nil render tree")
		os.Exit(1)
	}

	log.Info("dsl render complete", "root_type", renderTree.Root.Type, "children", len(renderTree.Root.Children), "log_level", strings.ToLower(logLevel))
}
