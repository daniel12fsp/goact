// Package main provides the search tower application entry point.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"

	baricons "bar/icons"
	"ui_toolkit_root/apps/apputil"
	searchtower "ui_toolkit_root/apps/search_tower"
	"toolkit/log"
)

func main() {
	var logLevel string
	flag.StringVar(&logLevel, "log-level", "info", "Log level: debug, info, warn, error")
	flag.Parse()

	level, err := apputil.ParseLogLevel(logLevel)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid startup options: %v\n", err)
		os.Exit(1)
	}
	log.Init(os.Stderr, level)

	ctx, cancel := apputil.ContextWithSignals()
	defer cancel()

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

	framework, err := apputil.NewFrameworkRuntime(runtime, baricons.NewImageProvider(), apputil.RuntimeConfig{})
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
	cleaned := strings.TrimSpace(commandLine)
	parts := strings.Fields(cleaned)
	if len(parts) == 0 {
		return nil
	}
	resolved, err := exec.LookPath(parts[0])
	if err != nil {
		return err
	}
	//nolint:gosec // command resolved via LookPath; launcher by design
	cmd := exec.Command(resolved, parts[1:]...)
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
