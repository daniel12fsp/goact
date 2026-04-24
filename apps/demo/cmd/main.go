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

	baricons "bar/icons"
	"my_bar_root/apps/demo"
	"ui_toolkit/log"
	"ui_toolkit/ui"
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

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	go func() {
		<-sigChan
		cancel()
	}()

	runtime := demo.NewRuntime(cancel)
	if err := runtime.Start(ctx); err != nil {
		log.Error("demo: failed to start", "error", err)
		os.Exit(1)
	}
	defer func() {
		if stopErr := runtime.Stop(); stopErr != nil {
			log.Error("demo: stop failed", "error", stopErr)
		}
	}()

	framework, err := ui.NewFrameworkRuntime(runtime, baricons.NewImageProvider())
	if err != nil {
		log.Error("demo: framework init failed", "error", err)
		os.Exit(1)
	}
	defer func() {
		if closeErr := framework.Close(); closeErr != nil {
			log.Error("demo: close failed", "error", closeErr)
		}
	}()

	if err := framework.Run(ctx); err != nil && err != context.Canceled {
		log.Error("demo: runtime failed", "error", err)
		os.Exit(1)
	}
}
