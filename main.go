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
	_ "my_bar/internal/module/battery"
	_ "my_bar/internal/module/cpu"
	_ "my_bar/internal/module/datetime"
	_ "my_bar/internal/module/disk"
	_ "my_bar/internal/module/microphone"
	_ "my_bar/internal/module/ram"
	_ "my_bar/internal/module/space"
	_ "my_bar/internal/module/traybar"
	_ "my_bar/internal/module/volume"
	_ "my_bar/internal/module/workspace"
)

const defaultConfigPath = "config/default.toml"

func resolveConfigPath(configPath, theme string) (string, error) {
	if configPath != "" {
		return configPath, nil
	}

	if theme == "" {
		return defaultConfigPath, nil
	}

	switch strings.ToLower(strings.TrimSpace(theme)) {
	case "modern":
		return "config/themes/modern.toml", nil
	case "minimalist":
		return "config/themes/minimalist.toml", nil
	case "random":
		return "config/themes/random.toml", nil
	case "obsidian":
		return "config/themes/obsidian.toml", nil
	case "steel":
		return "config/themes/steel.toml", nil
	case "ember":
		return "config/themes/ember.toml", nil
	default:
		return "", fmt.Errorf("invalid theme %q (valid: modern, minimalist, random, obsidian, steel, ember)", theme)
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
	flag.StringVar(&debugModule, "debug-module", "", "Enable debug logs for specific module (e.g., traybar, workspace)")
	flag.BoolVar(&debugLayout, "debug-layout", false, "Enable layout debug visualization")
	flag.BoolVar(&debugRender, "debug-render", false, "Output layout debug info to stdout and exit")
	flag.StringVar(&debugImagePath, "debug-image", "", "Write debug render PNG to path")
	flag.IntVar(&debugWidth, "debug-width", 0, "Debug render width in pixels (default uses surface width or 1920)")
	flag.BoolVar(&headlessRender, "headless-render", false, "Render debug output without display backend")
	flag.StringVar(&configPath, "config", "", "Path to config TOML file (overrides -theme)")
	flag.StringVar(&theme, "theme", "", "Theme preset: modern, minimalist, random, obsidian, steel, or ember")
	flag.Parse()

	if debugImagePath != "" || headlessRender {
		debugRender = true
	}

	log.Init(os.Stderr, slog.LevelDebug)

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

	if debugRender {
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
