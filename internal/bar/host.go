package bar

import (
	"io"
	module "my_bar/internal/bar/components"
	"os"
	"sync"
	"time"
)

type HostOption func(*hostImpl)

func WithConfigDir(dir string) HostOption {
	return func(h *hostImpl) {
		h.configDir = dir
	}
}

type hostImpl struct {
	mu            sync.RWMutex
	eventChannels []chan module.Event
	configDir     string
	window        module.WindowHandle
	barHeight     int
}

func NewHost(opts ...HostOption) module.ModuleHost {
	h := &hostImpl{
		configDir: os.Getenv("HOME") + "/.config/my_bar",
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
