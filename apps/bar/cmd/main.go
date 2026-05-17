// ui_toolkit bar application entry point.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"

	barpkg "bar"
	"bar/components/traybar"
	baricons "bar/icons"
	"toolkit/apputil"
	"toolkit/log"
	"toolkit/monitor"
	uicomponents "toolkit/ui/components"
)

type barInstance struct {
	bar     *barpkg.Bar
	runtime interface {
		Run(context.Context) error
		Close() error
	}
}

func main() {
	logLevel := parseFlags()
	level, err := apputil.ParseLogLevel(logLevel)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid startup options: %v\n", err)
		os.Exit(1)
	}
	log.Init(os.Stderr, level)

	setupMonitorInfos()
	cleanupStaleResources()

	instanceLock, err := barpkg.AcquireInstanceLock("ui_toolkit")
	if err != nil {
		log.Error("only one instance of ui_toolkit can run")
		os.Exit(1)
	}
	defer func() {
		if releaseErr := instanceLock.Release(); releaseErr != nil {
			log.Warn("failed to release instance lock", "error", releaseErr)
		}
	}()

	ctx, cancel := setupSignalHandler()
	defer cancel()

	instances, lastErr := createBarInstances(ctx)
	if len(instances) == 0 {
		attrs := []any{"display", os.Getenv("DISPLAY")}
		if lastErr != nil {
			attrs = append(attrs, "error", lastErr)
		}
		log.Error("no bars created", attrs...)
		os.Exit(1)
	}

	runAndStopBarInstances(ctx, instances)
}

func parseFlags() string {
	var logLevel string
	flag.StringVar(&logLevel, "log-level", "info", "Log level: debug, info, warn, error")
	flag.Parse()
	return logLevel
}

func setupMonitorInfos() {
	monitors, err := monitor.GetMonitors()
	if err != nil || len(monitors) == 0 {
		return
	}
	barMonitors := make([]barpkg.MonitorInfo, len(monitors))
	for i, m := range monitors {
		barMonitors[i] = barpkg.MonitorInfo{
			ID: m.ID, Name: m.Name, X: m.X, Y: m.Y,
			Width: m.Width, Height: m.Height, Primary: m.Primary, Scale: m.Scale,
		}
	}
	barpkg.SetMonitorInfos(barMonitors)
}

func cleanupStaleResources() {
	if err := barpkg.RemoveStaleLock("ui_toolkit"); err != nil {
		log.Warn("failed to remove stale lock", "error", err)
	}
	if removed := traybar.RemoveStaleSocket(traybar.SocketPath); removed {
		log.Debug("removed stale tray socket")
	}
}

func setupSignalHandler() (context.Context, context.CancelFunc) {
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
	return ctx, cancel
}

func createBarInstances(ctx context.Context) ([]barInstance, error) {
	monitors, err := monitor.GetMonitors()
	if err != nil {
		return nil, fmt.Errorf("get monitors: %w", err)
	}

	var lastErr error
	instances := make([]barInstance, 0, len(monitors))
	for _, m := range monitors {
		log.Info("bar creation",
			"monitorID", m.ID, "isPrimary", m.Primary,
			"pos", fmt.Sprintf("%dx%d+%d+%d", m.Width, m.Height, m.X, m.Y),
		)

		b := barpkg.NewForMonitor(m.ID, nil, false, false)
		moduleNames := collectModuleNames(b)
		log.Info("render tree modules", "monitor", m.ID, "modules", moduleNames)

		if err := b.Start(ctx); err != nil {
			lastErr = fmt.Errorf("start modules (monitor=%s): %w", m.ID, err)
			log.Error("failed to start modules", "monitor", m.ID, "error", err)
			continue
		}

		rt, err := apputil.NewFrameworkRuntime(b, baricons.NewImageProvider(), apputil.RuntimeConfig{})
		if err != nil {
			lastErr = fmt.Errorf("runtime init (monitor=%s): %w", m.ID, err)
			log.Error("framework runtime init failed", "monitor", m.ID, "error", err)
			if stopErr := b.Stop(); stopErr != nil {
				log.Warn("failed to stop bar", "monitor", m.ID, "error", stopErr)
			}
			continue
		}

		instances = append(instances, barInstance{bar: b, runtime: rt})
	}
	return instances, lastErr
}

func runAndStopBarInstances(ctx context.Context, instances []barInstance) {
	var wg sync.WaitGroup
	for _, inst := range instances {
		wg.Add(1)
		go func(inst barInstance) {
			defer wg.Done()
			runBarInstance(inst, ctx)
		}(inst)
	}
	wg.Wait()

	for _, inst := range instances {
		if stopErr := inst.bar.Stop(); stopErr != nil {
			log.Warn("failed to stop bar", "error", stopErr)
		}
		if closeErr := inst.runtime.Close(); closeErr != nil {
			log.Warn("failed to close runtime", "error", closeErr)
		}
	}
}

func runBarInstance(inst barInstance, ctx context.Context) {
	renderTree, err := inst.bar.Render(ctx)
	if err != nil {
		log.Error("render failed", "error", err)
		return
	}
	if renderTree == nil || renderTree.Root == nil {
		log.Error("render failed", "error", "nil render tree")
		return
	}
	log.Info("dsl render complete", "root_type", renderTree.Root.Type, "children", len(renderTree.Root.Children))

	if err := inst.runtime.Run(ctx); err != nil && err != context.Canceled {
		log.Error("framework runtime failed", "error", err)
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
