package datetime

import (
	"context"
	"sync"
	"time"

	module "my_bar/internal/bar/components"
	"my_bar/internal/bar/components/shared"
)

type DateTimeModule struct {
	format         string
	mu             sync.RWMutex
	updateInterval time.Duration
	padding        [4]int
	segment        shared.SegmentConfig
	runCtx         context.Context
	runCancel      context.CancelFunc
	polling        bool
	pollWG         sync.WaitGroup
}

type Option func(*DateTimeModule)

func WithConfig(cfg componentConfig) Option {
	return func(m *DateTimeModule) {
		m.applyConfig(cfg)
	}
}

func New(opts ...Option) module.Module {
	defaults := defaultConfig()
	m := &DateTimeModule{format: defaults.Format, padding: defaults.Padding, segment: defaults.Segment, updateInterval: defaults.UpdateInterval}
	for _, opt := range opts {
		if opt != nil {
			opt(m)
		}
	}
	return m
}

func (m *DateTimeModule) Configure(cfg interface{}) error {
	datetimeCfg, ok := cfg.(componentConfig)
	if !ok {
		return nil
	}
	m.applyConfig(datetimeCfg)
	return nil
}

func (m *DateTimeModule) applyConfig(datetimeCfg componentConfig) {

	m.mu.Lock()
	defer m.mu.Unlock()

	if datetimeCfg.Format != "" {
		m.format = datetimeCfg.Format
	}
	if datetimeCfg.UpdateInterval > 0 {
		m.updateInterval = datetimeCfg.UpdateInterval
	}

	m.padding = datetimeCfg.Padding
	m.segment = datetimeCfg.Segment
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
	m.mu.Lock()
	if m.runCancel == nil {
		m.runCtx, m.runCancel = context.WithCancel(ctx)
	}
	m.mu.Unlock()
	_ = host
	return nil
}

func (m *DateTimeModule) Stop() error {
	m.mu.Lock()
	cancel := m.runCancel
	if cancel == nil {
		m.mu.Unlock()
		return nil
	}
	m.runCancel = nil
	m.runCtx = nil
	m.mu.Unlock()

	cancel()
	m.pollWG.Wait()

	m.mu.Lock()
	m.polling = false
	m.mu.Unlock()
	return nil
}

func (m *DateTimeModule) Trigger(ctx context.Context, requestUpdate func()) {
	m.mu.Lock()
	if m.runCancel == nil {
		m.runCtx, m.runCancel = context.WithCancel(ctx)
	}
	if m.polling {
		m.mu.Unlock()
		return
	}
	runCtx := m.runCtx
	interval := m.updateInterval
	m.polling = true
	m.pollWG.Add(1)
	m.mu.Unlock()

	if requestUpdate != nil {
		requestUpdate()
	}

	if interval <= 0 {
		interval = time.Second
	}

	go func() {
		defer m.pollWG.Done()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-runCtx.Done():
				return
			case <-ticker.C:
				if requestUpdate != nil {
					requestUpdate()
				}
			}
		}
	}()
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
