package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"

	baricons "bar/icons"
	searchtower "my_bar_root/apps/search_tower"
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

	config := searchtower.DefaultConfig()
	historyPath, history := loadHistory()
	sources := searchtower.BuildSources(config, launchCommand)
	runtime := searchtower.NewRuntime(config, history, sources)
	defer saveHistory(historyPath, runtime)

	if err := runtime.Start(ctx); err != nil {
		log.Error("search_tower: failed to start", "error", err)
		os.Exit(1)
	}
	defer func() {
		if stopErr := runtime.Stop(); stopErr != nil {
			log.Error("search_tower: stop failed", "error", stopErr)
		}
	}()

	framework, err := ui.NewFrameworkRuntime(runtime, baricons.NewImageProvider())
	if err != nil {
		log.Error("search_tower: framework init failed", "error", err)
		os.Exit(1)
	}
	defer func() {
		if closeErr := framework.Close(); closeErr != nil {
			log.Error("search_tower: close failed", "error", closeErr)
		}
	}()

	if err := framework.Run(ctx); err != nil && err != context.Canceled {
		log.Error("search_tower: runtime failed", "error", err)
		os.Exit(1)
	}
}

func launchCommand(commandLine string) error {
	parts := strings.Fields(strings.TrimSpace(commandLine))
	if len(parts) == 0 {
		return nil
	}
	cmd := exec.Command(parts[0], parts[1:]...)
	return cmd.Start()
}

func loadHistory() (string, []searchtower.HistoryEntry) {
	path, err := searchtower.DefaultHistoryPath()
	if err != nil {
		log.Warn("search_tower: history path unavailable", "error", err)
		return "", nil
	}
	history, err := searchtower.LoadHistory(path)
	if err != nil {
		log.Warn("search_tower: history load failed", "error", err, "path", path)
		return path, nil
	}
	return path, history
}

func saveHistory(path string, runtime *searchtower.Runtime) {
	if path == "" || runtime == nil || runtime.Controller() == nil {
		return
	}
	if err := searchtower.SaveHistory(path, runtime.Controller().History()); err != nil {
		log.Warn("search_tower: history save failed", "error", err, "path", path)
	}
}
