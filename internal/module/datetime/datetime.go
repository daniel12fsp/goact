package datetime

import (
	"context"
	"sync"
	"time"

	"my_bar/internal/module"
	"my_bar/internal/registry"
)

type DateTimeModule struct {
	format     string
	host       module.ModuleHost
	mu         sync.RWMutex
	stopChan   chan struct{}
	stopped    bool
	updateChan chan struct{}
}

func init() {
	registry.Register("datetime", New)
}

func New() module.Module {
	return &DateTimeModule{
		format:     "2006-01-02 15:04:05",
		stopChan:   make(chan struct{}),
		updateChan: make(chan struct{}, 1),
	}
}

func (m *DateTimeModule) Name() string {
	return "datetime"
}

func (m *DateTimeModule) Capabilities() []module.Capability {
	return nil
}

func (m *DateTimeModule) Output(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	format := m.format
	m.mu.RUnlock()

	now := time.Now()

	return &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Children: []*module.Node{
				{
					Type: module.NodeText,
					Text: now.Format(format),
					Style: module.Style{
						Color: &module.Color{R: 255, G: 255, B: 255, A: 255},
					},
				},
			},
		},
	}, nil
}

func (m *DateTimeModule) Start(ctx context.Context, host module.ModuleHost) error {
	m.mu.Lock()
	m.host = host
	m.stopChan = make(chan struct{})
	m.stopped = false
	m.mu.Unlock()

	go m.updateLoop(ctx)

	return nil
}

func (m *DateTimeModule) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.stopped {
		return nil
	}

	m.stopped = true
	close(m.stopChan)

	return nil
}

func (m *DateTimeModule) updateLoop(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-m.stopChan:
			return
		case <-ctx.Done():
			return
		case <-ticker.C:
			select {
			case m.updateChan <- struct{}{}:
			default:
			}
		}
	}
}

func (m *DateTimeModule) SetFormat(format string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.format = format
}

func (m *DateTimeModule) SetPosition(x int) {}
