package datetime

import (
	"context"
	"sync"
	"time"

	module "my_bar/internal/bar/bar_components"
	"my_bar/internal/bar/bar_components/registry"
	"my_bar/internal/bar/bar_components/shared"
	"my_bar/internal/config"
)

func init() {
	registry.Register("datetime", New)
}

type DateTimeModule struct {
	format  string
	mu      sync.RWMutex
	padding [4]int
	segment config.SegmentConfig
	poller  *shared.Poller
}

func New() module.Module {
	defaults := config.DefaultDateTimeConfig()
	m := &DateTimeModule{format: defaults.Format, padding: defaults.Padding}
	m.poller = shared.NewPoller(time.Second, m.pollTick)
	return m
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

	fg := shared.DefaultForeground(segment, module.Color{R: 255, G: 255, B: 255, A: 255})

	return &module.RenderTree{
		Root: &module.Node{
			Type:  module.NodeContainer,
			Style: shared.SegmentContainerStyle(padding, segment),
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
	m.poller.Start(ctx, host)
	return nil
}

func (m *DateTimeModule) Stop() error {
	m.poller.Stop()
	return nil
}

func (m *DateTimeModule) pollTick(ctx context.Context) bool {
	_ = ctx
	return true
}

func (m *DateTimeModule) SetFormat(format string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.format = format
}

func (m *DateTimeModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}
