package cpu

import (
	"context"
	"fmt"
	"sync"
	"time"

	module "bar/components"
	"bar/components/shared"
	"ui_toolkit/log"
	uicomponent "ui_toolkit/ui/components"
)

type CPUModule struct {
	mu             sync.RWMutex
	updateInterval time.Duration
	usage          float64
	hasUsage       bool
	icon           string
	iconSrc        string
	padding        [4]int
	segment        shared.SegmentConfig
	poller         shared.Poller
	tracker        CPUTracker
}

type Option func(*CPUModule)

func WithConfig(cfg componentConfig) Option {
	return func(m *CPUModule) {
		m.applyConfig(cfg)
	}
}

func New(opts ...Option) module.Component {
	defaults := defaultConfig()
	m := &CPUModule{
		updateInterval: defaults.UpdateInterval,
		icon:           defaults.Icon,
		iconSrc:        defaults.ImageSrc,
		padding:        defaults.Padding,
		segment:        defaults.Segment,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(m)
		}
	}
	return m
}

func (m *CPUModule) Configure(cfg interface{}) error {
	cpuCfg, ok := cfg.(componentConfig)
	if !ok {
		return fmt.Errorf("invalid config type for cpu module")
	}
	m.applyConfig(cpuCfg)
	return nil
}

func (m *CPUModule) applyConfig(cpuCfg componentConfig) {

	m.mu.Lock()
	defer m.mu.Unlock()

	m.updateInterval = cpuCfg.UpdateInterval
	m.icon = cpuCfg.Icon
	m.iconSrc = cpuCfg.ImageSrc
	m.padding = cpuCfg.Padding
	m.segment = cpuCfg.Segment
}

func (m *CPUModule) Start(ctx context.Context, host module.ModuleHost) error {
	m.mu.RLock()
	interval := m.updateInterval
	m.mu.RUnlock()
	m.poller.Start(ctx)
	m.poller.Trigger(ctx, interval, 2*time.Second, m.refreshUsage, nil)
	_ = host
	return nil
}

func (m *CPUModule) Stop() error {
	m.poller.Stop()
	return nil
}

func (m *CPUModule) refreshUsage() {
	usage, err := m.tracker.readCPUUsage()
	if err != nil {
		log.Debug("cpu: failed to get usage", "error", err)
		m.mu.Lock()
		m.hasUsage = false
		m.mu.Unlock()
		return
	}
	m.mu.Lock()
	m.usage = usage
	m.hasUsage = true
	m.mu.Unlock()
}

func (m *CPUModule) Render(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	hasUsage := m.hasUsage
	usage := m.usage
	icon := m.icon
	iconSrc := m.iconSrc
	padding := m.padding
	segment := m.segment
	m.mu.RUnlock()

	if !hasUsage {
		return shared.ErrorRow(padding, iconSrc, icon, "ERR"), nil
	}

	text := fmt.Sprintf("%.0f%%", usage)

	iconFontSize := 14
	textFontSize := 12
	fg := shared.DefaultForeground(segment, shared.MustColorFromHex("#ffffffff"))
	return shared.MetricRow(padding, segment, iconSrc, icon, text, fg, iconFontSize, textFontSize), nil
}

func (m *CPUModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}

type Def struct{}

func (Def) ComponentName() string                      { return "cpu" }
func (Def) NewComponent() uicomponent.RuntimeComponent { return New() }

var CPU Def
