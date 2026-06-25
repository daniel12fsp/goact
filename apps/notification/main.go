package main

import (
	"fmt"
	"os"

	app "toolkit/apps/notification/app"
	"toolkit/framework"
)

const notificationSocketPathEnv = "NOTIFICATION_SOCKET_PATH"

func main() {
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: notification-gui")
		os.Exit(2)
	}
	cfg := app.DefaultConfig()
	if socketPath := os.Getenv(notificationSocketPathEnv); socketPath != "" {
		cfg.SocketPath = socketPath
	}
	framework.Main(app.New(cfg))
}
