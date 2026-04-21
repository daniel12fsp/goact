package ram

import (
	"context"
	"fmt"
	"sync"
	"time"

	module "my_bar/internal/bar/components"
	"my_bar/internal/bar/components/shared"
	"my_bar/internal/log"
)

type RamModule struct {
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
	runCtx         context.Context
	runCancel      context.CancelFunc
	polling        bool
	pollWG         sync.WaitGroup
}

type Option func(*RamModule)

func WithConfig(cfg componentConfig) Option {
	return func(m *RamModule) {
		m.applyConfig(cfg)
	}
}

const blinkInterval = 500 * time.Millisecond

func New(opts ...Option) module.Module {
	defaults := defaultConfig()
	m := &RamModule{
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

func (m *RamModule) Configure(cfg interface{}) error {
	ramCfg, ok := cfg.(componentConfig)
	if !ok {
		return fmt.Errorf("invalid config type for ram module")
	}
	m.applyConfig(ramCfg)
	return nil
}

func (m *RamModule) applyConfig(ramCfg componentConfig) {

	m.mu.Lock()
	defer m.mu.Unlock()

	m.updateInterval = ramCfg.UpdateInterval
	m.icon = ramCfg.Icon
	m.iconSrc = ramCfg.ImageSrc
	m.padding = ramCfg.Padding
	m.segment = ramCfg.Segment
}

func (m *RamModule) Start(ctx context.Context, host module.ModuleHost) error {
	m.mu.Lock()
	if m.runCancel == nil {
		m.runCtx, m.runCancel = context.WithCancel(ctx)
	}
	m.mu.Unlock()
	_ = host
	return nil
}

func (m *RamModule) Stop() error {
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

func (m *RamModule) Trigger(ctx context.Context, requestUpdate func()) {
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

	m.refreshMemInfo()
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
				m.refreshMemInfo()
				if requestUpdate != nil {
					requestUpdate()
				}
			}
		}
	}()
}

func (m *RamModule) refreshMemInfo() {
	total, _, available, err := readMemInfo()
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

func (m *RamModule) Render(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	total := m.total
	available := m.available
	hasMetrics := m.hasMetrics
	icon := m.icon
	iconSrc := m.iconSrc
	padding := m.padding
	segment := m.segment
	m.mu.RUnlock()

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
	m.mu.Unlock()

	if shouldBlink && blinkState {
		return shared.MetricRow(
			padding,
			shared.SegmentConfig{},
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
