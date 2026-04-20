package cpu

import (
	"context"
	"fmt"
	"sync"
	"time"

	module "my_bar/internal/bar/components"
	"my_bar/internal/bar/components/shared"
	"my_bar/internal/config"
	"my_bar/internal/log"
)

type CPUModule struct {
	mu             sync.RWMutex
	triggerOnce    sync.Once
	updateInterval time.Duration
	usage          float64
	hasUsage       bool
	icon           string
	iconSrc        string
	padding        [4]int
	segment        config.SegmentConfig
}

func New() module.Module {
	defaults := defaultConfig()
	m := &CPUModule{
		updateInterval: defaults.UpdateInterval,
		icon:           defaults.Icon,
		iconSrc:        defaults.IconSrc,
		padding:        defaults.Padding,
		segment:        defaults.Segment,
	}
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
	_ = ctx
	_ = host
	return nil
}

func (m *CPUModule) Stop() error {
	return nil
}

func (m *CPUModule) Trigger(ctx context.Context, requestUpdate func()) {
	m.triggerOnce.Do(func() {
		m.refreshUsage()
		if requestUpdate != nil {
			requestUpdate()
		}

		m.mu.RLock()
		interval := m.updateInterval
		m.mu.RUnlock()
		if interval <= 0 {
			interval = 2 * time.Second
		}

		ticker := time.NewTicker(interval)
		go func() {
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					m.refreshUsage()
					if requestUpdate != nil {
						requestUpdate()
					}
				}
			}
		}()
	})
}

func (m *CPUModule) refreshUsage() {
	usage, err := readCPUUsage()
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
	fg := shared.DefaultForeground(segment, module.Color{R: 255, G: 255, B: 255, A: 255})
	return shared.MetricRow(padding, segment, iconSrc, icon, text, fg, iconFontSize, textFontSize), nil
}

func (m *CPUModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}
