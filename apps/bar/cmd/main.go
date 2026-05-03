package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"

	barpkg "bar"
	"bar/components/traybar"
	baricons "bar/icons"
	"my_bar_root/apps/apputil"
	"ui_toolkit/log"
	"ui_toolkit/monitor"
	uicomponents "ui_toolkit/ui/components"
)

type barInstance struct {
	bar     *barpkg.Bar
	runtime interface {
		Run(context.Context) error
		Close() error
	}
}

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
		log.Error("startup: refusing to run second instance; stop existing my_bar first")
		os.Exit(1)
	}
	defer func() {
		if releaseErr := instanceLock.Release(); releaseErr != nil {
			log.Warn("failed to release instance lock", "error", releaseErr)
		}
	}()

	ctx, cancel := context.WithCancel(context.Background())
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	go func() {
		sig := <-sigChan
		log.Info("shutdown signal received", "signal", sig.String())
		cancel()
		signal.Stop(sigChan)
		close(sigChan)
	}()

	var wg sync.WaitGroup
	instances := make([]barInstance, 0, len(monitors))

	for _, m := range monitors {
		monitorID := m.ID
		isPrimary := m.Primary

		log.Info("bar creation",
			"monitorID", monitorID,
			"isPrimary", isPrimary,
			"pos", fmt.Sprintf("%dx%d+%d+%d", m.Width, m.Height, m.X, m.Y),
		)

		b := barpkg.NewForMonitor(monitorID, nil, false, false)
		moduleNames := collectModuleNames(b)
		log.Info("render tree modules", "monitor", monitorID, "modules", moduleNames)

		if err := b.Start(ctx); err != nil {
			log.Error("failed to start modules", "monitor", monitorID, "error", err)
			continue
		}

		rt, err := apputil.NewFrameworkRuntime(b, baricons.NewImageProvider(), apputil.RuntimeConfig{})
		if err != nil {
			log.Error("framework runtime init failed", "monitor", monitorID, "error", err)
			_ = b.Stop()
			continue
		}

		instances = append(instances, barInstance{bar: b, runtime: rt})
	}

	if len(instances) == 0 {
		log.Error("no bars created")
		os.Exit(1)
	}

	for _, inst := range instances {
		wg.Add(1)
		go func(inst barInstance) {
			defer wg.Done()
			renderTree, err := inst.bar.Render(ctx)
			if err != nil {
				log.Error("render failed", "error", err)
				return
			}
			if renderTree == nil || renderTree.Root == nil {
				log.Error("render failed", "error", "nil render tree")
				return
			}
			log.Info("dsl render complete", "root_type", renderTree.Root.Type, "children", len(renderTree.Root.Children), "log_level", strings.ToLower(logLevel))

			if err := inst.runtime.Run(ctx); err != nil && err != context.Canceled {
				log.Error("framework runtime failed", "error", err)
			}
		}(inst)
	}

	wg.Wait()

	for _, inst := range instances {
		_ = inst.bar.Stop()
		_ = inst.runtime.Close()
	}
}

func collectModuleNames(b *barpkg.Bar) []string {
	tree, err := b.Render(context.Background())
	if err != nil || tree == nil || tree.Root == nil {
		return nil
	}
	var names []string
	collectModuleNamesRecursive(tree.Root, &names)
	return names
}

func collectModuleNamesRecursive(node *uicomponents.RenderNode, names *[]string) {
	if node.ModuleName != "" {
		*names = append(*names, node.ModuleName)
	}
	for _, child := range node.Children {
		collectModuleNamesRecursive(child, names)
	}
}
