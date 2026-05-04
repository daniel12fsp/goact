package volume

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

type VolumeModule struct {
	mu             sync.RWMutex
	updateInterval time.Duration
	volume         int
	muted          bool
	icons          VolumeIcons
	iconSrcs       VolumeImageSrcs
	padding        [4]int
	segment        shared.SegmentConfig
	hasInfo        bool
	poller         shared.Poller
}

type Option func(*VolumeModule)

func WithConfig(cfg componentConfig) Option {
	return func(m *VolumeModule) {
		m.applyConfig(cfg)
	}
}

func New(opts ...Option) module.Component {
	defaults := defaultConfig()
	m := &VolumeModule{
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

func (m *VolumeModule) Configure(cfg interface{}) error {
	volumeCfg, ok := cfg.(componentConfig)
	if !ok {
		return fmt.Errorf("invalid config type for volume module")
	}
	m.applyConfig(volumeCfg)
	return nil
}

func (m *VolumeModule) applyConfig(volumeCfg componentConfig) {

	m.mu.Lock()
	defer m.mu.Unlock()

	m.updateInterval = volumeCfg.UpdateInterval
	m.icons = volumeCfg.Icons
	m.iconSrcs = volumeCfg.ImageSrcs
	m.padding = volumeCfg.Padding
	m.segment = volumeCfg.Segment
}

func (m *VolumeModule) Start(ctx context.Context, host module.ModuleHost) error {
	m.mu.RLock()
	interval := m.updateInterval
	m.mu.RUnlock()
	m.poller.Start(ctx)
	m.poller.Trigger(ctx, interval, time.Second, m.refreshVolume, nil)
	_ = host
	return nil
}

func (m *VolumeModule) Stop() error {
	m.poller.Stop()
	return nil
}

func (m *VolumeModule) refreshVolume() {
	vol, muted, err := shared.GetAudioVolume()
	if err != nil {
		log.Debug("volume: failed to get volume", "error", err)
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

func (m *VolumeModule) getVolumeImageSrc(volume int, muted bool) string {
	m.mu.RLock()
	iconSrcs := m.iconSrcs
	m.mu.RUnlock()

	if muted || volume == 0 {
		return iconSrcs.Muted
	}
	if volume < 30 {
		return iconSrcs.Low
	} else if volume < 70 {
		return iconSrcs.Medium
	} else {
		return iconSrcs.High
	}
}

func (m *VolumeModule) Render(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	vol := m.volume
	muted := m.muted
	hasInfo := m.hasInfo
	padding := m.padding
	segment := m.segment
	m.mu.RUnlock()

	if !hasInfo {
		return shared.ErrorRow(padding, "volume-muted.svg", m.icons.Muted, "ERR"), nil
	}

	var color *module.Color
	if muted || vol == 0 {
		color = shared.MustColorPtrFromHex("#ff6464ff")
	} else {
		color = colorConfigToModule(segment.Foreground)
		if color == nil {
			color = shared.MustColorPtrFromHex("#ffffffff")
		}
	}

	icon := m.getVolumeIcon(vol, muted)
	iconSrc := m.getVolumeImageSrc(vol, muted)
	text := fmt.Sprintf("%d%%", vol)

	return shared.InteractiveMetricRow(padding, segment, iconSrc, icon, text, color, 14, 12, "toggle"), nil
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
		m.refreshVolume()
		return true
	case "down":
		if err := m.setVolume(-5); err != nil {
			return false
		}
		m.refreshVolume()
		return true
	case "", "toggle":
		if err := m.toggleMute(); err != nil {
			return false
		}
		m.refreshVolume()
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

func colorConfigToModule(c *shared.ColorConfig) *module.Color {
	return shared.ColorFromConfig(c)
}

type Def struct{}

func (Def) ComponentName() string                      { return "volume" }
func (Def) NewComponent() uicomponent.RuntimeComponent { return New() }

var Volume Def
