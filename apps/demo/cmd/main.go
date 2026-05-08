// Package main provides the demo application entry point.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"demo"
	"toolkit/log"
	"toolkit/render"
	"toolkit/ui"

	baricons "bar/icons"
	"ui_toolkit_root/apps/apputil"
)

// framework abstracts the framework runtime lifecycle for testability.
type framework interface {
	Run(context.Context) error
	Close() error
}

// runtimeProvider is the subset of *demo.Runtime needed by run().
type runtimeProvider interface {
	Start(context.Context) error
	Stop() error
}

// run is the core application logic, extracted for testability.
// External dependencies are injected via factory functions.
func run(
	ctx context.Context,
	stderr io.Writer,
	logLevel string,
	newRuntime func(func()) runtimeProvider,
	newImageProvider func() render.ImageProvider,
	newFramework func(ui.RuntimeProvider, render.ImageProvider, apputil.RuntimeConfig) (framework, error),
) error {
	level, err := apputil.ParseLogLevel(logLevel)
	if err != nil {
		if _, writeErr := fmt.Fprintf(stderr, "invalid startup options: %v\n", err); writeErr != nil {
			return err
		}
		return err
	}
	log.Init(stderr, level)

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	demoRT := newRuntime(cancel)
	if err := demoRT.Start(ctx); err != nil {
		log.Error("demo: failed to start", "error", err)
		return err
	}
	defer func() {
		if stopErr := demoRT.Stop(); stopErr != nil {
			log.Error("demo: stop failed", "error", stopErr)
		}
	}()

	// demoRT also satisfies ui.RuntimeProvider; cast it for the framework.
	uiProvider, ok := demoRT.(ui.RuntimeProvider)
	if !ok {
		return fmt.Errorf("runtime does not implement ui.RuntimeProvider")
	}

	fw, err := newFramework(uiProvider, newImageProvider(), apputil.RuntimeConfig{})
	if err != nil {
		log.Error("demo: framework init failed", "error", err)
		return err
	}
	defer func() {
		if closeErr := fw.Close(); closeErr != nil {
			log.Error("demo: close failed", "error", closeErr)
		}
	}()

	if err := fw.Run(ctx); err != nil && err != context.Canceled {
		log.Error("demo: runtime failed", "error", err)
		return err
	}
	return nil
}

// --- real factory functions (tested separately) ---

func realRuntimeFactory(onClose func()) runtimeProvider { return demo.NewRuntime(onClose) }
func realImageFactory() render.ImageProvider            { return baricons.NewImageProvider() }
func realFrameworkFactory(p ui.RuntimeProvider, ip render.ImageProvider, cfg apputil.RuntimeConfig) (framework, error) {
	return apputil.NewFrameworkRuntime(p, ip, cfg)
}

// mainErr is the entry-point logic, extracted for testability.
func mainErr(
	args []string,
	stderr io.Writer,
	newRuntime func(func()) runtimeProvider,
	newImageProvider func() render.ImageProvider,
	newFramework func(ui.RuntimeProvider, render.ImageProvider, apputil.RuntimeConfig) (framework, error),
) error {
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(stderr)
	var logLevel string
	fs.StringVar(&logLevel, "log-level", "info", "Log level: debug, info, warn, error")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}

	ctx, cancel := apputil.ContextWithSignals()
	defer cancel()

	return run(ctx, stderr, logLevel, newRuntime, newImageProvider, newFramework)
}

func mainCode(
	args []string,
	stderr io.Writer,
	newRuntime func(func()) runtimeProvider,
	newImageProvider func() render.ImageProvider,
	newFramework func(ui.RuntimeProvider, render.ImageProvider, apputil.RuntimeConfig) (framework, error),
) int {
	if err := mainErr(args, stderr, newRuntime, newImageProvider, newFramework); err != nil {
		return 1
	}
	return 0
}

var osExit = os.Exit

func main() {
	osExit(mainCode(os.Args, os.Stderr, realRuntimeFactory, realImageFactory, realFrameworkFactory))
}
