package services

import (
	"errors"
	"fmt"
	"math"
)

// SysVolume provides audio volume control via wpctl/pactl.
type SysVolume struct {
	run commandRunner
}

// NewSysVolume creates a volume service using wpctl with pactl fallback.
func NewSysVolume() *SysVolume {
	return &SysVolume{run: runCommand}
}

func (s *SysVolume) Volume() (float64, bool, error) {
	if s == nil || s.run == nil {
		return 0, false, errors.New("volume: no command runner")
	}

	out, err := s.run("wpctl", "get-volume", "@DEFAULT_AUDIO_SINK@")
	if err == nil {
		level, muted, parseErr := parseWPCTLVolume(out)
		if parseErr == nil {
			return level, muted, nil
		}
		err = parseErr
	}
	wpctlErr := err

	volOut, volErr := s.run("pactl", "get-sink-volume", "@DEFAULT_SINK@")
	muteOut, muteErr := s.run("pactl", "get-sink-mute", "@DEFAULT_SINK@")
	if volErr == nil && muteErr == nil {
		level, parseVolErr := parsePactlVolume(volOut)
		muted, parseMuteErr := parsePactlMute(muteOut)
		if parseVolErr == nil && parseMuteErr == nil {
			return level, muted, nil
		}
		return 0, false, errors.Join(parseVolErr, parseMuteErr)
	}

	return 0, false, fmt.Errorf("volume: wpctl failed: %w; pactl volume failed: %w; pactl mute failed: %w", wpctlErr, volErr, muteErr)
}

// LaunchMixer opens pavucontrol (fire-and-forget).
func (s *SysVolume) LaunchMixer() {
	if s == nil || s.run == nil {
		return
	}
	if out, err := s.run("pavucontrol"); err != nil {
		_ = out
	}
}

// ToggleMute toggles audio mute via wpctl or pactl.
func (s *SysVolume) ToggleMute() {
	if s == nil || s.run == nil {
		return
	}
	if _, err := s.run("wpctl", "set-mute", "@DEFAULT_AUDIO_SINK@", "toggle"); err == nil {
		return
	}
	if _, err := s.run("pactl", "set-sink-mute", "@DEFAULT_SINK@", "toggle"); err != nil {
		return
	}
}

// AdjustVolume changes volume by delta percentage.
func (s *SysVolume) AdjustVolume(delta float64) {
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
	if _, err := s.run("wpctl", "set-volume", "@DEFAULT_AUDIO_SINK@", wpctlAmount); err == nil {
		return
	}
	if _, err := s.run("pactl", "set-sink-volume", "@DEFAULT_SINK@", pactlAmount); err != nil {
		return
	}
}
