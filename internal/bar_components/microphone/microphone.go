package microphone

import (
	"context"
	"fmt"
	"os/exec"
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

type MicrophoneModule struct {
	mu             sync.RWMutex
	host           module.ModuleHost
	stopChan       chan struct{}
	updateInterval time.Duration
	volume         int
	muted          bool
	icons          config.MicrophoneIcons
	iconSrcs       config.MicrophoneIcons
	padding        [4]int
	segment        config.SegmentConfig
}

var _ components.Component = (*MicrophoneModule)(nil)

func init() {
	registry.Register("microphone", New)
}

func New() module.Module {
	defaults := config.DefaultMicrophoneConfig()
	return &MicrophoneModule{
		updateInterval: 1 * time.Second,
		stopChan:       make(chan struct{}),
		icons:          defaults.Icons,
		iconSrcs:       defaults.Icons,
		padding:        defaults.Padding,
	}
}

func (m *MicrophoneModule) Name() string {
	return "microphone"
}

func (m *MicrophoneModule) Capabilities() []module.Capability {
	return []module.Capability{module.CapExec}
}

func (m *MicrophoneModule) Configure(cfg interface{}) error {
	micCfg, ok := cfg.(*config.MicrophoneConfig)
	if !ok {
		return fmt.Errorf("invalid config type for microphone module")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if micCfg.UpdateInterval != "" {
		duration, err := time.ParseDuration(micCfg.UpdateInterval)
		if err != nil {
			return fmt.Errorf("invalid update_interval: %w", err)
		}
		m.updateInterval = duration
	}

	m.icons = micCfg.Icons
	m.iconSrcs = micCfg.Icons
	m.padding = micCfg.Padding
	m.segment = micCfg.Segment
	return nil
}

func (m *MicrophoneModule) Start(ctx context.Context, host module.ModuleHost) error {
	m.mu.Lock()
	m.host = host
	m.stopChan = make(chan struct{})
	m.mu.Unlock()

	go m.updateLoop(ctx)
	return nil
}

func (m *MicrophoneModule) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	select {
	case <-m.stopChan:
	default:
		close(m.stopChan)
	}

	return nil
}

func (m *MicrophoneModule) updateLoop(ctx context.Context) {
	ticker := time.NewTicker(m.updateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-m.stopChan:
			return
		case <-ctx.Done():
			return
		case <-ticker.C:
			vol, muted, err := sysutil.GetMicLevel()
			if err != nil {
				log.Debug("microphone: failed to get level", "error", err)
				continue
			}
			m.mu.Lock()
			m.volume = vol
			m.muted = muted
			m.mu.Unlock()

			if m.host != nil {
				m.host.Schedule(0, func() {})
			}
		}
	}
}

func (m *MicrophoneModule) getMicIcon(volume int, muted bool) string {
	m.mu.RLock()
	icons := m.icons
	m.mu.RUnlock()

	if muted || volume == 0 {
		return icons.Muted
	}
	return icons.Active
}

func (m *MicrophoneModule) getMicIconSrc(volume int, muted bool) string {
	m.mu.RLock()
	iconSrcs := m.iconSrcs
	m.mu.RUnlock()

	if muted || volume == 0 {
		return iconSrcs.MutedIconSrc
	}
	return iconSrcs.ActiveIconSrc
}

func (m *MicrophoneModule) Render(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	vol := m.volume
	muted := m.muted
	padding := m.padding
	segment := m.segment
	m.mu.RUnlock()

	var color *module.Color
	if muted || vol == 0 {
		color = &module.Color{R: 255, G: 100, B: 100, A: 255}
	} else {
		color = colorConfigToModule(segment.Foreground)
		if color == nil {
			color = &module.Color{R: 255, G: 255, B: 255, A: 255}
		}
	}

	icon := m.getMicIcon(vol, muted)
	iconSrc := m.getMicIconSrc(vol, muted)
	text := fmt.Sprintf("%d%%", vol)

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
						Color:    color,
						FontSize: 14,
						Padding:  [4]int{0, 5, 0, 0},
					},
				},
				{
					Type: module.NodeText,
					Text: text,
					Style: module.Style{
						Color:    color,
						FontSize: 12,
					},
					EventPayload: "toggle",
					Interactive:  true,
				},
			},
		},
	}, nil
}

func (m *MicrophoneModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	if ev.Type != module.UIEventButtonPress {
		return false
	}
	switch ev.Payload {
	case "up":
		if err := m.setVolume(5); err != nil {
			return false
		}
		return true
	case "down":
		if err := m.setVolume(-5); err != nil {
			return false
		}
		return true
	case "", "toggle":
		if err := m.toggleMute(); err != nil {
			return false
		}
		return true
	default:
		return false
	}
}

func (m *MicrophoneModule) toggleMute() error {
	backend := sysutil.DetectAudioBackend()
	var cmd *exec.Cmd

	switch backend {
	case "pipewire", "pulseaudio":
		cmd = exec.Command("pactl", "set-source-mute", "@DEFAULT_SOURCE@", "toggle")
	case "alsa":
		cmd = exec.Command("amixer", "set", "Capture", "toggle")
	default:
		return fmt.Errorf("no audio backend available")
	}

	return cmd.Run()
}

func (m *MicrophoneModule) setVolume(delta int) error {
	backend := sysutil.DetectAudioBackend()
	var cmd *exec.Cmd

	switch backend {
	case "pipewire", "pulseaudio":
		if delta > 0 {
			cmd = exec.Command("pactl", "set-source-volume", "@DEFAULT_SOURCE@", fmt.Sprintf("+%d%%", delta))
		} else {
			cmd = exec.Command("pactl", "set-source-volume", "@DEFAULT_SOURCE@", fmt.Sprintf("%d%%", delta))
		}
	case "alsa":
		if delta > 0 {
			cmd = exec.Command("amixer", "set", "Capture", fmt.Sprintf("%d%%+", delta))
		} else {
			cmd = exec.Command("amixer", "set", "Capture", fmt.Sprintf("%d%%-", -delta))
		}
	default:
		return fmt.Errorf("no audio backend available")
	}

	return cmd.Run()
}

func (m *MicrophoneModule) SetPosition(x int) {}

func (m *MicrophoneModule) Trigger(ctx context.Context, requestUpdate func()) {
	_ = ctx
	if requestUpdate != nil {
		requestUpdate()
	}
}

func (m *MicrophoneModule) GetLayout() flex.Item {
	return flex.Item{}
}

func (m *MicrophoneModule) Handle(ctx context.Context, ev components.Event) bool {
	payload := ""
	switch ev.Type {
	case components.EventButtonPress:
		payload = "toggle"
	}
	return m.HandleEvent(ctx, module.UIEvent{
		Type:    module.UIEventType(ev.Type),
		Target:  module.WindowHandle(ev.Target),
		X:       ev.X,
		Y:       ev.Y,
		KeySym:  ev.KeySym,
		Payload: payload,
	})
}

func colorConfigToModule(c *config.ColorConfig) *module.Color {
	if c == nil {
		return nil
	}
	return &module.Color{R: c.R, G: c.G, B: c.B, A: c.A}
}
