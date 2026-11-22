//go:build wayland && !x11

package traybar

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/godbus/dbus/v5"
	"toolkit/log"
	"toolkit/tray"
	"toolkit/tray/sni"
)

type sessionBackend struct {
	mu   sync.RWMutex
	host tray.Host
}

func defaultBackend() tray.Host { return &sessionBackend{} }

func (b *sessionBackend) Start(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.host != nil {
		return nil
	}
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		log.Error("traybar: connect session bus", "error", err)
		return fmt.Errorf("bar/traybar: connect session bus: %w", err)
	}
	b.host = sni.New(conn, sni.PNGResolver{Roots: iconRoots()}, 22)
	if err := b.host.Start(ctx); err != nil {
		if closeErr := b.host.Close(); closeErr != nil {
			log.Error("traybar: cleanup backend", "error", closeErr)
		}
		b.host = nil
		return err
	}
	return nil
}

func (b *sessionBackend) Items() []tray.Item {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.host == nil {
		return nil
	}
	return b.host.Items()
}

func (b *sessionBackend) Activate(ctx context.Context, id string, x, y int) error {
	b.mu.RLock()
	host := b.host
	b.mu.RUnlock()
	if host == nil {
		return fmt.Errorf("bar/traybar: backend not started")
	}
	return host.Activate(ctx, id, x, y)
}

func (b *sessionBackend) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.host == nil {
		return nil
	}
	return b.host.Close()
}

func iconRoots() []string {
	dataHome := os.Getenv("XDG_DATA_HOME")
	if dataHome == "" {
		if home, err := os.UserHomeDir(); err == nil {
			dataHome = filepath.Join(home, ".local", "share")
		}
	}
	dirs := os.Getenv("XDG_DATA_DIRS")
	if dirs == "" {
		dirs = "/usr/local/share:/usr/share"
	}
	roots := []string{filepath.Join(dataHome, "icons")}
	for _, dir := range strings.Split(dirs, ":") {
		if dir != "" {
			roots = append(roots, filepath.Join(dir, "icons"), filepath.Join(dir, "pixmaps"))
		}
	}
	return roots
}
