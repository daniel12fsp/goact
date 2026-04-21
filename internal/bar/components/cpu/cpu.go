package cpu

import (
	"context"
	"fmt"
	"sync"
	"time"

	module "my_bar/internal/bar/components"
	"my_bar/internal/bar/components/shared"
	"my_bar/internal/log"
)

type CPUModule struct {
	mu             sync.RWMutex
	updateInterval time.Duration
	usage          float64
	hasUsage       bool
	icon           string
	iconSrc        string
	padding        [4]int
	segment        shared.SegmentConfig
	runCtx         context.Context
	runCancel      context.CancelFunc
	polling        bool
	pollWG         sync.WaitGroup
}

type Option func(*CPUModule)

func WithConfig(cfg componentConfig) Option {
	return func(m *CPUModule) {
		m.applyConfig(cfg)
	}
}

func New(opts ...Option) module.Module {
	defaults := defaultConfig()
	m := &CPUModule{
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

func (m *CPUModule) Configure(cfg interface{}) error {
	cpuCfg, ok := cfg.(componentConfig)
	if !ok {
		return fmt.Errorf("invalid config type for cpu module")
	}
	m.applyConfig(cpuCfg)
	return nil
}

func (m *CPUModule) applyConfig(cpuCfg componentConfig) {

	m.mu.Lock()
	defer m.mu.Unlock()

	m.updateInterval = cpuCfg.UpdateInterval
	m.icon = cpuCfg.Icon
	m.iconSrc = cpuCfg.ImageSrc
	m.padding = cpuCfg.Padding
	m.segment = cpuCfg.Segment
}

func (m *CPUModule) Start(ctx context.Context, host module.ModuleHost) error {
	m.mu.Lock()
	if m.runCancel == nil {
		m.runCtx, m.runCancel = context.WithCancel(ctx)
	}
	m.mu.Unlock()
	_ = host
	return nil
}

func (m *CPUModule) Stop() error {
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

func (m *CPUModule) Trigger(ctx context.Context, requestUpdate func()) {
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

	m.refreshUsage()
	if requestUpdate != nil {
		requestUpdate()
	}

	if interval <= 0 {
		interval = 2 * time.Second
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
				m.refreshUsage()
				if requestUpdate != nil {
					requestUpdate()
				}
			}
		}
	}()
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
