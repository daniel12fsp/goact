package services

// SysMic provides microphone (source) volume control via wpctl/pactl.
// It embeds a source-scoped pulseService so the control logic is shared
// with SysVolume rather than duplicated per device.
type SysMic struct {
	*pulseService
}

// NewSysMic creates a microphone service with a 500ms memo TTL.
func NewSysMic() *SysMic {
	return &SysMic{newPulseService("mic", "@DEFAULT_AUDIO_SOURCE@", "@DEFAULT_SOURCE@", "source")}
}

func (s *SysMic) Mic() (float64, bool, error) { return s.read() }

// ToggleMic toggles microphone mute via wpctl or pactl and invalidates the memo.
func (s *SysMic) ToggleMic() { s.toggle() }

// AdjustMic changes microphone volume by delta percentage and invalidates the memo.
func (s *SysMic) AdjustMic(delta float64) { s.adjust(delta) }

// LaunchMixer opens pavucontrol (fire-and-forget).
func (s *SysMic) LaunchMixer() { s.launchMixer() }
