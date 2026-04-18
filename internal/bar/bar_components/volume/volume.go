package volume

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
	registry.Register("volume", New)
}

type VolumeModule struct {
	mu             sync.RWMutex
	updateInterval time.Duration
	volume         int
	muted          bool
	icons          config.VolumeIcons
	iconSrcs       config.VolumeIcons
	padding        [4]int
	segment        config.SegmentConfig
	poller         *shared.Poller
}

func New() module.Module {
	defaults := config.DefaultVolumeConfig()
	m := &VolumeModule{
		updateInterval: 1 * time.Second,
		icons:          defaults.Icons,
		iconSrcs:       defaults.Icons,
		padding:        defaults.Padding,
	}
	m.poller = shared.NewPoller(m.updateInterval, m.pollTick)
	return m
}

func (m *VolumeModule) Configure(cfg interface{}) error {
	volumeCfg, ok := cfg.(*config.VolumeConfig)
	if !ok {
		return fmt.Errorf("invalid config type for volume module")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if volumeCfg.UpdateInterval != "" {
		duration, err := time.ParseDuration(volumeCfg.UpdateInterval)
		if err != nil {
			return fmt.Errorf("invalid update_interval: %w", err)
		}
		m.updateInterval = duration
		m.poller.SetInterval(duration)
	}

	m.icons = volumeCfg.Icons
	m.iconSrcs = volumeCfg.Icons
	m.padding = volumeCfg.Padding
	m.segment = volumeCfg.Segment
	return nil
}

func (m *VolumeModule) Start(ctx context.Context, host module.ModuleHost) error {
	m.poller.Start(ctx, host)
	return nil
}

func (m *VolumeModule) Stop() error {
	m.poller.Stop()
	return nil
}

func (m *VolumeModule) pollTick(ctx context.Context) bool {
	_ = ctx
	vol, muted, err := sysutil.GetAudioVolume()
	if err != nil {
		log.Debug("volume: failed to get volume", "error", err)
		return false
	}
	m.mu.Lock()
	m.volume = vol
	m.muted = muted
	m.mu.Unlock()
	return true
}

func (m *VolumeModule) getVolumeIcon(volume int, muted bool) string {
	m.mu.RLock()
	icons := m.icons
	m.mu.RUnlock()

	if muted || volume == 0 {
		return icons.Muted
	}

	if volume < 30 {
		return icons.Low
	} else if volume < 70 {
		return icons.Medium
	} else {
		return icons.High
	}
}

func (m *VolumeModule) getVolumeIconSrc(volume int, muted bool) string {
	m.mu.RLock()
	iconSrcs := m.iconSrcs
	m.mu.RUnlock()

	if muted || volume == 0 {
		return iconSrcs.MutedIconSrc
	}
	if volume < 30 {
		return iconSrcs.LowIconSrc
	} else if volume < 70 {
		return iconSrcs.MediumIconSrc
	} else {
		return iconSrcs.HighIconSrc
	}
}

func (m *VolumeModule) Render(ctx context.Context) (*module.RenderTree, error) {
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

	icon := m.getVolumeIcon(vol, muted)
	iconSrc := m.getVolumeIconSrc(vol, muted)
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

func (m *VolumeModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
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

func (m *VolumeModule) toggleMute() error {
	return shared.ToggleMute(shared.AudioTargetSink)
}

func (m *VolumeModule) setVolume(delta int) error {
	return shared.SetVolume(shared.AudioTargetSink, delta)
}

func colorConfigToModule(c *config.ColorConfig) *module.Color {
	return shared.ColorFromConfig(c)
}
