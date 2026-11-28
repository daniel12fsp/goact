// Package main provides the search tower application entry point.
package main

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"toolkit/flux"

	searchtower "search_tower"
	"toolkit/apputil"
	"toolkit/log"
	"toolkit/tray/sni"
)

func main() {
	started := time.Now()
	var logLevel, backend string
	var fallbackIcons bool
	flag.BoolVar(&fallbackIcons, "fallback-icons", false, "Skip icon discovery to diagnose startup latency")
	flag.StringVar(&logLevel, "log-level", "info", "Log level: debug, info, warn, error")
	flag.StringVar(&backend, "backend", "auto", "Display backend: auto, x11, wayland, png (availability depends on build tags)")
	flag.Parse()
	level, err := apputil.ParseLogLevel(logLevel)
	if err != nil {
		log.Error("search_tower: invalid log level", "error", err)
		os.Exit(1)
	}
	log.Init(os.Stderr, level)

	ctx, cancel := apputil.ContextWithSignals()
	defer cancel()

	config := searchtower.DefaultConfig()
	historyStarted := time.Now()
	historyPath, history := loadHistory()
	log.Info("search_tower: history loaded", "elapsed", time.Since(historyStarted))
	var repository searchtower.EntryRepository
	if path, err := searchtower.DefaultIndexPath(); err != nil {
		log.Warn("search_tower: index path unavailable", "error", err)
	} else {
		repository = searchtower.SQLiteRepository{Path: path}
		log.Debug("search_tower: index path", "path", path)
	}
	rt := searchtower.NewCachedRuntime(ctx, config, history, searchtower.IndexDependencies{
		Repository: repository, Scanner: searchtower.FilesystemScanner{}, Launcher: launchCommand,
	}, cancel)
	defer saveHistory(historyPath, rt)
	var resolver searchtower.ContextIconResolver = sni.PNGResolver{Roots: desktopIconRoots()}
	if fallbackIcons {
		resolver = nil
	}
	images := searchtower.NewAsyncIconProvider(ctx, resolver, func() { rt.FluxStore().Dispatch(flux.Action{Type: flux.ActionInvalidate}) })
	defer images.Stop()
	log.Info("search_tower: startup prepared", "elapsed", time.Since(started), "fallback_icons", fallbackIcons)

	if err := apputil.Launch(ctx, rt, apputil.LaunchConfig{
		AppName:  "search_tower",
		LogLevel: logLevel,
		Images:   images,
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
