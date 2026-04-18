package disk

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
	registry.Register("disk", New)
}

type DiskModule struct {
	mu             sync.RWMutex
	mountPoint     string
	updateInterval time.Duration
	icon           string
	iconSrc        string
	padding        [4]int
	segment        config.SegmentConfig
	poller         *shared.Poller
}

func New() module.Module {
	defaultCfg := config.DefaultDiskConfig()
	m := &DiskModule{
		mountPoint:     defaultCfg.MountPoint,
		updateInterval: 30 * time.Second,
		icon:           defaultCfg.Icon,
		iconSrc:        defaultCfg.IconSrc,
		padding:        defaultCfg.Padding,
	}
	m.poller = shared.NewPoller(m.updateInterval, m.pollTick)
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
		m.poller.SetInterval(duration)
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
	m.poller.Start(ctx, host)
	return nil
}

func (m *DiskModule) Stop() error {
	m.poller.Stop()
	return nil
}

func (m *DiskModule) pollTick(ctx context.Context) bool {
	_ = ctx
	return true
}

func (m *DiskModule) Render(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	mount := m.mountPoint
	icon := m.icon
	iconSrc := m.iconSrc
	padding := m.padding
	segment := m.segment
	m.mu.RUnlock()

	used, total, err := sysutil.GetDiskUsage(mount)
	if err != nil {
		log.Debug("disk: failed to get usage", "error", err)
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
