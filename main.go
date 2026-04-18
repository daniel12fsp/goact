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
	_ "my_bar/internal/bar_components/battery"
	_ "my_bar/internal/bar_components/cpu"
	_ "my_bar/internal/bar_components/datetime"
	_ "my_bar/internal/bar_components/disk"
	_ "my_bar/internal/bar_components/microphone"
	_ "my_bar/internal/bar_components/ram"
	_ "my_bar/internal/bar_components/space"
	_ "my_bar/internal/bar_components/traybar"
	_ "my_bar/internal/bar_components/volume"
	_ "my_bar/internal/bar_components/workspace"
)

const defaultConfigPath = "config/default.toml"

func resolveConfigPath(configPath, theme string) (string, error) {
	if configPath != "" {
		return configPath, nil
	}

	if strings.TrimSpace(theme) == "" {
		return defaultConfigPath, nil
	}

	return strings.TrimSpace(theme), nil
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
	var debugModule string
	var debugLayout bool
	var debugRender bool
	var debugImagePath string
	var debugWidth int
	var headlessRender bool
	var configPath string
	var theme string
	var logLevel string
	flag.StringVar(&debugModule, "debug-module", "", "Enable debug logs for specific module (e.g., traybar, workspace)")
	flag.BoolVar(&debugLayout, "debug-layout", false, "Enable layout debug visualization")
	flag.BoolVar(&debugRender, "debug-render", false, "Output layout debug info to stdout and exit")
	flag.StringVar(&debugImagePath, "debug-image", "", "Write debug render PNG to path")
	flag.IntVar(&debugWidth, "debug-width", 0, "Debug render width in pixels (default uses surface width or 1920)")
	flag.BoolVar(&headlessRender, "headless-render", false, "Render debug output without display backend")
	flag.StringVar(&configPath, "config", "", "Path to config TOML file (overrides -theme)")
	flag.StringVar(&theme, "theme", "", "Path to theme TOML file (overridden by -config)")
	flag.StringVar(&logLevel, "log-level", "info", "Log level: debug, info, warn, error")
	flag.Parse()

	renderOnce := debugRender || debugImagePath != "" || headlessRender

	level, err := parseLogLevel(logLevel)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid startup options: %v\n", err)
		os.Exit(1)
	}

	log.SetDebugModule(strings.TrimSpace(debugModule))
	log.Init(os.Stderr, level)

	ctx, cancel := context.WithCancel(context.Background())

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Info("received interrupt signal, shutting down")
		cancel()
	}()

	resolvedConfigPath, err := resolveConfigPath(configPath, theme)
	if err != nil {
		log.Error("invalid startup options", "error", err)
		os.Exit(1)
	}

	cfg, err := config.LoadConfig(resolvedConfigPath)
	if err != nil {
		log.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	if err := config.ValidateConfig(cfg); err != nil {
		log.Error("config validation failed", "error", err)
		os.Exit(1)
	}

	b := bar.New(cfg, debugLayout, debugRender)
	b.SetDebugImagePath(debugImagePath)
	b.SetDebugWidth(debugWidth)

	if renderOnce {
		if headlessRender {
			if err := b.StartHeadless(); err != nil {
				log.Error("failed to start headless render", "error", err)
				os.Exit(1)
			}
		} else {
			if err := b.Start(ctx); err != nil {
				log.Error("failed to start bar", "error", err)
				os.Exit(1)
			}
		}

		if err := b.RunDebugRender(ctx); err != nil {
			log.Error("debug render failed", "error", err)
			b.Stop()
			os.Exit(1)
		}
		b.Stop()
		os.Exit(0)
	}

	if err := b.Start(ctx); err != nil {
		log.Error("failed to start bar", "error", err)
		os.Exit(1)
	}
	defer b.Stop()

	if err := b.Run(ctx); err != nil && err != context.Canceled {
		log.Error("bar error", "error", err)
		os.Exit(1)
	}
}
