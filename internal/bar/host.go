package bar

import (
	"errors"
	"io"
	"os"
	"sync"
	"time"

	"my_bar/internal/module"
)

var (
	ErrCapabilityDenied = errors.New("capability denied")
	ErrFilesystemAccess = errors.New("filesystem access denied")
	ErrNetworkAccess    = errors.New("network access denied")
	ErrIPCAccess        = errors.New("ipc access denied")
	ErrExecAccess       = errors.New("exec access denied")
)

type HostOption func(*hostImpl)

func WithConfigDir(dir string) HostOption {
	return func(h *hostImpl) {
		h.configDir = dir
	}
}

type hostImpl struct {
	mu            sync.RWMutex
	capabilities  map[module.Capability]bool
	eventChannels []chan module.Event
	configDir     string
	window        module.WindowHandle
	x11Conn       module.X11Connection
	barHeight     int
}

func NewHost(capabilities []module.Capability, opts ...HostOption) module.ModuleHost {
	caps := make(map[module.Capability]bool)
	for _, cap := range capabilities {
		caps[cap] = true
	}

	h := &hostImpl{
		capabilities: caps,
		configDir:    os.Getenv("HOME") + "/.config/my_bar",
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

func (h *hostImpl) SetX11Connection(conn module.X11Connection) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.x11Conn = conn
}

func (h *hostImpl) GetX11Connection() module.X11Connection {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.x11Conn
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
	if !h.hasCapability(module.CapFilesystem) {
		return nil, ErrCapabilityDenied
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	fullPath := h.configDir + "/" + path

	file, err := os.Open(fullPath)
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
	go func() {
		time.Sleep(d)
		fn()
	}()
}

func (h *hostImpl) hasCapability(cap module.Capability) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.capabilities[cap]
}

func (h *hostImpl) broadcastEvent(event module.Event) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, ch := range h.eventChannels {
		select {
		case ch <- event:
		default:
		}
	}
}

type CapabilityChecker interface {
	CheckCapability(cap module.Capability) error
}

func (h *hostImpl) CheckCapability(cap module.Capability) error {
	if !h.hasCapability(cap) {
		switch cap {
		case module.CapFilesystem:
			return ErrFilesystemAccess
		case module.CapNetwork:
			return ErrNetworkAccess
		case module.CapIPC:
			return ErrIPCAccess
		case module.CapExec:
			return ErrExecAccess
		default:
			return ErrCapabilityDenied
		}
	}
	return nil
}
