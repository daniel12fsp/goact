package ram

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
	registry.Register("ram", New)
}

type RamModule struct {
	mu             sync.RWMutex
	updateInterval time.Duration
	blinkState     bool
	lastBlink      time.Time
	icon           string
	iconSrc        string
	padding        [4]int
	segment        config.SegmentConfig
	poller         *shared.Poller
}

const blinkInterval = 500 * time.Millisecond

func New() module.Module {
	defaults := config.DefaultRAMConfig()
	m := &RamModule{
		updateInterval: 2 * time.Second,
		icon:           defaults.Icon,
		iconSrc:        defaults.IconSrc,
		padding:        defaults.Padding,
	}
	m.poller = shared.NewPoller(m.updateInterval, m.pollTick)
	return m
}

func (m *RamModule) Configure(cfg interface{}) error {
	ramCfg, ok := cfg.(*config.RAMConfig)
	if !ok {
		return fmt.Errorf("invalid config type for ram module")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if ramCfg.UpdateInterval != "" {
		duration, err := time.ParseDuration(ramCfg.UpdateInterval)
		if err != nil {
			return fmt.Errorf("invalid update_interval: %w", err)
		}
		m.updateInterval = duration
		m.poller.SetInterval(duration)
	}

	if ramCfg.Icon != "" {
		m.icon = ramCfg.Icon
	}

	if ramCfg.IconSrc != "" {
		m.iconSrc = ramCfg.IconSrc
	}

	m.padding = ramCfg.Padding
	m.segment = ramCfg.Segment
	return nil
}

func (m *RamModule) Start(ctx context.Context, host module.ModuleHost) error {
	m.poller.Start(ctx, host)
	return nil
}

func (m *RamModule) Stop() error {
	m.poller.Stop()
	return nil
}

func (m *RamModule) pollTick(ctx context.Context) bool {
	_ = ctx
	return true
}

func (m *RamModule) Render(ctx context.Context) (*module.RenderTree, error) {
	total, _, available, err := sysutil.GetMemInfo()
	if err != nil {
		log.Debug("ram: failed to get meminfo", "error", err)
		m.mu.RLock()
		icon := m.icon
		iconSrc := m.iconSrc
		padding := m.padding
		m.mu.RUnlock()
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

	used := total - available
	percentage := int((used * 100) / total)

	usedGB := float64(used) / (1024 * 1024 * 1024)
	totalGB := float64(total) / (1024 * 1024 * 1024)

	text := fmt.Sprintf("%.1fG/%.1fG %d%%", usedGB, totalGB, percentage)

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
	icon := m.icon
	iconSrc := m.iconSrc
	padding := m.padding
	segment := m.segment
	m.mu.Unlock()

	if shouldBlink && blinkState {
		return shared.MetricRow(
			padding,
			config.SegmentConfig{},
			iconSrc,
			icon,
			text,
			&module.Color{R: 255, G: 100, B: 100, A: 128},
			14,
			12,
		), nil
	}

	iconFontSize := 14
	textFontSize := 12

	var fg *module.Color
	if shouldBlink {
		fg = &module.Color{R: 255, G: 100, B: 100, A: 255}
	} else {
		fg = shared.DefaultForeground(segment, module.Color{R: 255, G: 255, B: 255, A: 255})
	}
	return shared.MetricRow(padding, segment, iconSrc, icon, text, fg, iconFontSize, textFontSize), nil
}

func (m *RamModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}
