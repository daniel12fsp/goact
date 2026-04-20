package disk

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

type DiskModule struct {
	mu             sync.RWMutex
	triggerOnce    sync.Once
	mountPoint     string
	updateInterval time.Duration
	used           uint64
	total          uint64
	hasMetrics     bool
	icon           string
	iconSrc        string
	padding        [4]int
	segment        config.SegmentConfig
}

func New() module.Module {
	defaultCfg := defaultConfig()
	m := &DiskModule{
		mountPoint:     defaultCfg.MountPoint,
		updateInterval: defaultCfg.UpdateInterval,
		icon:           defaultCfg.Icon,
		iconSrc:        defaultCfg.IconSrc,
		padding:        defaultCfg.Padding,
		segment:        defaultCfg.Segment,
	}
	return m
}

func (m *DiskModule) Configure(cfg interface{}) error {
	diskCfg, ok := cfg.(*config.DiskConfig)
	if !ok {
		return fmt.Errorf("invalid config type for disk module")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if diskCfg.UpdateInterval != "" {
		duration, err := time.ParseDuration(diskCfg.UpdateInterval)
		if err != nil {
			return fmt.Errorf("invalid update_interval: %w", err)
		}
		m.updateInterval = duration
	}

	if diskCfg.MountPoint != "" {
		m.mountPoint = diskCfg.MountPoint
	}

	if diskCfg.Icon != "" {
		m.icon = diskCfg.Icon
	}

	if diskCfg.IconSrc != "" {
		m.iconSrc = diskCfg.IconSrc
	}

	m.padding = diskCfg.Padding
	m.segment = diskCfg.Segment
	return nil
}

func (m *DiskModule) Start(ctx context.Context, host module.ModuleHost) error {
	_ = ctx
	_ = host
	return nil
}

func (m *DiskModule) Stop() error {
	return nil
}

func (m *DiskModule) Trigger(ctx context.Context, requestUpdate func()) {
	m.triggerOnce.Do(func() {
		m.refreshDiskUsage()
		if requestUpdate != nil {
			requestUpdate()
		}

		m.mu.RLock()
		interval := m.updateInterval
		m.mu.RUnlock()
		if interval <= 0 {
			interval = 30 * time.Second
		}

		ticker := time.NewTicker(interval)
		go func() {
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					m.refreshDiskUsage()
					if requestUpdate != nil {
						requestUpdate()
					}
				}
			}
		}()
	})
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
