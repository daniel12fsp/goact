package apputil

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"toolkit/log"
	"toolkit/render"
	"toolkit/ui"
)

// AppRuntime is the minimum interface required to start/stop an app runtime and
// run it via the framework.
type AppRuntime interface {
	ui.RuntimeProvider
	Start(context.Context) error
	Stop() error
}

type framework interface {
	Run(context.Context) error
	Close() error
}

type frameworkFactory func(ui.RuntimeProvider, render.ImageProvider, RuntimeConfig) (framework, error)

// LaunchConfig controls shared startup/shutdown.
type LaunchConfig struct {
	AppName   string
	LogLevel  string
	LogWriter io.Writer
	Images    render.ImageProvider

	Runtime RuntimeConfig
}

// Launch initializes logging (optional), starts the runtime, builds the framework runtime,
// runs until ctx cancellation, and then shuts everything down.
func Launch(ctx context.Context, rt AppRuntime, cfg LaunchConfig) error {
	return launchWithDeps(ctx, rt, cfg, func(p ui.RuntimeProvider, images render.ImageProvider, rc RuntimeConfig) (framework, error) {
		return NewFrameworkRuntime(p, images, rc)
	}, os.Stderr)
}

func launchWithDeps(ctx context.Context, rt AppRuntime, cfg LaunchConfig, newFramework frameworkFactory, defaultLogWriter io.Writer) error {
	if err := validateLaunchDeps(rt, newFramework); err != nil {
		return err
	}

	w := firstWriter(cfg.LogWriter, defaultLogWriter)
	if err := initLaunchLogging(cfg.LogLevel, w); err != nil {
		return err
	}

	appName := normalizeAppName(cfg.AppName)
	if err := startRuntime(ctx, appName, rt); err != nil {
		return err
	}

	fw, err := newFramework(rt, cfg.Images, cfg.Runtime)
	if err != nil {
		log.Error(appName+": framework init failed", "error", err)
		return stopAfterFrameworkInitError(appName, rt, err)
	}

	return runAndShutdown(ctx, appName, rt, fw)
}

func validateLaunchDeps(rt AppRuntime, newFramework frameworkFactory) error {
	if rt == nil {
		return fmt.Errorf("apputil/launcher: runtime is nil")
	}
	if newFramework == nil {
		return fmt.Errorf("apputil/launcher: framework factory is nil")
	}
	return nil
}

func firstWriter(w io.Writer, fallback io.Writer) io.Writer {
	if w != nil {
		return w
	}
	return fallback
}

func initLaunchLogging(levelStr string, w io.Writer) error {
	if levelStr == "" {
		return nil
	}
	level, err := ParseLogLevel(levelStr)
	if err != nil {
		if _, werr := fmt.Fprintf(w, "invalid startup options: %v\n", err); werr != nil {
			return fmt.Errorf("apputil/launcher: parse log level: %w; write stderr: %w", err, werr)
		}
		return fmt.Errorf("apputil/launcher: parse log level: %w", err)
	}
	log.Init(w, level)
	return nil
}

func normalizeAppName(name string) string {
	if name == "" {
		return "app"
	}
	return name
}

func startRuntime(ctx context.Context, appName string, rt AppRuntime) error {
	if err := rt.Start(ctx); err != nil {
		log.Error(appName+": failed to start", "error", err)
		return fmt.Errorf("apputil/launcher: %s start: %w", appName, err)
	}
	return nil
}

func stopAfterFrameworkInitError(appName string, rt AppRuntime, initErr error) error {
	if stopErr := rt.Stop(); stopErr != nil {
		log.Error(appName+": stop failed", "error", stopErr)
		return fmt.Errorf("apputil/launcher: %s framework init: %w; stop: %w", appName, initErr, stopErr)
	}
	return fmt.Errorf("apputil/launcher: %s framework init: %w", appName, initErr)
}

func runAndShutdown(ctx context.Context, appName string, rt AppRuntime, fw framework) error {
	runErr := fw.Run(ctx)
	runErr = normalizeRunErr(appName, runErr)

	var firstErr error
	if runErr != nil {
		firstErr = runErr
	}
	firstErr = combineShutdownErr(firstErr, appName, "stop", rt.Stop)
	firstErr = combineShutdownErr(firstErr, appName, "close", fw.Close)
	return firstErr
}

func normalizeRunErr(appName string, err error) error {
	if err == nil || errors.Is(err, context.Canceled) {
		return nil
	}
	log.Error(appName+": runtime failed", "error", err)
	return fmt.Errorf("apputil/launcher: %s run: %w", appName, err)
}

type shutdownFunc func() error

func combineShutdownErr(firstErr error, appName, op string, fn shutdownFunc) error {
	err := fn()
	if err == nil {
		return firstErr
	}
	log.Error(appName+": "+op+" failed", "error", err)
	wrapped := fmt.Errorf("apputil/launcher: %s %s: %w", appName, op, err)
	if firstErr == nil {
		return wrapped
	}
	return fmt.Errorf("%w; %s: %w", firstErr, op, err)
}
