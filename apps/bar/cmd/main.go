package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	barpkg "bar"
	"bar/components/traybar"
	baricons "bar/icons"
	"my_bar_root/apps/apputil"
	"ui_toolkit/log"
	"ui_toolkit/monitor"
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

	monitors, err := monitor.GetMonitors()
	if err == nil && len(monitors) > 0 {
		barMonitors := make([]barpkg.MonitorInfo, len(monitors))
		for i, m := range monitors {
			barMonitors[i] = barpkg.MonitorInfo{
				ID:      m.ID,
				Name:    m.Name,
				X:       m.X,
				Y:       m.Y,
				Width:   m.Width,
				Height:  m.Height,
				Primary: m.Primary,
				Scale:   m.Scale,
			}
		}
		barpkg.SetMonitorInfos(barMonitors)
	}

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

	ctx, cancel := apputil.ContextWithSignals()
	defer cancel()

	b := barpkg.New(nil, false, false)
	if err := b.Start(ctx); err != nil {
		log.Error("failed to start modules", "error", err)
		os.Exit(1)
	}

	rt, err := apputil.NewFrameworkRuntime(b, baricons.NewImageProvider(), apputil.RuntimeConfig{})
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
