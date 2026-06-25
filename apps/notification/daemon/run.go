package daemon

import (
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"toolkit/apps/notification/internal"
)

// Run starts the notification daemon: D-Bus service + Unix socket server.
// Blocks until SIGINT or SIGTERM, then saves queue and shuts down.
func Run(socketPath, queueDir string, replace, verbose bool) {
	level := slog.LevelInfo
	if verbose {
		level = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})))

	// Expand queue dir.
	dir := queueDir
	if len(dir) >= 2 && dir[:2] == "~/" {
		home, err := os.UserHomeDir()
		if err != nil {
			slog.Error("Failed to resolve home directory", "error", err)
			os.Exit(1)
		}
		dir = filepath.Join(home, dir[2:])
	}

	// Ensure queue dir exists.
	if err := os.MkdirAll(dir, 0o700); err != nil {
		slog.Error("Failed to create queue directory", "path", dir, "error", err)
		os.Exit(1)
	}

	queueFile := filepath.Join(dir, internal.QueueFileName)

	// Load persisted queue.
	queue := LoadQueue(queueFile)

	// Start D-Bus service.
	dbusSvc, err := NewDBusService(queue, replace)
	if err != nil {
		slog.Error("Failed to start D-Bus service", "error", err)
		os.Exit(1)
	}

	// Start Unix socket server.
	server := NewServerWithQueueFile(queue, socketPath, queueFile)
	if err := server.Start(); err != nil {
		slog.Error("Failed to start socket server", "error", err)
		os.Exit(1)
	}

	// Handle shutdown signals.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Periodic cleanup ticker.
	cleanupDone := make(chan struct{})
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				queue.Cleanup()
			case <-cleanupDone:
				return
			}
		}
	}()

	slog.Info("Notification daemon running", "socket", socketPath, "queue", queueFile)

	// Block until signal.
	sig := <-sigCh
	slog.Info("Received signal, shutting down", "signal", sig)

	// Shutdown.
	close(cleanupDone)
	server.Shutdown()
	if err := dbusSvc.Close(); err != nil {
		slog.Warn("Error closing D-Bus connection", "error", err)
	}
	if err := queue.Save(queueFile); err != nil {
		slog.Error("Failed to save queue", "error", err)
	}
	slog.Info("Notification daemon stopped")
}
