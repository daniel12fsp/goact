package disk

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

// Module renders disk usage (used/total GB and percentage) for a mount point
// in the bar.
type Module struct {
	source         UsageSource
	mu             sync.RWMutex
	mountPoint     string
	updateInterval time.Duration
	used           uint64
	total          uint64
	hasMetrics     bool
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
	defaultCfg := defaultConfig()
	m := &Module{
		mountPoint:     defaultCfg.MountPoint,
		updateInterval: defaultCfg.UpdateInterval,
		icon:           defaultCfg.Icon,
		iconSrc:        defaultCfg.ImageSrc,
		padding:        defaultCfg.Padding,
		segment:        defaultCfg.Segment,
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
	diskCfg, ok := cfg.(componentConfig)
	if !ok {
		return fmt.Errorf("invalid config type for disk module")
	}
	m.applyConfig(diskCfg)
	return nil
}

func (m *Module) applyConfig(diskCfg componentConfig) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.mountPoint = diskCfg.MountPoint
	m.updateInterval = diskCfg.UpdateInterval
	m.icon = diskCfg.Icon
	m.iconSrc = diskCfg.ImageSrc
	m.padding = diskCfg.Padding
	m.segment = diskCfg.Segment
}

// Start begins periodic disk usage polling.
func (m *Module) Start(ctx context.Context, host module.Host) error {
	m.mu.RLock()
	interval := m.updateInterval
	m.mu.RUnlock()
	m.poller.Start(ctx)
	m.poller.Trigger(ctx, interval, 30*time.Second, m.refreshDiskUsage, nil)
	_ = host
	return nil
}

// Stop halts disk usage polling.
func (m *Module) Stop() error {
	m.poller.Stop()
	return nil
}

func (m *Module) refreshDiskUsage() {
	m.mu.RLock()
	mount := m.mountPoint
	m.mu.RUnlock()

	used, total, err := m.readUsage(mount)
	if err != nil {
		log.Debug("disk: failed to get usage", "error", err)
		m.mu.Lock()
		m.hasMetrics = false
		m.mu.Unlock()
		return
	}
	m.mu.Lock()
	m.used = used
	m.total = total
	m.hasMetrics = true
	m.mu.Unlock()
}

// Render produces the disk render tree (icon + usage text, or ERR).
func (m *Module) Render(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	mount := m.mountPoint
	used := m.used
	total := m.total
	hasMetrics := m.hasMetrics
	icon := m.icon
	iconSrc := m.iconSrc
	padding := m.padding
	segment := m.segment
	m.mu.RUnlock()

	_ = mount
	if !hasMetrics {
		return shared.ErrorRow(padding, iconSrc, icon, "ERR"), nil
	}

	if total == 0 {
		return &module.RenderTree{
			Root: &module.Node{
				Type: module.NodeText,
				Text: "0%",
			},
		}, nil
	}

	percentage := int(float64(used) / float64(total) * 100)
	usedGB := float64(used) / (1024 * 1024 * 1024)
	totalGB := float64(total) / (1024 * 1024 * 1024)

	text := fmt.Sprintf("%.1fG/%.1fG %d%%", usedGB, totalGB, percentage)

	iconFontSize := 14
	textFontSize := 12
	fg := shared.DefaultForeground(segment, shared.MustColorFromHex("#ffffffff"))
	return shared.MetricRow(padding, segment, iconSrc, icon, text, fg, iconFontSize, textFontSize), nil
}

// HandleEvent processes UI events for the Module. Currently a no-op.
func (m *Module) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}

// Def is the component definition for the disk module, used for auto-registration.
type Def struct{}

// ComponentName returns the name of the disk component.
func (Def) ComponentName() string { return "disk" }

// NewComponent creates a new Module instance.
func (Def) NewComponent() uicomponent.RuntimeComponent { return New() }

// Disk is the singleton component definition for auto-registration.
var Disk Def

func (m *Module) readUsage(mount string) (uint64, uint64, error) {
	if m.source != nil {
		return m.source.ReadDiskUsage(mount)
	}
	return readDiskUsage(mount)
}
