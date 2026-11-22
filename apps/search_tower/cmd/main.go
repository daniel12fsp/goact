// Package main provides the search tower application entry point.
package main

import (
	"flag"
	"os"
	"os/exec"
	"strings"

	baricons "bar/icons"
	searchtower "search_tower"
	"toolkit/apputil"
	"toolkit/log"
)

func main() {
	var logLevel, backend string
	flag.StringVar(&logLevel, "log-level", "info", "Log level: debug, info, warn, error")
	flag.StringVar(&backend, "backend", "auto", "Display backend: auto, x11, wayland, png (availability depends on build tags)")
	flag.Parse()

	ctx, cancel := apputil.ContextWithSignals()
	defer cancel()

	config := searchtower.DefaultConfig()
	historyPath, history := loadHistory()
	sources := searchtower.BuildSources(config, launchCommand)
	rt := searchtower.NewRuntimeWithCloseHandler(config, history, sources, cancel)
	defer saveHistory(historyPath, rt)

	if err := apputil.Launch(ctx, rt, apputil.LaunchConfig{
		AppName:  "search_tower",
		LogLevel: logLevel,
		Images:   baricons.NewImageProvider(),
		Runtime:  apputil.RuntimeConfig{BackendTarget: backend},
	}); err != nil {
		log.Error("search_tower: launch failed", "error", err)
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
