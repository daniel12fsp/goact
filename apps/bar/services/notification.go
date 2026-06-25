package services

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	notificationclient "toolkit/apps/notification/client"
)

// SysNotification reads notification counts from notification-daemon.
type SysNotification struct {
	client *notificationclient.Client
}

// NewSysNotification creates a notification count service using the default daemon socket.
func NewSysNotification() *SysNotification {
	return &SysNotification{client: notificationclient.New(notificationclient.DefaultSocketPath)}
}

// Count returns total and critical notification counts.
func (s *SysNotification) Count() (total, critical int, err error) {
	if s == nil || s.client == nil {
		return 0, 0, nil
	}
	return s.client.Count()
}

// LaunchViewer opens the notification GUI without blocking the bar.
func (s *SysNotification) LaunchViewer() error {
	root, err := projectRoot()
	if err != nil {
		return err
	}

	logFile, err := os.OpenFile("/tmp/go-notification-viewer.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return fmt.Errorf("notification viewer log open: %w", err)
	}

	cmd := exec.Command("go", "run", "apps/notification/main.go")
	cmd.Dir = root
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	if err := cmd.Start(); err != nil {
		_ = logFile.Close()
		return fmt.Errorf("notification viewer start: %w", err)
	}
	if err := logFile.Close(); err != nil {
		return fmt.Errorf("notification viewer log close: %w", err)
	}
	if err := cmd.Process.Release(); err != nil {
		return fmt.Errorf("notification viewer release: %w", err)
	}
	return nil
}

func projectRoot() (string, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("notification viewer project root: runtime caller unavailable")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "..")), nil
}
