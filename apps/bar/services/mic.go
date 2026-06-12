package services

import (
	"errors"
	"fmt"
	"math"
)

// SysMic provides microphone volume control via wpctl/pactl.
type SysMic struct {
	run commandRunner
}

// NewSysMic creates a microphone service using wpctl with pactl fallback.
func NewSysMic() *SysMic {
	return &SysMic{run: runCommand}
}

func (s *SysMic) Mic() (float64, bool, error) {
	if s == nil || s.run == nil {
		return 0, false, errors.New("mic: no command runner")
	}

	out, err := s.run("wpctl", "get-volume", "@DEFAULT_AUDIO_SOURCE@")
	if err == nil {
		level, muted, parseErr := parseWPCTLVolume(out)
		if parseErr == nil {
			return level, muted, nil
		}
		err = parseErr
	}

	volOut, volErr := s.run("pactl", "get-source-volume", "@DEFAULT_SOURCE@")
	muteOut, muteErr := s.run("pactl", "get-source-mute", "@DEFAULT_SOURCE@")
	if volErr == nil && muteErr == nil {
		level, parseVolErr := parsePactlVolume(volOut)
		muted, parseMuteErr := parsePactlMute(muteOut)
		if parseVolErr == nil && parseMuteErr == nil {
			return level, muted, nil
		}
		return 0, false, errors.Join(parseVolErr, parseMuteErr)
	}

	return 0, false, fmt.Errorf("mic: wpctl/source failed: %w", err)
}

// LaunchMixer opens pavucontrol (fire-and-forget).
func (s *SysMic) LaunchMixer() {
	if s == nil || s.run == nil {
		return
	}
	if out, err := s.run("pavucontrol"); err != nil {
		_ = out
	}
}

// ToggleMic toggles microphone mute via wpctl or pactl.
func (s *SysMic) ToggleMic() {
	if s == nil || s.run == nil {
		return
	}
	if _, err := s.run("wpctl", "set-mute", "@DEFAULT_AUDIO_SOURCE@", "toggle"); err == nil {
		return
	}
	if _, err := s.run("pactl", "set-source-mute", "@DEFAULT_SOURCE@", "toggle"); err != nil {
		return
	}
}

// AdjustMic changes microphone volume by delta percentage.
func (s *SysMic) AdjustMic(delta float64) {
	if s == nil || s.run == nil || delta == 0 {
		return
	}
	amount := fmt.Sprintf("%.0f%%", math.Abs(delta))
	wpctlAmount := amount + "+"
	pactlAmount := "+" + amount
	if delta < 0 {
		wpctlAmount = amount + "-"
		pactlAmount = "-" + amount
	}
	if _, err := s.run("wpctl", "set-volume", "@DEFAULT_AUDIO_SOURCE@", wpctlAmount); err == nil {
		return
	}
	if _, err := s.run("pactl", "set-source-volume", "@DEFAULT_SOURCE@", pactlAmount); err != nil {
		return
	}
}
