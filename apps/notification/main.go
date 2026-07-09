package main

import (
	"fmt"
	"os"

	app "toolkit/apps/notification/app"
	"toolkit/framework"
)

const notificationSocketPathEnv = "NOTIFICATION_SOCKET_PATH"

// resolveConfig derives the GUI config from CLI args and the environment.
// It returns a non-zero exit code and a usage message when invocation is invalid.
// Pure and side-effect free so it can be unit tested without a display.
func resolveConfig(args []string, envSocket string) (app.Config, int, string) {
	if len(args) != 1 {
		return app.Config{}, 2, "usage: notification-gui"
	}
	cfg := app.DefaultConfig()
	if envSocket != "" {
		cfg.SocketPath = envSocket
	}
	return cfg, 0, ""
}

func main() {
	cfg, code, msg := resolveConfig(os.Args, os.Getenv(notificationSocketPathEnv))
	if code != 0 {
		fmt.Fprintln(os.Stderr, msg)
		os.Exit(code)
	}
	framework.Main(app.New(cfg))
}
