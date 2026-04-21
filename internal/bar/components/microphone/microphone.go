package microphone

import (
	"context"
	"fmt"
	"sync"
	"time"

	module "my_bar/internal/bar/components"
	"my_bar/internal/bar/components/shared"
	"my_bar/internal/log"
)

type MicrophoneModule struct {
	mu             sync.RWMutex
	updateInterval time.Duration
	volume         int
	muted          bool
	icons          MicrophoneIcons
	iconSrcs       MicrophoneIcons
	padding        [4]int
	segment        shared.SegmentConfig
	hasInfo        bool
	runCtx         context.Context
	runCancel      context.CancelFunc
	polling        bool
	pollWG         sync.WaitGroup
}

type Option func(*MicrophoneModule)

func WithConfig(cfg componentConfig) Option {
	return func(m *MicrophoneModule) {
		m.applyConfig(cfg)
	}
}

func New(opts ...Option) module.Module {
	defaults := defaultConfig()
	m := &MicrophoneModule{
		updateInterval: defaults.UpdateInterval,
		icons:          defaults.Icons,
		iconSrcs:       defaults.ImageSrcs,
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

func (m *MicrophoneModule) Configure(cfg interface{}) error {
	micCfg, ok := cfg.(componentConfig)
	if !ok {
		return fmt.Errorf("invalid config type for microphone module")
	}
	m.applyConfig(micCfg)
	return nil
}

func (m *MicrophoneModule) applyConfig(micCfg componentConfig) {

	m.mu.Lock()
	defer m.mu.Unlock()

	m.updateInterval = micCfg.UpdateInterval
	m.icons = micCfg.Icons
	m.iconSrcs = micCfg.ImageSrcs
	m.padding = micCfg.Padding
	m.segment = micCfg.Segment
}

func (m *MicrophoneModule) Start(ctx context.Context, host module.ModuleHost) error {
	m.mu.Lock()
	if m.runCancel == nil {
		m.runCtx, m.runCancel = context.WithCancel(ctx)
	}
	m.mu.Unlock()
	_ = host
	return nil
}

func (m *MicrophoneModule) Stop() error {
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

func (m *MicrophoneModule) Trigger(ctx context.Context, requestUpdate func()) {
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

	m.refreshMic()
	if requestUpdate != nil {
		requestUpdate()
	}

	if interval <= 0 {
		interval = time.Second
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
				m.refreshMic()
				if requestUpdate != nil {
					requestUpdate()
				}
			}
		}
	}()
}

func (m *MicrophoneModule) refreshMic() {
	vol, muted, err := shared.GetMicLevel()
	if err != nil {
		log.Debug("microphone: failed to get level", "error", err)
		m.mu.Lock()
		m.hasInfo = false
		m.mu.Unlock()
		return
	}
	m.mu.Lock()
	m.volume = vol
	m.muted = muted
	m.hasInfo = true
	m.mu.Unlock()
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

func (m *MicrophoneModule) getMicImageSrc(volume int, muted bool) string {
	m.mu.RLock()
	iconSrcs := m.iconSrcs
	m.mu.RUnlock()

	if muted || volume == 0 {
		return iconSrcs.MutedImageSrc
	}
	return iconSrcs.ActiveImageSrc
}

func (m *MicrophoneModule) Render(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	vol := m.volume
	muted := m.muted
	hasInfo := m.hasInfo
	padding := m.padding
	segment := m.segment
	m.mu.RUnlock()

	if !hasInfo {
		return shared.ErrorRow(padding, "microphone-muted.svg", m.icons.Muted, "ERR"), nil
	}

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
	iconSrc := m.getMicImageSrc(vol, muted)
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
					Type:     module.NodeImage,
					ImageSrc: iconSrc,
					ImageAlt: icon,
					Text:     icon,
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
	return shared.ToggleMute(shared.AudioTargetSource)
}

func (m *MicrophoneModule) setVolume(delta int) error {
	return shared.SetVolume(shared.AudioTargetSource, delta)
}

func colorConfigToModule(c *shared.ColorConfig) *module.Color {
	return shared.ColorFromConfig(c)
}
