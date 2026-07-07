package services

// SysVolume provides audio (sink) volume control via wpctl/pactl.
// It embeds a sink-scoped pulseService so the control logic is shared
// with SysMic rather than duplicated per device.
type SysVolume struct {
	*pulseService
}

// NewSysVolume creates a sink volume service with a 500ms memo TTL.
// TTL is short so volume slider interaction feels responsive.
func NewSysVolume() *SysVolume {
	return &SysVolume{newPulseService("volume", "@DEFAULT_AUDIO_SINK@", "@DEFAULT_SINK@", "sink")}
}

func (s *SysVolume) Volume() (float64, bool, error) { return s.read() }

// ToggleMute toggles audio mute via wpctl or pactl and invalidates the memo.
func (s *SysVolume) ToggleMute() { s.toggle() }

// AdjustVolume changes volume by delta percentage and invalidates the memo.
func (s *SysVolume) AdjustVolume(delta float64) { s.adjust(delta) }

// LaunchMixer opens pavucontrol (fire-and-forget).
func (s *SysVolume) LaunchMixer() { s.launchMixer() }
