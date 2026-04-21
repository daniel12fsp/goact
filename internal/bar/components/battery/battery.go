package battery

import (
	"context"
	"fmt"
	"sync"
	"time"

	module "my_bar/internal/bar/components"
	"my_bar/internal/bar/components/shared"
	"my_bar/internal/log"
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
	runCtx         context.Context
	runCancel      context.CancelFunc
	polling        bool
	pollWG         sync.WaitGroup
}

type Option func(*BatteryModule)

func WithConfig(cfg componentConfig) Option {
	return func(m *BatteryModule) {
		m.applyConfig(cfg)
	}
}

const batteryBlinkInterval = 600 * time.Millisecond

func New(opts ...Option) module.Module {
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
	m.mu.Lock()
	if m.runCancel == nil {
		m.runCtx, m.runCancel = context.WithCancel(ctx)
	}
	m.mu.Unlock()
	_ = host
	return nil
}

func (m *BatteryModule) Stop() error {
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

func (m *BatteryModule) Trigger(ctx context.Context, requestUpdate func()) {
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

	m.refreshBatteryInfo()
	if requestUpdate != nil {
		requestUpdate()
	}

	if interval <= 0 {
		interval = 5 * time.Second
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
				m.refreshBatteryInfo()
				if requestUpdate != nil {
					requestUpdate()
				}
			}
		}
	}()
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
	if capacity >= 100 || status == "Full" {
		return &module.Color{R: 255, G: 255, B: 255, A: 255}
	}

	if status == BatteryStatusCharging {
		return &module.Color{R: 255, G: 255, B: 255, A: 255}
	}

	if capacity < 15 {
		return &module.Color{R: 255, G: 255, B: 255, A: 255}
	}

	return &module.Color{R: 255, G: 255, B: 255, A: 255}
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
		naFg = &module.Color{R: 255, G: 255, B: 255, A: 255}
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
						Color:    &module.Color{R: 255, G: 255, B: 255, A: 128},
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
