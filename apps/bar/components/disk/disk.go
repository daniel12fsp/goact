package disk

import (
	"context"
	"fmt"
	"sync"
	"time"

	module "bar/components"
	"bar/components/shared"
	"ui_toolkit/log"
	uicomponent "ui_toolkit/ui/components"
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
	poller         shared.Poller
}

type Option func(*DiskModule)

func WithConfig(cfg componentConfig) Option {
	return func(m *DiskModule) {
		m.applyConfig(cfg)
	}
}

func New(opts ...Option) module.Component {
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
	m.mu.RLock()
	interval := m.updateInterval
	m.mu.RUnlock()
	m.poller.Start(ctx)
	m.poller.Trigger(ctx, interval, 30*time.Second, m.refreshDiskUsage, nil)
	_ = host
	return nil
}

func (m *DiskModule) Stop() error {
	m.poller.Stop()
	return nil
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
	usedGB := float64(used) / (1024 * 1024 * 1024)
	totalGB := float64(total) / (1024 * 1024 * 1024)

	text := fmt.Sprintf("%.1fG/%.1fG %d%%", usedGB, totalGB, percentage)

	iconFontSize := 14
	textFontSize := 12
	fg := shared.DefaultForeground(segment, shared.MustColorFromHex("#ffffffff"))
	return shared.MetricRow(padding, segment, iconSrc, icon, text, fg, iconFontSize, textFontSize), nil
}

func (m *DiskModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}

type Def struct{}

func (Def) ComponentName() string                      { return "disk" }
func (Def) NewComponent() uicomponent.RuntimeComponent { return New() }

var Disk Def
