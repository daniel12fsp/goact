package microphone

import (
	"context"
	"fmt"
	"sync"
	"time"

	module "bar/components"
	"bar/components/shared"
	"toolkit/flux"
	"toolkit/log"
	uicomponent "toolkit/ui/components"
)

// Module renders microphone level and mute state in the bar.
type Module struct {
	activitySource ActivitySource
	activityStore  *flux.Store
	pollContext    context.Context
	source         LevelSource
	mu             sync.RWMutex
	updateInterval time.Duration
	volume         int
	muted          bool
	icons          Icons
	iconSrcs       Icons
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
		activityStore: flux.NewStore(flux.State{Data: map[string]any{"recording": false}}, func(prev flux.State, action flux.Action) flux.State {
			return flux.State{Data: map[string]any{"recording": action.Payload}}
		}),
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
	if m.activitySource == nil && m.source == nil {
		m.activitySource = newSystemActivitySource()
	}
	return m
}

// Configure applies a component configuration to the Module.
func (m *Module) Configure(cfg interface{}) error {
	micCfg, ok := cfg.(componentConfig)
	if !ok {
		return fmt.Errorf("invalid config type for microphone module")
	}
	m.applyConfig(micCfg)
	return nil
}

func (m *Module) applyConfig(micCfg componentConfig) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.updateInterval = micCfg.UpdateInterval
	m.icons = micCfg.Icons
	m.iconSrcs = micCfg.ImageSrcs
	m.padding = micCfg.Padding
	m.segment = micCfg.Segment
}

// Start begins periodic microphone level polling.
func (m *Module) Start(ctx context.Context, host module.Host) error {
	m.mu.Lock()
	m.pollContext = ctx
	interval := m.updateInterval
	m.mu.Unlock()
	m.poller.Start(ctx)
	m.poller.Trigger(ctx, interval, time.Second, m.refreshMic, nil)
	_ = host
	return nil
}

// Stop halts microphone level polling.
func (m *Module) Stop() error {
	m.poller.Stop()
	return nil
}

func (m *Module) refreshMic() {
	m.refreshActivity()
	vol, muted, err := m.readLevel()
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

func (m *Module) refreshActivity() {
	if m.activitySource == nil || m.activityStore == nil {
		return
	}
	m.mu.RLock()
	ctx := m.pollContext
	m.mu.RUnlock()
	// Manually refreshed/test modules need no system activity probe.
	if ctx == nil {
		return
	}
	recording, err := m.activitySource.Recording(ctx)
	if err != nil {
		log.Debug("bar/microphone: activity unavailable", "error", err)
	}
	m.activityStore.Dispatch(flux.Action{Type: "microphone/activity", Payload: recording && err == nil})
}

func (m *Module) getMicIcon(volume int, muted bool) string {
	m.mu.RLock()
	icons := m.icons
	m.mu.RUnlock()

	if muted || volume == 0 {
		return icons.Muted
	}
	return icons.Active
}

func (m *Module) getMicImageSrc(volume int, muted bool) string {
	m.mu.RLock()
	iconSrcs := m.iconSrcs
	m.mu.RUnlock()

	if muted || volume == 0 {
		return iconSrcs.MutedImageSrc
	}
	return iconSrcs.ActiveImageSrc
}

// Render produces the microphone render tree (icon + percentage, or ERR).
func (m *Module) Render(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	vol := m.volume
	muted := m.muted
	hasInfo := m.hasInfo
	padding := m.padding
	segment := m.segment
	m.mu.RUnlock()

	if !hasInfo {
		return shared.ErrorRow(padding, "microphone-muted.svg", m.icons.Muted, "Unavailable"), nil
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

	icon := m.getMicIcon(vol, muted)
	iconSrc := m.getMicImageSrc(vol, muted)
	text := fmt.Sprintf("%d%%", vol)
	tooltip := "Microphone"
	recording := m.activityStore.GetState().Data["recording"] == true
	if muted {
		text = "Muted"
	} else if recording {
		iconSrc = "microphone-recording.svg"
		tooltip = "Microphone: recording"
		color = shared.MustColorPtrFromHex("#50fa7bff")
	}

	return uicomponent.WithTooltip(shared.InteractiveMetricRow(padding, segment, iconSrc, icon, text, color, 14, 14, "toggle"), tooltip), nil
}

// HandleEvent processes UI events (mute toggle, volume scroll) for the microphone.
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
		m.refreshMic()
		return true
	case "down":
		if err := m.setVolume(-5); err != nil {
			return false
		}
		m.refreshMic()
		return true
	case "", "toggle":
		if err := m.toggleMute(); err != nil {
			return false
		}
		m.refreshMic()
		return true
	default:
		return false
	}
}

func (m *Module) toggleMute() error {
	return shared.ToggleMute(shared.AudioTargetSource)
}

func (m *Module) setVolume(delta int) error {
	return shared.SetVolume(shared.AudioTargetSource, delta)
}

func colorConfigToModule(c *shared.ColorConfig) *module.Color {
	return shared.ColorFromConfig(c)
}

// Def is the component definition for the microphone module, used for
// auto-registration.
type Def struct{}

// ComponentName returns the name of the microphone component.
func (Def) ComponentName() string { return "microphone" }

// NewComponent creates a new Module instance.
func (Def) NewComponent() uicomponent.RuntimeComponent { return New() }

// Microphone is the singleton component definition for auto-registration.
var Microphone Def

func (m *Module) readLevel() (int, bool, error) {
	if m.source != nil {
		return m.source.ReadLevel()
	}
	return shared.GetMicLevel()
}
