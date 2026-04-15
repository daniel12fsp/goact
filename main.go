package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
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

func main() {
	var debugModule string
	var debugLayout bool
	var debugRender bool
	flag.StringVar(&debugModule, "debug-module", "", "Enable debug logs for specific module (e.g., traybar, workspace)")
	flag.BoolVar(&debugLayout, "debug-layout", false, "Enable layout debug visualization")
	flag.BoolVar(&debugRender, "debug-render", false, "Output layout debug info to stdout and exit")
	flag.Parse()

	log.Init(os.Stderr, slog.LevelDebug)

	ctx, cancel := context.WithCancel(context.Background())

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Info("received interrupt signal, shutting down")
		cancel()
	}()

	cfg, err := config.LoadConfig("config/default.toml")
	if err != nil {
		log.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	if err := config.ValidateConfig(cfg); err != nil {
		log.Error("config validation failed", "error", err)
		os.Exit(1)
	}

	b := bar.New(cfg, debugLayout, debugRender)
	if err := b.Start(ctx); err != nil {
		log.Error("failed to start bar", "error", err)
		os.Exit(1)
	}

	if debugRender {
		if err := b.RunDebugRender(ctx); err != nil {
			log.Error("debug render failed", "error", err)
			b.Stop()
			os.Exit(1)
		}
		b.Stop()
		os.Exit(0)
	}
	defer b.Stop()

	if err := b.Run(ctx); err != nil && err != context.Canceled {
		log.Error("bar error", "error", err)
		os.Exit(1)
	}
}
