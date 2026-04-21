package disk

import (
	"context"
	"fmt"
	"sync"
	"time"

	module "my_bar/internal/bar/components"
	"my_bar/internal/bar/components/shared"
	"my_bar/internal/log"
)

type DiskModule struct {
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
	runCtx         context.Context
	runCancel      context.CancelFunc
	polling        bool
	pollWG         sync.WaitGroup
}

type Option func(*DiskModule)

func WithConfig(cfg componentConfig) Option {
	return func(m *DiskModule) {
		m.applyConfig(cfg)
	}
}

func New(opts ...Option) module.Module {
	defaultCfg := defaultConfig()
	m := &DiskModule{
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

func (m *DiskModule) Configure(cfg interface{}) error {
	diskCfg, ok := cfg.(componentConfig)
	if !ok {
		return fmt.Errorf("invalid config type for disk module")
	}
	m.applyConfig(diskCfg)
	return nil
}

func (m *DiskModule) applyConfig(diskCfg componentConfig) {

	m.mu.Lock()
	defer m.mu.Unlock()

	m.mountPoint = diskCfg.MountPoint
	m.updateInterval = diskCfg.UpdateInterval
	m.icon = diskCfg.Icon
	m.iconSrc = diskCfg.ImageSrc
	m.padding = diskCfg.Padding
	m.segment = diskCfg.Segment
}

func (m *DiskModule) Start(ctx context.Context, host module.ModuleHost) error {
	m.mu.Lock()
	if m.runCancel == nil {
		m.runCtx, m.runCancel = context.WithCancel(ctx)
	}
	m.mu.Unlock()
	_ = host
	return nil
}

func (m *DiskModule) Stop() error {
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

func (m *DiskModule) Trigger(ctx context.Context, requestUpdate func()) {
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

	m.refreshDiskUsage()
	if requestUpdate != nil {
		requestUpdate()
	}

	if interval <= 0 {
		interval = 30 * time.Second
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
				m.refreshDiskUsage()
				if requestUpdate != nil {
					requestUpdate()
				}
			}
		}
	}()
}

func (m *DiskModule) refreshDiskUsage() {
	m.mu.RLock()
	mount := m.mountPoint
	m.mu.RUnlock()

	used, total, err := readDiskUsage(mount)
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

func (m *DiskModule) Render(ctx context.Context) (*module.RenderTree, error) {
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

	percentage := int((used * 100) / total)
	var usedGB float64
	if used < 1024*1024*1024 {
		usedGB = float64(used) / (1024 * 1024 * 1024)
	} else {
		usedGB = float64(used) / (1024 * 1024 * 1024)
	}

	var totalGB float64 = float64(total) / (1024 * 1024 * 1024)

	text := fmt.Sprintf("%.1fG/%.1fG %d%%", usedGB, totalGB, percentage)

	iconFontSize := 14
	textFontSize := 12
	fg := shared.DefaultForeground(segment, module.Color{R: 255, G: 255, B: 255, A: 255})
	return shared.MetricRow(padding, segment, iconSrc, icon, text, fg, iconFontSize, textFontSize), nil
}

func (m *DiskModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}
