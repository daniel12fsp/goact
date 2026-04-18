package cpu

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
	registry.Register("cpu", New)
}

type CPUModule struct {
	mu             sync.RWMutex
	updateInterval time.Duration
	icon           string
	iconSrc        string
	padding        [4]int
	segment        config.SegmentConfig
	poller         *shared.Poller
}

func New() module.Module {
	defaults := config.DefaultCPUConfig()
	m := &CPUModule{
		updateInterval: 2 * time.Second,
		icon:           defaults.Icon,
		iconSrc:        defaults.IconSrc,
		padding:        defaults.Padding,
	}
	m.poller = shared.NewPoller(m.updateInterval, m.pollTick)
	return m
}

func (m *CPUModule) Configure(cfg interface{}) error {
	cpuCfg, ok := cfg.(*config.CPUConfig)
	if !ok {
		return fmt.Errorf("invalid config type for cpu module")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if cpuCfg.UpdateInterval != "" {
		duration, err := time.ParseDuration(cpuCfg.UpdateInterval)
		if err != nil {
			return fmt.Errorf("invalid update_interval: %w", err)
		}
		m.updateInterval = duration
		m.poller.SetInterval(duration)
	}

	if cpuCfg.Icon != "" {
		m.icon = cpuCfg.Icon
	}

	if cpuCfg.IconSrc != "" {
		m.iconSrc = cpuCfg.IconSrc
	}

	m.padding = cpuCfg.Padding
	m.segment = cpuCfg.Segment
	return nil
}

func (m *CPUModule) Start(ctx context.Context, host module.ModuleHost) error {
	m.poller.Start(ctx, host)
	return nil
}

func (m *CPUModule) Stop() error {
	m.poller.Stop()
	return nil
}

func (m *CPUModule) pollTick(ctx context.Context) bool {
	_ = ctx
	return true
}

func (m *CPUModule) Render(ctx context.Context) (*module.RenderTree, error) {
	usage, err := sysutil.GetCPUUsage()
	if err != nil {
		log.Debug("cpu: failed to get usage", "error", err)
		m.mu.RLock()
		icon := m.icon
		iconSrc := m.iconSrc
		padding := m.padding
		m.mu.RUnlock()
		return shared.ErrorRow(padding, iconSrc, icon, "ERR"), nil
	}

	text := fmt.Sprintf("%.0f%%", usage)

	m.mu.RLock()
	icon := m.icon
	iconSrc := m.iconSrc
	padding := m.padding
	segment := m.segment
	m.mu.RUnlock()

	iconFontSize := 14
	textFontSize := 12
	fg := shared.DefaultForeground(segment, module.Color{R: 255, G: 255, B: 255, A: 255})
	return shared.MetricRow(padding, segment, iconSrc, icon, text, fg, iconFontSize, textFontSize), nil
}

func (m *CPUModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}
