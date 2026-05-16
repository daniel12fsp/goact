// Package main provides the demo application entry point.
package main

import (
	"flag"
	"os"

	baricons "bar/icons"
	"demo"
	"toolkit/apputil"
)

func mainErr(args []string) error {
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	var logLevel string
	fs.StringVar(&logLevel, "log-level", "info", "Log level: debug, info, warn, error")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}

	ctx, cancel := apputil.ContextWithSignals()
	defer cancel()

	rt := demo.NewRuntime(cancel)
	return apputil.Launch(ctx, rt, apputil.LaunchConfig{
		AppName:  "demo",
		LogLevel: logLevel,
		Images:   baricons.NewImageProvider(),
	})
}

func mainCode(args []string) int {
	if err := mainErr(args); err != nil {
		return 1
	}
	return 0
}

var osExit = os.Exit

func main() {
	osExit(mainCode(os.Args))
}
