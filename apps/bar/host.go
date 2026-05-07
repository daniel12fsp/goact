// Package bar implements the status bar application.
package bar

import (
	module "bar/components"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// HostOption is a functional option for configuring a ModuleHost.
type HostOption func(*hostImpl)

// HostSchedulerFunc schedules a function to run after a delay.
type HostSchedulerFunc func(d time.Duration, fn func())

// HostOpenConfigFunc opens a configuration file for reading.
type HostOpenConfigFunc func(path string) (io.ReadCloser, error)

// WithConfigDir sets the configuration directory for the host.
func WithConfigDir(dir string) HostOption {
	return func(h *hostImpl) {
		h.configDir = dir
	}
}

// WithOpenConfigFn sets a custom config file opener for the host.
func WithOpenConfigFn(fn HostOpenConfigFunc) HostOption {
	return func(h *hostImpl) {
		h.openConfigFn = fn
	}
}

// WithScheduleFn sets a custom scheduler for the host.
func WithScheduleFn(fn HostSchedulerFunc) HostOption {
	return func(h *hostImpl) {
		h.scheduleFn = fn
	}
}

type hostImpl struct {
	mu            sync.RWMutex
	eventChannels []chan module.Event
	configDir     string
	openConfigFn  HostOpenConfigFunc
	scheduleFn    HostSchedulerFunc
	window        module.WindowHandle
	barHeight     int
}

// NewHost creates a new ModuleHost with the given options.
func NewHost(opts ...HostOption) module.Host {
	h := &hostImpl{
		configDir: os.Getenv("HOME") + "/.config/ui_toolkit",
		openConfigFn: func(path string) (io.ReadCloser, error) {
			return os.Open(filepath.Clean(path))
		},
		scheduleFn: func(d time.Duration, fn func()) {
			go func() {
				time.Sleep(d)
				fn()
			}()
		},
	}

	for _, opt := range opts {
		opt(h)
	}

	return h
}

func (h *hostImpl) SetWindow(window module.WindowHandle) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.window = window
}

func (h *hostImpl) GetWindow() module.WindowHandle {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.window
}

func (h *hostImpl) SetBarHeight(height int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.barHeight = height
}

func (h *hostImpl) GetBarHeight() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.barHeight
}

func (h *hostImpl) OpenConfig(path string) (io.ReadCloser, error) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	fullPath := h.configDir + "/" + path
	openFn := h.openConfigFn
	if openFn == nil {
		openFn = func(path string) (io.ReadCloser, error) { return os.Open(filepath.Clean(path)) }
	}

	file, err := openFn(fullPath)
	if err != nil {
		return nil, err
	}

	return file, nil
}

func (h *hostImpl) Subscribe(events ...module.EventType) <-chan module.Event {
	ch := make(chan module.Event, 100)

	h.mu.Lock()
	h.eventChannels = append(h.eventChannels, ch)
	h.mu.Unlock()

	return ch
}

func (h *hostImpl) Schedule(d time.Duration, fn func()) {
	h.mu.RLock()
	scheduleFn := h.scheduleFn
	h.mu.RUnlock()

	if scheduleFn == nil {
		scheduleFn = func(d time.Duration, fn func()) {
			go func() {
				time.Sleep(d)
				fn()
			}()
		}
	}
	scheduleFn(d, fn)
}
