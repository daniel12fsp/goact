package battery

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

const (
	BatteryStatusCharging = "Charging"
	BatteryStatusFull     = "Full"
)

type BatteryModule struct {
	mu             sync.RWMutex
	updateInterval time.Duration
	capacity       int
	status         string
	blinkState     bool
	lastBlink      time.Time
	icons          BatteryIcons
	iconSrcs       BatteryIcons
	padding        [4]int
	segment        shared.SegmentConfig
	hasInfo        bool
	poller         shared.Poller
}

type Option func(*BatteryModule)

func WithConfig(cfg componentConfig) Option {
	return func(m *BatteryModule) {
		m.applyConfig(cfg)
	}
}

const batteryBlinkInterval = 600 * time.Millisecond

func New(opts ...Option) module.Component {
	defaults := defaultConfig()
	m := &BatteryModule{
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

func (m *BatteryModule) Configure(cfg interface{}) error {
	batteryCfg, ok := cfg.(componentConfig)
	if !ok {
		return fmt.Errorf("invalid config type for battery module")
	}
	m.applyConfig(batteryCfg)
	return nil
}

func (m *BatteryModule) applyConfig(batteryCfg componentConfig) {

	m.mu.Lock()
	defer m.mu.Unlock()

	m.updateInterval = batteryCfg.UpdateInterval
	m.icons = batteryCfg.Icons
	m.iconSrcs = batteryCfg.ImageSrcs
	m.padding = batteryCfg.Padding
	m.segment = batteryCfg.Segment
}

func (m *BatteryModule) Start(ctx context.Context, host module.ModuleHost) error {
	m.mu.RLock()
	interval := m.updateInterval
	m.mu.RUnlock()
	m.poller.Start(ctx)
	m.poller.Trigger(ctx, interval, 5*time.Second, m.refreshBatteryInfo, nil)
	_ = host
	return nil
}

func (m *BatteryModule) Stop() error {
	m.poller.Stop()
	return nil
}

func (m *BatteryModule) refreshBatteryInfo() {
	capacity, status, err := readBatteryInfo()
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

func (m *BatteryModule) getBatteryIcon(capacity int, status string) string {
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

func (m *BatteryModule) getImageSrc(capacity int, status string) string {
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

func (m *BatteryModule) Render(ctx context.Context) (*module.RenderTree, error) {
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

	m.mu.Lock()
	now := time.Now()
	if shouldBlink && now.Sub(m.lastBlink) >= batteryBlinkInterval {
		m.blinkState = !m.blinkState
		m.lastBlink = now
	} else if !shouldBlink {
		m.blinkState = false
	}
	blinkState := m.blinkState
	m.mu.Unlock()

	if shouldBlink && blinkState {
		return m.renderLowBatteryBlink(padding, segment), nil
	}

	icon := m.getBatteryIcon(capacity, status)
	iconSrc := m.getImageSrc(capacity, status)
	color := getBatteryColor(capacity, status)

	return m.renderNormal(iconSrc, icon, color, padding, segment), nil
}

func (m *BatteryModule) renderNA(fg *module.Color, padding [4]int, segment shared.SegmentConfig) *module.RenderTree {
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

func (m *BatteryModule) renderLowBatteryBlink(padding [4]int, segment shared.SegmentConfig) *module.RenderTree {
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

func (m *BatteryModule) renderNormal(iconSrc, icon string, color *module.Color, padding [4]int, segment shared.SegmentConfig) *module.RenderTree {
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

func (m *BatteryModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}

func colorConfigToModule(c *shared.ColorConfig) *module.Color {
	return shared.ColorFromConfig(c)
}

type Def struct{}

func (Def) ComponentName() string                      { return "battery" }
func (Def) NewComponent() uicomponent.RuntimeComponent { return New() }

var Battery Def
