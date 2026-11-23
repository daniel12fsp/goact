package cpu

import (
	"context"
	"fmt"
	"sync"
	"time"

	module "bar/components"
	"bar/components/shared"
	"toolkit/log"
	uicomponent "toolkit/ui/components"
)

// Module renders CPU usage as a percentage in the bar.
type Module struct {
	source         UsageSource
	mu             sync.RWMutex
	updateInterval time.Duration
	usage          float64
	hasUsage       bool
	seeded         bool
	icon           string
	iconSrc        string
	padding        [4]int
	segment        shared.SegmentConfig
	poller         shared.Poller
	tracker        Tracker
}

// Option is a functional option for configuring a Module.
type Option func(*Module)

// WithSource supplies the live data source for this component.
// A nil source preserves the default system implementation.
func WithSource(source UsageSource) Option {
	return func(m *Module) { m.source = source }
}

// WithConfig returns an Option that applies the given component configuration
// to a Module.
func WithConfig(cfg componentConfig) Option {
	return func(m *Module) {
		m.applyConfig(cfg)
	}
}

// New creates a new Module with the given options.
func New(opts ...Option) module.Component {
	defaults := defaultConfig()
	m := &Module{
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

// Configure applies a component configuration to the Module.
func (m *Module) Configure(cfg interface{}) error {
	cpuCfg, ok := cfg.(componentConfig)
	if !ok {
		return fmt.Errorf("invalid config type for cpu module")
	}
	m.applyConfig(cpuCfg)
	return nil
}

func (m *Module) applyConfig(cpuCfg componentConfig) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.updateInterval = cpuCfg.UpdateInterval
	m.icon = cpuCfg.Icon
	m.iconSrc = cpuCfg.ImageSrc
	m.padding = cpuCfg.Padding
	m.segment = cpuCfg.Segment
}

// Start begins periodic CPU usage polling.
func (m *Module) Start(ctx context.Context, host module.Host) error {
	m.mu.RLock()
	interval := m.updateInterval
	m.mu.RUnlock()
	m.poller.Start(ctx)
	m.poller.Trigger(ctx, interval, 2*time.Second, m.refreshUsage, nil)
	_ = host
	return nil
}

// Stop halts CPU usage polling.
func (m *Module) Stop() error {
	m.poller.Stop()
	return nil
}

func (m *Module) refreshUsage() {
	usage, err := m.readUsage()
	if err != nil {
		log.Debug("cpu: failed to get usage", "error", err)
		m.mu.Lock()
		m.hasUsage = false
		m.seeded = false
		m.mu.Unlock()
		return
	}
	m.mu.Lock()
	m.usage = usage
	if m.seeded || m.source != nil {
		m.hasUsage = true
	} else {
		m.seeded = true
	}
	m.mu.Unlock()
}

// Render produces the CPU render tree (icon + percentage, or ERR).
func (m *Module) Render(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	hasUsage := m.hasUsage
	usage := m.usage
	icon := m.icon
	iconSrc := m.iconSrc
	padding := m.padding
	segment := m.segment
	m.mu.RUnlock()

	if !hasUsage {
		return shared.ErrorRow(padding, iconSrc, icon, "Unavailable"), nil
	}

	text := fmt.Sprintf("%.0f%%", usage)

	iconFontSize := 14
	textFontSize := 14
	fg := shared.DefaultForeground(segment, shared.MustColorFromHex("#ffffffff"))
	return shared.MetricRow(padding, segment, iconSrc, icon, text, fg, iconFontSize, textFontSize), nil
}

// HandleEvent processes UI events for the Module. Currently a no-op.
func (m *Module) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}

// Def is the component definition for the cpu module, used for auto-registration.
type Def struct{}

// ComponentName returns the name of the cpu component.
func (Def) ComponentName() string { return "cpu" }

// NewComponent creates a new Module instance.
func (Def) NewComponent() uicomponent.RuntimeComponent { return New() }

// CPU is the singleton component definition for auto-registration.
var CPU Def

func (m *Module) readUsage() (float64, error) {
	if m.source != nil {
		return m.source.ReadCPUUsage()
	}
	return m.tracker.readCPUUsage()
}
