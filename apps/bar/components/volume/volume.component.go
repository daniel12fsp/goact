package volume

import (
	"context"
	"fmt"
	"sync"
	"time"

	module "bar/components"
	"bar/components/shared"
	"toolkit/log"
	uicomponent "toolkit/ui/components"
)

// Module renders audio volume and mute state in the bar.
type Module struct {
	source         LevelSource
	mu             sync.RWMutex
	updateInterval time.Duration
	volume         int
	muted          bool
	icons          Icons
	iconSrcs       ImageSrcs
	padding        [4]int
	segment        shared.SegmentConfig
	hasInfo        bool
	poller         shared.Poller
}

// Option is a functional option for configuring a Module.
type Option func(*Module)

// WithSource supplies the live data source for this component.
// A nil source preserves the default system implementation.
func WithSource(source LevelSource) Option {
	return func(m *Module) { m.source = source }
}

// WithConfig returns an Option that applies the given component configuration
// to a Module.
func WithConfig(cfg componentConfig) Option {
	return func(m *Module) {
		m.applyConfig(cfg)
	}
}

// New creates a new Module with the given options.
func New(opts ...Option) module.Component {
	defaults := defaultConfig()
	m := &Module{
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

// Configure applies a component configuration to the Module.
func (m *Module) Configure(cfg interface{}) error {
	volumeCfg, ok := cfg.(componentConfig)
	if !ok {
		return fmt.Errorf("invalid config type for volume module")
	}
	m.applyConfig(volumeCfg)
	return nil
}

func (m *Module) applyConfig(volumeCfg componentConfig) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.updateInterval = volumeCfg.UpdateInterval
	m.icons = volumeCfg.Icons
	m.iconSrcs = volumeCfg.ImageSrcs
	m.padding = volumeCfg.Padding
	m.segment = volumeCfg.Segment
}

// Start begins periodic volume polling.
func (m *Module) Start(ctx context.Context, host module.Host) error {
	m.mu.RLock()
	interval := m.updateInterval
	m.mu.RUnlock()
	m.poller.Start(ctx)
	m.poller.Trigger(ctx, interval, time.Second, m.refreshVolume, nil)
	_ = host
	return nil
}

// Stop halts volume polling.
func (m *Module) Stop() error {
	m.poller.Stop()
	return nil
}

func (m *Module) refreshVolume() {
	vol, muted, err := m.readLevel()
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

func (m *Module) getVolumeIcon(volume int, muted bool) string {
	m.mu.RLock()
	icons := m.icons
	m.mu.RUnlock()

	if muted || volume == 0 {
		return icons.Muted
	}

	if volume < 30 {
		return icons.Low
	}
	if volume < 70 {
		return icons.Medium
	}
	return icons.High
}

func (m *Module) getVolumeImageSrc(volume int, muted bool) string {
	m.mu.RLock()
	iconSrcs := m.iconSrcs
	m.mu.RUnlock()

	if muted || volume == 0 {
		return iconSrcs.Muted
	}
	if volume < 30 {
		return iconSrcs.Low
	}
	if volume < 70 {
		return iconSrcs.Medium
	}
	return iconSrcs.High
}

// Render produces the volume render tree (icon + percentage, or ERR).
func (m *Module) Render(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	vol := m.volume
	muted := m.muted
	hasInfo := m.hasInfo
	padding := m.padding
	segment := m.segment
	m.mu.RUnlock()

	if !hasInfo {
		return shared.ErrorRow(padding, "volume-muted.svg", m.icons.Muted, "Unavailable"), nil
	}

	var color *module.Color
	if muted || vol == 0 {
		color = shared.MustColorPtrFromHex("#b8c4d4ff")
	} else {
		color = colorConfigToModule(segment.Foreground)
		if color == nil {
			color = shared.MustColorPtrFromHex("#ffffffff")
		}
	}

	icon := m.getVolumeIcon(vol, muted)
	iconSrc := m.getVolumeImageSrc(vol, muted)
	text := fmt.Sprintf("%d%%", vol)
	if muted {
		text = "Muted"
	}

	return shared.InteractiveMetricRow(padding, segment, iconSrc, icon, text, color, 14, 14, "toggle"), nil
}

// HandleEvent processes UI events (mute toggle, volume scroll) for the volume module.
func (m *Module) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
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

func (m *Module) toggleMute() error {
	return shared.ToggleMute(shared.AudioTargetSink)
}

func (m *Module) setVolume(delta int) error {
	return shared.SetVolume(shared.AudioTargetSink, delta)
}

func colorConfigToModule(c *shared.ColorConfig) *module.Color {
	return shared.ColorFromConfig(c)
}

// Def is the component definition for the volume module, used for auto-registration.
type Def struct{}

// ComponentName returns the name of the volume component.
func (Def) ComponentName() string { return "volume" }

// NewComponent creates a new Module instance.
func (Def) NewComponent() uicomponent.RuntimeComponent { return New() }

// Volume is the singleton component definition for auto-registration.
var Volume Def

func (m *Module) readLevel() (int, bool, error) {
	if m.source != nil {
		return m.source.ReadLevel()
	}
	return shared.GetAudioVolume()
}
