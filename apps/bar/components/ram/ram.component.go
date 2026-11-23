package ram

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

// Module renders RAM usage (used/total GB and percentage) in the bar,
// with high-usage blink warnings.
type Module struct {
	source         MemorySource
	mu             sync.RWMutex
	updateInterval time.Duration
	total          uint64
	available      uint64
	hasMetrics     bool
	blinkState     bool
	lastBlink      time.Time
	icon           string
	iconSrc        string
	padding        [4]int
	segment        shared.SegmentConfig
	poller         shared.Poller
}

// Option is a functional option for configuring a Module.
type Option func(*Module)

// WithSource supplies the live data source for this component.
// A nil source preserves the default system implementation.
func WithSource(source MemorySource) Option {
	return func(m *Module) { m.source = source }
}

// WithConfig returns an Option that applies the given component configuration
// to a Module.
func WithConfig(cfg componentConfig) Option {
	return func(m *Module) {
		m.applyConfig(cfg)
	}
}

const blinkInterval = 500 * time.Millisecond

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
	ramCfg, ok := cfg.(componentConfig)
	if !ok {
		return fmt.Errorf("invalid config type for ram module")
	}
	m.applyConfig(ramCfg)
	return nil
}

func (m *Module) applyConfig(ramCfg componentConfig) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.updateInterval = ramCfg.UpdateInterval
	m.icon = ramCfg.Icon
	m.iconSrc = ramCfg.ImageSrc
	m.padding = ramCfg.Padding
	m.segment = ramCfg.Segment
}

// Start begins periodic RAM usage polling.
func (m *Module) Start(ctx context.Context, host module.Host) error {
	m.mu.RLock()
	interval := m.updateInterval
	m.mu.RUnlock()
	m.poller.Start(ctx)
	m.poller.Trigger(ctx, interval, 2*time.Second, m.refreshMemInfo, nil)
	_ = host
	return nil
}

// Stop halts RAM usage polling.
func (m *Module) Stop() error {
	m.poller.Stop()
	return nil
}

func (m *Module) refreshMemInfo() {
	total, _, available, err := m.readMemory()
	if err != nil {
		log.Debug("ram: failed to get meminfo", "error", err)
		m.mu.Lock()
		m.hasMetrics = false
		m.mu.Unlock()
		return
	}
	m.mu.Lock()
	m.total = total
	m.available = available
	m.hasMetrics = true
	m.mu.Unlock()
}

// Render produces the RAM render tree (icon + usage text, or ERR).
func (m *Module) Render(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	total := m.total
	available := m.available
	hasMetrics := m.hasMetrics
	icon := m.icon
	iconSrc := m.iconSrc
	padding := m.padding
	segment := m.segment
	m.mu.RUnlock()

	if !hasMetrics || total == 0 || available > total {
		return shared.ErrorRow(padding, iconSrc, icon, "Unavailable"), nil
	}

	used := total - available
	percentage := int(float64(used) / float64(total) * 100)

	usedGB := float64(used) / (1024 * 1024 * 1024)
	totalGB := float64(total) / (1024 * 1024 * 1024)

	text := fmt.Sprintf("%d%%", percentage)
	tooltip := fmt.Sprintf("RAM: %.1f / %.1f GiB", usedGB, totalGB)

	shouldBlink := percentage >= 80

	m.mu.Lock()
	now := time.Now()
	if shouldBlink && now.Sub(m.lastBlink) >= blinkInterval {
		m.blinkState = !m.blinkState
		m.lastBlink = now
	} else if !shouldBlink {
		m.blinkState = false
	}
	blinkState := m.blinkState
	m.mu.Unlock()

	if shouldBlink && blinkState {
		return uicomponent.WithTooltip(shared.MetricRow(
			padding,
			shared.SegmentConfig{},
			iconSrc,
			icon,
			text,
			shared.MustColorPtrFromHex("#ffd166ff"),
			14,
			14,
		), tooltip), nil
	}

	iconFontSize := 14
	textFontSize := 14

	var fg *module.Color
	if shouldBlink {
		fg = shared.MustColorPtrFromHex("#ff8a8aff")
	} else {
		fg = shared.DefaultForeground(segment, shared.MustColorFromHex("#ffffffff"))
	}
	return uicomponent.WithTooltip(shared.MetricRow(padding, segment, iconSrc, icon, text, fg, iconFontSize, textFontSize), tooltip), nil
}

// HandleEvent processes UI events for the Module. Currently a no-op.
func (m *Module) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}

// Def is the component definition for the ram module, used for auto-registration.
type Def struct{}

// ComponentName returns the name of the ram component.
func (Def) ComponentName() string { return "ram" }

// NewComponent creates a new Module instance.
func (Def) NewComponent() uicomponent.RuntimeComponent { return New() }

// RAM is the singleton component definition for auto-registration.
var RAM Def

func (m *Module) readMemory() (uint64, uint64, uint64, error) {
	if m.source != nil {
		return m.source.ReadMemory()
	}
	return readMemInfo()
}
