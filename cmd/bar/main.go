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

	barpkg "my_bar/internal/bar"
	"my_bar/internal/bar/components/traybar"
	baricons "my_bar/internal/bar/icons"
	"my_bar/internal/log"

	"my_bar/internal/ui_toolkit/ui"
)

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
	log.Init(os.Stderr, level)

	_ = barpkg.RemoveStaleLock("my_bar")
	_ = traybar.RemoveStaleSocket(traybar.SocketPath)

	instanceLock, err := barpkg.AcquireInstanceLock("my_bar")
	if err != nil {
		log.Error("startup: another my_bar instance is running", "error", err)
		log.Warn("traybar feature disabled - another instance owns the lock")
	}
	defer func() {
		if releaseErr := instanceLock.Release(); releaseErr != nil {
			log.Warn("failed to release instance lock", "error", releaseErr)
		}
	}()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	go func() {
		sig := <-sigChan
		log.Info("shutdown signal received", "signal", sig.String())
		cancel()
	}()

	b := barpkg.New(nil, false, false)
	if err := b.Start(ctx); err != nil {
		log.Error("failed to start modules", "error", err)
		os.Exit(1)
	}

	rt, err := ui.NewFrameworkRuntime(b, baricons.NewImageProvider())
	if err != nil {
		log.Error("framework runtime init failed", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := rt.Close(); err != nil {
			log.Error("close failed", "error", err)
		}
	}()
	defer func() {
		if err := b.Stop(); err != nil {
			log.Error("stop failed", "error", err)
		}
	}()

	renderTree, err := b.Render(ctx)
	if err != nil {
		log.Error("render failed", "error", err)
		os.Exit(1)
	}
	if renderTree == nil || renderTree.Root == nil {
		log.Error("render failed", "error", "nil render tree")
		os.Exit(1)
	}

	log.Info("dsl render complete", "root_type", renderTree.Root.Type, "children", len(renderTree.Root.Children), "log_level", strings.ToLower(logLevel))

	if err := rt.Run(ctx); err != nil && err != context.Canceled {
		log.Error("framework runtime failed", "error", err)
		os.Exit(1)
	}
}
