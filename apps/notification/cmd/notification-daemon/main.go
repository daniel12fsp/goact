package main

import (
	"flag"

	"toolkit/apps/notification/daemon"
	"toolkit/apps/notification/internal"
)

func main() {
	socketPath := flag.String("socket", internal.DefaultSocketPath, "Unix socket path")
	queueDir := flag.String("queue-dir", internal.DefaultQueueDir, "Queue persistence directory")
	replace := flag.Bool("replace", false, "Kill existing bus name owner before starting")
	verbose := flag.Bool("v", false, "Enable debug logging")
	flag.Parse()

	daemon.Run(*socketPath, *queueDir, *replace, *verbose)
}
