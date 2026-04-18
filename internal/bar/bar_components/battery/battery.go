package battery

import (
	"context"
	"fmt"
	"sync"
	"time"

	"my_bar/internal/bar/bar_components"
	"my_bar/internal/bar/bar_components/registry"
	"my_bar/internal/bar/bar_components/shared"
	"my_bar/internal/config"
	"my_bar/internal/log"
	"my_bar/internal/sysutil"
)

func init() {
	registry.Register("battery", New)
}

type BatteryModule struct {
	mu             sync.RWMutex
	updateInterval time.Duration
	capacity       int
	status         string
	blinkState     bool
	lastBlink      time.Time
	icons          config.BatteryIcons
	iconSrcs       config.BatteryIcons
	padding        [4]int
	segment        config.SegmentConfig
	poller         *shared.Poller
}

const batteryBlinkInterval = 600 * time.Millisecond

func New() module.Module {
	defaults := config.DefaultBatteryConfig()
	m := &BatteryModule{
		updateInterval: 5 * time.Second,
		icons:          defaults.Icons,
		iconSrcs:       defaults.Icons,
		padding:        defaults.Padding,
	}
	m.poller = shared.NewPoller(m.updateInterval, m.pollTick)
	return m
}

func (m *BatteryModule) Configure(cfg interface{}) error {
	batteryCfg, ok := cfg.(*config.BatteryConfig)
	if !ok {
		return fmt.Errorf("invalid config type for battery module")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if batteryCfg.UpdateInterval != "" {
		duration, err := time.ParseDuration(batteryCfg.UpdateInterval)
		if err != nil {
			return fmt.Errorf("invalid update_interval: %w", err)
		}
		m.updateInterval = duration
		m.poller.SetInterval(duration)
	}

	m.icons = batteryCfg.Icons
	m.iconSrcs = batteryCfg.Icons
	m.padding = batteryCfg.Padding
	m.segment = batteryCfg.Segment
	return nil
}

func (m *BatteryModule) Start(ctx context.Context, host module.ModuleHost) error {
	m.poller.Start(ctx, host)
	return nil
}

func (m *BatteryModule) Stop() error {
	m.poller.Stop()
	return nil
}

func (m *BatteryModule) pollTick(ctx context.Context) bool {
	_ = ctx
	capacity, status, err := sysutil.GetBatteryInfo()
	if err != nil {
		log.Debug("battery: failed to get info", "error", err)
		return false
	}
	m.mu.Lock()
	m.capacity = capacity
	m.status = status
	m.mu.Unlock()
	return true
}

func (m *BatteryModule) getBatteryIcon(capacity int, status string) string {
	m.mu.RLock()
	icons := m.icons
	m.mu.RUnlock()

	if status == "Charging" {
		if capacity >= 95 {
			return icons.Charging
		} else if capacity >= 85 {
			return icons.Charging
		} else if capacity >= 75 {
			return icons.Charging
		} else if capacity >= 65 {
			return icons.Charging
		} else if capacity >= 55 {
			return icons.Charging
		} else if capacity >= 45 {
			return icons.Charging
		} else if capacity >= 35 {
			return icons.Charging
		} else if capacity >= 25 {
			return icons.Charging
		} else if capacity >= 15 {
			return icons.Charging
		} else {
			return icons.Charging
		}
	}

	if status == "Full" || capacity >= 100 {
		return icons.Full
	}

	if capacity < 15 {
		return icons.Low
	}

	if capacity >= 95 {
		return icons.Discharging
	} else if capacity >= 85 {
		return icons.Discharging
	} else if capacity >= 75 {
		return icons.Discharging
	} else if capacity >= 65 {
		return icons.Discharging
	} else if capacity >= 55 {
		return icons.Discharging
	} else if capacity >= 45 {
		return icons.Discharging
	} else if capacity >= 35 {
		return icons.Discharging
	} else if capacity >= 25 {
		return icons.Discharging
	} else if capacity >= 15 {
		return icons.Discharging
	} else {
		return icons.Low
	}
}

func (m *BatteryModule) getIconSrc(capacity int, status string) string {
	m.mu.RLock()
	iconSrcs := m.iconSrcs
	m.mu.RUnlock()

	if status == "Charging" {
		return iconSrcs.ChargingIconSrc
	}
	if status == "Full" || capacity >= 100 {
		return iconSrcs.FullIconSrc
	}
	if capacity < 15 {
		return iconSrcs.LowIconSrc
	}
	return iconSrcs.DischargingIconSrc
}

func getBatteryColor(capacity int, status string) *module.Color {
	if capacity >= 100 || status == "Full" {
		return &module.Color{R: 100, G: 149, B: 237, A: 255}
	}

	if status == "Charging" {
		return &module.Color{R: 100, G: 200, B: 100, A: 255}
	}

	if capacity < 15 {
		return &module.Color{R: 255, G: 100, B: 100, A: 255}
	}

	return &module.Color{R: 100, G: 200, B: 100, A: 255}
}

func (m *BatteryModule) Render(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	capacity := m.capacity
	status := m.status
	padding := m.padding
	segment := m.segment
	m.mu.RUnlock()

	naFg := colorConfigToModule(segment.Foreground)
	if naFg == nil {
		naFg = &module.Color{R: 255, G: 255, B: 255, A: 255}
	}

	if status == "" {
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
						Type:    module.NodeIcon,
						IconSrc: "",
						Text:    "",
						Style: module.Style{
							Color:   naFg,
							Padding: [4]int{0, 5, 0, 0},
						},
					},
					{
						Type: module.NodeText,
						Text: "N/A",
						Style: module.Style{
							Color: naFg,
						},
					},
				},
			},
		}, nil
	}

	shouldBlink := capacity < 15 && status != "Charging"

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
						Type:    module.NodeIcon,
						IconSrc: "battery-low",
						Text:    m.getBatteryIcon(capacity, status),
						Style: module.Style{
							Color:    &module.Color{R: 255, G: 100, B: 100, A: 128},
							FontSize: 14,
							Padding:  [4]int{0, 5, 0, 0},
						},
					},
				},
			},
		}, nil
	}

	icon := m.getBatteryIcon(capacity, status)
	iconSrc := m.getIconSrc(capacity, status)
	color := getBatteryColor(capacity, status)

	text := fmt.Sprintf("%d%%", capacity)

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
					Type:    module.NodeIcon,
					IconSrc: iconSrc,
					Text:    icon,
					Style: module.Style{
						Color:    color,
						FontSize: 14,
						Padding:  [4]int{0, 5, 0, 0},
					},
				},
				{
					Type: module.NodeText,
					Text: text,
					Style: module.Style{
						Color:    color,
						FontSize: 12,
					},
				},
			},
		},
	}, nil
}

func (m *BatteryModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}

func colorConfigToModule(c *config.ColorConfig) *module.Color {
	return shared.ColorFromConfig(c)
}
