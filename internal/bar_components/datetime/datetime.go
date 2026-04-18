package datetime

import (
	"context"
	"sync"
	"time"

	"my_bar/internal/config"
	"my_bar/internal/flex"
	"my_bar/internal/bar_components"
	"my_bar/internal/registry"
	"my_bar/internal/ui/components"
)

type DateTimeModule struct {
	format     string
	host       module.ModuleHost
	mu         sync.RWMutex
	stopChan   chan struct{}
	stopped    bool
	updateChan chan struct{}
	padding    [4]int
	segment    config.SegmentConfig
}

var _ components.Component = (*DateTimeModule)(nil)

func init() {
	registry.Register("datetime", New)
}

func New() module.Module {
	defaults := config.DefaultDateTimeConfig()
	return &DateTimeModule{
		format:     defaults.Format,
		stopChan:   make(chan struct{}),
		updateChan: make(chan struct{}, 1),
		padding:    defaults.Padding,
	}
}

func (m *DateTimeModule) Name() string {
	return "datetime"
}

func (m *DateTimeModule) Capabilities() []module.Capability {
	return nil
}

func (m *DateTimeModule) Configure(cfg interface{}) error {
	datetimeCfg, ok := cfg.(*config.DateTimeConfig)
	if !ok {
		return nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if datetimeCfg.Format != "" {
		m.format = datetimeCfg.Format
	}

	m.padding = datetimeCfg.Padding
	m.segment = datetimeCfg.Segment
	return nil
}

func (m *DateTimeModule) Render(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	format := m.format
	padding := m.padding
	segment := m.segment
	m.mu.RUnlock()

	now := time.Now()

	fg := colorConfigToModule(segment.Foreground)
	if fg == nil {
		fg = &module.Color{R: 255, G: 255, B: 255, A: 255}
	}

	return &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Style: module.Style{
				Padding:      padding,
				Background:   colorConfigToModule(segment.Background),
				BorderRadius: segment.BorderRadius,
				SeparatorBg:  colorConfigToModule(segment.SeparatorBackground),
			},
			Children: []*module.Node{
				{
					Type: module.NodeText,
					Text: now.Format(format),
					Style: module.Style{
						Color: fg,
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

func (m *DateTimeModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}

func (m *DateTimeModule) Trigger(ctx context.Context, requestUpdate func()) {
	_ = ctx
	if requestUpdate != nil {
		requestUpdate()
	}
}

func (m *DateTimeModule) GetLayout() flex.Item {
	return flex.Item{}
}

func (m *DateTimeModule) Handle(ctx context.Context, ev components.Event) bool {
	return m.HandleEvent(ctx, module.UIEvent{
		Type:   module.UIEventType(ev.Type),
		Target: module.WindowHandle(ev.Target),
		X:      ev.X,
		Y:      ev.Y,
		KeySym: ev.KeySym,
	})
}

func colorConfigToModule(c *config.ColorConfig) *module.Color {
	if c == nil {
		return nil
	}
	return &module.Color{R: c.R, G: c.G, B: c.B, A: c.A}
}
