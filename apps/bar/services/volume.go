package services

import (
	"errors"
	"fmt"
	"math"
	"time"

	"toolkit/core"
)

type volumeResult struct {
	level float64
	muted bool
}

// SysVolume provides audio volume control via wpctl/pactl.
type SysVolume struct {
	run  commandRunner
	memo *core.Memo[volumeResult]
}

// NewSysVolume creates a volume service with a 500ms memo TTL.
// TTL is short so volume slider interaction feels responsive.
func NewSysVolume() *SysVolume {
	s := &SysVolume{run: runCommand}
	s.memo = core.NewMemo(func() (volumeResult, error) {
		return s.fetchVolume()
	}, 500*time.Millisecond)
	return s
}

func (s *SysVolume) Volume() (float64, bool, error) {
	if s == nil || s.run == nil {
		return 0, false, errors.New("volume: no command runner")
	}
	if s.memo == nil {
		r, err := s.fetchVolume()
		return r.level, r.muted, err
	}
	r, err := s.memo.Get()
	if err != nil {
		return 0, false, err
	}
	return r.level, r.muted, nil
}

func (s *SysVolume) fetchVolume() (volumeResult, error) {
	out, err := s.run("wpctl", "get-volume", "@DEFAULT_AUDIO_SINK@")
	if err == nil {
		level, muted, parseErr := parseWPCTLVolume(out)
		if parseErr == nil {
			return volumeResult{level: level, muted: muted}, nil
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
			return volumeResult{level: level, muted: muted}, nil
		}
		return volumeResult{}, errors.Join(parseVolErr, parseMuteErr)
	}

	return volumeResult{}, fmt.Errorf("volume: wpctl failed: %w; pactl volume failed: %w; pactl mute failed: %w", wpctlErr, volErr, muteErr)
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

// ToggleMute toggles audio mute via wpctl or pactl and invalidates the memo.
func (s *SysVolume) ToggleMute() {
	if s == nil || s.run == nil {
		return
	}
	if _, err := s.run("wpctl", "set-mute", "@DEFAULT_AUDIO_SINK@", "toggle"); err == nil {
		if s.memo != nil {
			s.memo.Invalidate()
		}
		return
	}
	if _, err := s.run("pactl", "set-sink-mute", "@DEFAULT_SINK@", "toggle"); err == nil {
		if s.memo != nil {
			s.memo.Invalidate()
		}
		return
	}
}

// AdjustVolume changes volume by delta percentage and invalidates the memo.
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
		if s.memo != nil {
			s.memo.Invalidate()
		}
		return
	}
	if _, err := s.run("pactl", "set-sink-volume", "@DEFAULT_SINK@", pactlAmount); err == nil {
		if s.memo != nil {
			s.memo.Invalidate()
		}
		return
	}
}
