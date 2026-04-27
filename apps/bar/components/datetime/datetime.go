package datetime

import (
	"context"
	"sync"
	"time"

	module "bar/components"
	"bar/components/shared"
	uicomponent "ui_toolkit/ui/components"
)

type DateTimeModule struct {
	format         string
	mu             sync.RWMutex
	updateInterval time.Duration
	padding        [4]int
	segment        shared.SegmentConfig
	poller         shared.Poller
}

type Option func(*DateTimeModule)

func WithConfig(cfg componentConfig) Option {
	return func(m *DateTimeModule) {
		m.applyConfig(cfg)
	}
}

func New(opts ...Option) module.Component {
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

	fg := shared.DefaultForeground(segment, shared.MustColorFromHex("#ffffffff"))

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
	m.mu.RLock()
	interval := m.updateInterval
	m.mu.RUnlock()
	m.poller.Start(ctx)
	m.poller.Trigger(ctx, interval, time.Second, nil, nil)
	_ = host
	return nil
}

func (m *DateTimeModule) Stop() error {
	m.poller.Stop()
	return nil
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

type Def struct{}

func (Def) ComponentName() string                      { return "datetime" }
func (Def) NewComponent() uicomponent.RuntimeComponent { return New() }

var Datetime Def
