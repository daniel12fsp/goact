package cpu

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

type CPUModule struct {
	mu             sync.RWMutex
	host           module.ModuleHost
	stopChan       chan struct{}
	updateInterval time.Duration
	icon           string
	iconSrc        string
	padding        [4]int
	segment        config.SegmentConfig
}

var _ components.Component = (*CPUModule)(nil)

func init() {
	registry.Register("cpu", New)
}

func New() module.Module {
	defaults := config.DefaultCPUConfig()
	return &CPUModule{
		updateInterval: 2 * time.Second,
		stopChan:       make(chan struct{}),
		icon:           defaults.Icon,
		iconSrc:        defaults.IconSrc,
		padding:        defaults.Padding,
	}
}

func (m *CPUModule) Name() string {
	return "cpu"
}

func (m *CPUModule) Capabilities() []module.Capability {
	return nil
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
	m.mu.Lock()
	m.host = host
	m.stopChan = make(chan struct{})
	m.mu.Unlock()

	go m.updateLoop(ctx)
	return nil
}

func (m *CPUModule) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	select {
	case <-m.stopChan:
	default:
		close(m.stopChan)
	}

	return nil
}

func (m *CPUModule) updateLoop(ctx context.Context) {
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

func (m *CPUModule) Render(ctx context.Context) (*module.RenderTree, error) {
	usage, err := sysutil.GetCPUUsage()
	if err != nil {
		log.Debug("cpu: failed to get usage", "error", err)
		m.mu.RLock()
		icon := m.icon
		iconSrc := m.iconSrc
		padding := m.padding
		m.mu.RUnlock()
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

	text := fmt.Sprintf("%.0f%%", usage)

	m.mu.RLock()
	icon := m.icon
	iconSrc := m.iconSrc
	padding := m.padding
	segment := m.segment
	m.mu.RUnlock()

	iconFontSize := 14
	textFontSize := 12
	fg := colorConfigToModule(segment.Foreground)
	if fg == nil {
		fg = &module.Color{R: 255, G: 255, B: 255, A: 255}
	}

	return &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Style: module.Style{
				Padding:      padding,
				Background:   colorConfigToModule(segment.Background),
				BorderRadius: segment.BorderRadius,
				SeparatorBg:  colorConfigToModule(segment.SeparatorBackground),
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

func (m *CPUModule) SetPosition(x int) {}

func (m *CPUModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}

func (m *CPUModule) Trigger(ctx context.Context, requestUpdate func()) {
	_ = ctx
	if requestUpdate != nil {
		requestUpdate()
	}
}

func (m *CPUModule) GetLayout() flex.Item {
	return flex.Item{}
}

func (m *CPUModule) Handle(ctx context.Context, ev components.Event) bool {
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
