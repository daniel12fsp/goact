package disk

import (
	"context"
	"fmt"
	"sync"
	"time"

	"my_bar/internal/config"
	"my_bar/internal/flex"
	"my_bar/internal/log"
	"my_bar/internal/bar_components"
	"my_bar/internal/registry"
	"my_bar/internal/sysutil"
	"my_bar/internal/ui/components"
)

type DiskModule struct {
	mu             sync.RWMutex
	host           module.ModuleHost
	stopChan       chan struct{}
	mountPoint     string
	updateInterval time.Duration
	icon           string
	iconSrc        string
	padding        [4]int
	segment        config.SegmentConfig
}

var _ components.Component = (*DiskModule)(nil)

func init() {
	registry.Register("disk", New)
}

func New() module.Module {
	defaultCfg := config.DefaultDiskConfig()
	return &DiskModule{
		mountPoint:     defaultCfg.MountPoint,
		updateInterval: 30 * time.Second,
		stopChan:       make(chan struct{}),
		icon:           defaultCfg.Icon,
		iconSrc:        defaultCfg.IconSrc,
		padding:        defaultCfg.Padding,
	}
}

func (m *DiskModule) Name() string {
	return "disk"
}

func (m *DiskModule) Capabilities() []module.Capability {
	return nil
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
	m.mu.Lock()
	m.host = host
	m.stopChan = make(chan struct{})
	m.mu.Unlock()

	go m.updateLoop(ctx)
	return nil
}

func (m *DiskModule) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	select {
	case <-m.stopChan:
	default:
		close(m.stopChan)
	}

	return nil
}

func (m *DiskModule) updateLoop(ctx context.Context) {
	ticker := time.NewTicker(m.updateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-m.stopChan:
			return
		case <-ctx.Done():
			return
		case <-ticker.C:
			if m.host != nil {
				m.host.Schedule(0, func() {})
			}
		}
	}
}

func (m *DiskModule) Render(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	mount := m.mountPoint
	icon := m.icon
	iconSrc := m.iconSrc
	padding := m.padding
	m.mu.RUnlock()

	used, total, err := sysutil.GetDiskUsage(mount)
	if err != nil {
		log.Debug("disk: failed to get usage", "error", err)
		return &module.RenderTree{
			Root: &module.Node{
				Type: module.NodeContainer,
				Style: module.Style{
					Padding: padding,
				},
				Children: []*module.Node{
					{
						Type:    module.NodeIcon,
						IconSrc: iconSrc,
						Text:    icon,
						Style: module.Style{
							Color:   &module.Color{R: 255, G: 255, B: 255, A: 255},
							Padding: [4]int{0, 5, 0, 0},
						},
					},
					{
						Type: module.NodeText,
						Text: "ERR",
						Style: module.Style{
							Color: &module.Color{R: 255, G: 100, B: 100, A: 255},
						},
					},
				},
			},
		}, nil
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
	fg := colorConfigToModule(m.segment.Foreground)
	if fg == nil {
		fg = &module.Color{R: 255, G: 255, B: 255, A: 255}
	}

	return &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Style: module.Style{
				Padding:      padding,
				Background:   colorConfigToModule(m.segment.Background),
				BorderRadius: m.segment.BorderRadius,
				SeparatorBg:  colorConfigToModule(m.segment.SeparatorBackground),
			},
			Children: []*module.Node{
				{
					Type:    module.NodeIcon,
					IconSrc: iconSrc,
					Text:    icon,
					Style: module.Style{
						Color:    fg,
						FontSize: iconFontSize,
						Padding:  [4]int{0, 5, 0, 0},
					},
				},
				{
					Type: module.NodeText,
					Text: text,
					Style: module.Style{
						Color:    fg,
						FontSize: textFontSize,
					},
				},
			},
		},
	}, nil
}

func (m *DiskModule) SetPosition(x int) {}

func (m *DiskModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}

func (m *DiskModule) Trigger(ctx context.Context, requestUpdate func()) {
	_ = ctx
	if requestUpdate != nil {
		requestUpdate()
	}
}

func (m *DiskModule) GetLayout() flex.Item {
	return flex.Item{}
}

func (m *DiskModule) Handle(ctx context.Context, ev components.Event) bool {
	return m.HandleEvent(ctx, module.UIEvent{
		Type:   module.UIEventType(ev.Type),
		Target: module.WindowHandle(ev.Target),
		X:      ev.X,
		Y:      ev.Y,
		KeySym: ev.KeySym,
	})
}

func colorConfigToModule(c *config.ColorConfig) *module.Color {
	if c == nil {
		return nil
	}
	return &module.Color{R: c.R, G: c.G, B: c.B, A: c.A}
}
