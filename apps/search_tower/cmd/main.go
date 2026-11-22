// Package main provides the search tower application entry point.
package main

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	searchtower "search_tower"
	"toolkit/apputil"
	"toolkit/log"
	"toolkit/tray/sni"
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
		Images:   searchtower.NewIconProvider(sni.PNGResolver{Roots: desktopIconRoots()}),
		Runtime:  apputil.RuntimeConfig{BackendTarget: backend},
	}); err != nil {
		log.Error("search_tower: launch failed", "error", err)
		os.Exit(1)
	}
}

func desktopIconRoots() []string {
	dataHome := os.Getenv("XDG_DATA_HOME")
	if dataHome == "" {
		dataHome = filepath.Join(os.Getenv("HOME"), ".local", "share")
	}
	roots := []string{filepath.Join(dataHome, "icons"), filepath.Join(os.Getenv("HOME"), ".icons")}
	dirs := os.Getenv("XDG_DATA_DIRS")
	if dirs == "" {
		dirs = "/usr/local/share:/usr/share"
	}
	for _, dir := range filepath.SplitList(dirs) {
		roots = append(roots, filepath.Join(dir, "icons"), filepath.Join(dir, "pixmaps"))
	}
	return roots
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
	// Launch the explicitly resolved executable directly, never through a shell.
	cmd := &exec.Cmd{Path: resolved, Args: append([]string{resolved}, parts[1:]...)}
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
