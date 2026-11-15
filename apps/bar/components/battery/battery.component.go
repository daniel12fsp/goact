package battery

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

const (
	// BatteryStatusCharging indicates the battery is actively charging.
	BatteryStatusCharging = "Charging"
	// BatteryStatusFull indicates the battery is fully charged.
	BatteryStatusFull = "Full"
)

// Module renders battery capacity, charging status, and low-battery
// blinking alerts in the bar.
type Module struct {
	source         InfoSource
	mu             sync.RWMutex
	updateInterval time.Duration
	capacity       int
	status         string
	blinkState     bool
	lastBlink      time.Time
	icons          Icons
	iconSrcs       Icons
	padding        [4]int
	segment        shared.SegmentConfig
	hasInfo        bool
	poller         shared.Poller
}

// Option is a functional option for configuring a Module.
type Option func(*Module)

// WithSource supplies the live data source for this component.
// A nil source preserves the default system implementation.
func WithSource(source InfoSource) Option {
	return func(m *Module) { m.source = source }
}

// WithConfig returns an Option that applies the given component configuration
// to a Module.
func WithConfig(cfg componentConfig) Option {
	return func(m *Module) {
		m.applyConfig(cfg)
	}
}

const batteryBlinkInterval = 600 * time.Millisecond

// New creates a new Module with the given options.
func New(opts ...Option) module.Component {
	defaults := defaultConfig()
	m := &Module{
		updateInterval: defaults.UpdateInterval,
		icons:          defaults.Icons,
		iconSrcs:       defaults.Icons,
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
	batteryCfg, ok := cfg.(componentConfig)
	if !ok {
		return fmt.Errorf("invalid config type for battery module")
	}
	m.applyConfig(batteryCfg)
	return nil
}

func (m *Module) applyConfig(batteryCfg componentConfig) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.updateInterval = batteryCfg.UpdateInterval
	m.icons = batteryCfg.Icons
	m.iconSrcs = batteryCfg.ImageSrcs
	m.padding = batteryCfg.Padding
	m.segment = batteryCfg.Segment
}

// Start begins periodic battery info polling.
func (m *Module) Start(ctx context.Context, host module.Host) error {
	m.mu.RLock()
	interval := m.updateInterval
	m.mu.RUnlock()
	m.poller.Start(ctx)
	m.poller.Trigger(ctx, interval, 5*time.Second, m.refreshBatteryInfo, nil)
	_ = host
	return nil
}

// Stop halts battery info polling.
func (m *Module) Stop() error {
	m.poller.Stop()
	return nil
}

func (m *Module) refreshBatteryInfo() {
	capacity, status, err := m.readInfo()
	if err != nil {
		log.Debug("battery: failed to get info", "error", err)
		m.mu.Lock()
		m.hasInfo = false
		m.mu.Unlock()
		return
	}
	m.mu.Lock()
	m.capacity = capacity
	m.status = status
	m.hasInfo = true
	m.mu.Unlock()
}

func (m *Module) getBatteryIcon(capacity int, status string) string {
	m.mu.RLock()
	icons := m.icons
	m.mu.RUnlock()

	if status == BatteryStatusCharging {
		return icons.Charging
	}

	if status == BatteryStatusFull || capacity >= 100 {
		return icons.Full
	}

	if capacity < 15 {
		return icons.Low
	}

	return icons.Discharging
}

func (m *Module) getImageSrc(capacity int, status string) string {
	m.mu.RLock()
	iconSrcs := m.iconSrcs
	m.mu.RUnlock()

	if status == BatteryStatusCharging {
		return iconSrcs.ChargingImageSrc
	}
	if status == BatteryStatusFull || capacity >= 100 {
		return iconSrcs.FullImageSrc
	}
	if capacity < 15 {
		return iconSrcs.LowImageSrc
	}
	return iconSrcs.DischargingImageSrc
}

func getBatteryColor(capacity int, status string) *module.Color {
	if capacity >= 100 || status == BatteryStatusFull {
		return shared.MustColorPtrFromHex("#1e1e1eff")
	}

	if status == BatteryStatusCharging {
		return shared.MustColorPtrFromHex("#1e1e1eff")
	}

	if capacity < 15 {
		return shared.MustColorPtrFromHex("#7a1111ff")
	}

	if capacity < 30 {
		return shared.MustColorPtrFromHex("#5f3a00ff")
	}

	return shared.MustColorPtrFromHex("#1e1e1eff")
}

// Render produces the battery render tree (icon + percentage, or N/A).
func (m *Module) Render(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	capacity := m.capacity
	status := m.status
	hasInfo := m.hasInfo
	padding := m.padding
	segment := m.segment
	m.mu.RUnlock()

	naFg := colorConfigToModule(segment.Foreground)
	if naFg == nil {
		naFg = shared.MustColorPtrFromHex("#ffffffff")
	}

	if !hasInfo || status == "" {
		return m.renderNA(naFg, padding, segment), nil
	}

	shouldBlink := capacity < 15 && status != BatteryStatusCharging

	blinkState := m.updateBlinkState(shouldBlink)

	if shouldBlink && blinkState {
		return m.renderLowBatteryBlink(padding, segment), nil
	}
	if shouldBlink && !blinkState {
		return m.renderLowBatteryBlinkOff(padding, segment), nil
	}

	icon := m.getBatteryIcon(capacity, status)
	iconSrc := m.getImageSrc(capacity, status)
	color := getBatteryColor(capacity, status)

	return m.renderNormal(iconSrc, icon, color, padding, segment), nil
}

func (m *Module) updateBlinkState(shouldBlink bool) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	if shouldBlink && now.Sub(m.lastBlink) >= batteryBlinkInterval {
		m.blinkState = !m.blinkState
		m.lastBlink = now
	} else if !shouldBlink {
		m.blinkState = false
	}
	return m.blinkState
}

func (m *Module) renderNA(fg *module.Color, padding [4]int, segment shared.SegmentConfig) *module.RenderTree {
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
					Type:     module.NodeImage,
					ImageSrc: "",
					ImageAlt: "battery",
					Text:     "",
					Style: module.Style{
						Color:   fg,
						Padding: [4]int{0, 5, 0, 0},
					},
				},
				{
					Type: module.NodeText,
					Text: "N/A",
					Style: module.Style{
						Color: fg,
					},
				},
			},
		},
	}
}

func (m *Module) renderLowBatteryBlink(padding [4]int, segment shared.SegmentConfig) *module.RenderTree {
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
					Type:     module.NodeImage,
					ImageSrc: "battery-low.svg",
					ImageAlt: "battery low",
					Text:     m.getBatteryIcon(m.capacity, m.status),
					Style: module.Style{
						Color:    shared.MustColorPtrFromHex("#ffffff80"),
						FontSize: 14,
						Padding:  [4]int{0, 5, 0, 0},
					},
				},
			},
		},
	}
}

func (m *Module) renderLowBatteryBlinkOff(padding [4]int, segment shared.SegmentConfig) *module.RenderTree {
	color := getBatteryColor(m.capacity, m.status)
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
					Type:     module.NodeImage,
					ImageSrc: "battery-low.svg",
					ImageAlt: "battery low",
					Text:     m.getBatteryIcon(m.capacity, m.status),
					Style: module.Style{
						Color:    color,
						FontSize: 14,
						Padding:  [4]int{0, 5, 0, 0},
					},
				},
			},
		},
	}
}

func (m *Module) renderNormal(iconSrc, icon string, color *module.Color, padding [4]int, segment shared.SegmentConfig) *module.RenderTree {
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
					Type:     module.NodeImage,
					ImageSrc: iconSrc,
					ImageAlt: icon,
					Text:     icon,
					Style: module.Style{
						Color:    color,
						FontSize: 14,
						Padding:  [4]int{0, 5, 0, 0},
					},
				},
				{
					Type: module.NodeText,
					Text: fmt.Sprintf("%d%%", m.capacity),
					Style: module.Style{
						Color:    color,
						FontSize: 12,
					},
				},
			},
		},
	}
}

// HandleEvent processes UI events for the Module. Currently a no-op.
func (m *Module) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}

func colorConfigToModule(c *shared.ColorConfig) *module.Color {
	return shared.ColorFromConfig(c)
}

// Def is the component definition for the battery module, used for
// auto-registration.
type Def struct{}

// ComponentName returns the name of the battery component.
func (Def) ComponentName() string { return "battery" }

// NewComponent creates a new Module instance.
func (Def) NewComponent() uicomponent.RuntimeComponent { return New() }

// Battery is the singleton component definition for auto-registration.
var Battery Def

func (m *Module) readInfo() (int, string, error) {
	if m.source != nil {
		return m.source.ReadBatteryInfo()
	}
	return readBatteryInfo()
}
