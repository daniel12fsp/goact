package datetime

import (
	"context"
	"sync"
	"time"

	module "my_bar/internal/bar/components"
	"my_bar/internal/bar/components/shared"
	"my_bar/internal/config"
)

type DateTimeModule struct {
	format         string
	mu             sync.RWMutex
	triggerOnce    sync.Once
	updateInterval time.Duration
	padding        [4]int
	segment        config.SegmentConfig
}

func New() module.Module {
	defaults := defaultConfig()
	return &DateTimeModule{format: defaults.Format, padding: defaults.Padding, segment: defaults.Segment, updateInterval: defaults.UpdateInterval}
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
	_ = ctx
	_ = host
	return nil
}

func (m *DateTimeModule) Stop() error {
	return nil
}

func (m *DateTimeModule) Trigger(ctx context.Context, requestUpdate func()) {
	m.triggerOnce.Do(func() {
		if requestUpdate != nil {
			requestUpdate()
		}

		m.mu.RLock()
		interval := m.updateInterval
		m.mu.RUnlock()
		if interval <= 0 {
			interval = time.Second
		}

		ticker := time.NewTicker(interval)
		go func() {
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					if requestUpdate != nil {
						requestUpdate()
					}
				}
			}
		}()
	})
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
