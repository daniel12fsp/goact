package ram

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

type RamModule struct {
	mu             sync.RWMutex
	host           module.ModuleHost
	stopChan       chan struct{}
	updateInterval time.Duration
	blinkState     bool
	lastBlink      time.Time
	icon           string
	iconSrc        string
	padding        [4]int
	segment        config.SegmentConfig
}

var _ components.Component = (*RamModule)(nil)

const blinkInterval = 500 * time.Millisecond

func init() {
	registry.Register("ram", New)
}

func New() module.Module {
	defaults := config.DefaultRAMConfig()
	return &RamModule{
		updateInterval: 2 * time.Second,
		stopChan:       make(chan struct{}),
		icon:           defaults.Icon,
		iconSrc:        defaults.IconSrc,
		padding:        defaults.Padding,
	}
}

func (m *RamModule) Name() string {
	return "ram"
}

func (m *RamModule) Capabilities() []module.Capability {
	return nil
}

func (m *RamModule) Configure(cfg interface{}) error {
	ramCfg, ok := cfg.(*config.RAMConfig)
	if !ok {
		return fmt.Errorf("invalid config type for ram module")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if ramCfg.UpdateInterval != "" {
		duration, err := time.ParseDuration(ramCfg.UpdateInterval)
		if err != nil {
			return fmt.Errorf("invalid update_interval: %w", err)
		}
		m.updateInterval = duration
	}

	if ramCfg.Icon != "" {
		m.icon = ramCfg.Icon
	}

	if ramCfg.IconSrc != "" {
		m.iconSrc = ramCfg.IconSrc
	}

	m.padding = ramCfg.Padding
	m.segment = ramCfg.Segment
	return nil
}

func (m *RamModule) Start(ctx context.Context, host module.ModuleHost) error {
	m.mu.Lock()
	m.host = host
	m.stopChan = make(chan struct{})
	m.mu.Unlock()

	go m.updateLoop(ctx)
	return nil
}

func (m *RamModule) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	select {
	case <-m.stopChan:
	default:
		close(m.stopChan)
	}

	return nil
}

func (m *RamModule) updateLoop(ctx context.Context) {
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

func (m *RamModule) Render(ctx context.Context) (*module.RenderTree, error) {
	total, _, available, err := sysutil.GetMemInfo()
	if err != nil {
		log.Debug("ram: failed to get meminfo", "error", err)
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
	icon := m.icon
	iconSrc := m.iconSrc
	padding := m.padding
	segment := m.segment
	m.mu.Unlock()

	if shouldBlink && blinkState {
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
							Color:    &module.Color{R: 255, G: 100, B: 100, A: 128},
							FontSize: 14,
							Padding:  [4]int{0, 5, 0, 0},
						},
					},
					{
						Type: module.NodeText,
						Text: text,
						Style: module.Style{
							Color:    &module.Color{R: 255, G: 100, B: 100, A: 128},
							FontSize: 12,
						},
					},
				},
			},
		}, nil
	}

	iconFontSize := 14
	textFontSize := 12

	var fg *module.Color
	if shouldBlink {
		fg = &module.Color{R: 255, G: 100, B: 100, A: 255}
	} else {
		fg = colorConfigToModule(segment.Foreground)
		if fg == nil {
			fg = &module.Color{R: 255, G: 255, B: 255, A: 255}
		}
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

func (m *RamModule) SetPosition(x int) {}

func (m *RamModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}

func (m *RamModule) Trigger(ctx context.Context, requestUpdate func()) {
	_ = ctx
	if requestUpdate != nil {
		requestUpdate()
	}
}

func (m *RamModule) GetLayout() flex.Item {
	return flex.Item{}
}

func (m *RamModule) Handle(ctx context.Context, ev components.Event) bool {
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
