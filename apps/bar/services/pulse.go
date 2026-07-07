package services

import (
	"errors"
	"fmt"
	"math"
	"os"
	"time"

	"toolkit/core"
)

// volumeResult is the parsed volume level and mute state for a PipeWire/
// PulseAudio device. It is shared by the sink (SysVolume) and source
// (SysMic) services.
type volumeResult struct {
	level float64
	muted bool
}

// pulseService holds the shared PipeWire/PulseAudio control logic for a
// single device (sink or source). SysVolume and SysMic embed it with
// device-specific targets so the bar exposes distinct Volume/Mic service
// APIs without duplicating the wpctl/pactl fallback logic.
type pulseService struct {
	run      commandRunner
	memo     *core.Memo[volumeResult]
	label    string // "volume" or "mic", used in diagnostics
	wpctlDev string // wpctl default target, e.g. "@DEFAULT_AUDIO_SINK@"
	pactlDev string // pactl default target, e.g. "@DEFAULT_SINK@"
	devKind  string // pactl device kind: "sink" or "source"
}

// newPulseService builds a device-scoped service with a 500ms memo TTL.
// The short TTL keeps slider interaction responsive.
func newPulseService(label, wpctlDev, pactlDev, devKind string) *pulseService {
	p := &pulseService{
		run:      runCommand,
		label:    label,
		wpctlDev: wpctlDev,
		pactlDev: pactlDev,
		devKind:  devKind,
	}
	p.memo = core.NewMemo(func() (volumeResult, error) {
		return p.fetch()
	}, 500*time.Millisecond)
	return p
}

// read returns the cached level/mute, fetching on a cache miss.
func (p *pulseService) read() (float64, bool, error) {
	if p == nil {
		return 0, false, errors.New("pulse: service not initialised")
	}
	if p.run == nil {
		return 0, false, fmt.Errorf("%s: no command runner", p.label)
	}
	if p.memo == nil {
		r, err := p.fetch()
		return r.level, r.muted, err
	}
	r, err := p.memo.Get()
	if err != nil {
		return 0, false, err
	}
	return r.level, r.muted, nil
}

// fetch reads level and mute via wpctl, falling back to pactl.
func (p *pulseService) fetch() (volumeResult, error) {
	out, err := p.run("wpctl", "get-volume", p.wpctlDev)
	if err == nil {
		level, muted, parseErr := parseWPCTLVolume(out)
		if parseErr == nil {
			return volumeResult{level: level, muted: muted}, nil
		}
		err = parseErr
	}
	wpctlErr := err

	volOut, volErr := p.run("pactl", "get-"+p.devKind+"-volume", p.pactlDev)
	muteOut, muteErr := p.run("pactl", "get-"+p.devKind+"-mute", p.pactlDev)
	if volErr == nil && muteErr == nil {
		level, parseVolErr := parsePactlVolume(volOut)
		muted, parseMuteErr := parsePactlMute(muteOut)
		if parseVolErr == nil && parseMuteErr == nil {
			return volumeResult{level: level, muted: muted}, nil
		}
		return volumeResult{}, errors.Join(parseVolErr, parseMuteErr)
	}

	return volumeResult{}, fmt.Errorf("%s: wpctl failed: %w; pactl volume failed: %w; pactl mute failed: %w",
		p.label, wpctlErr, volErr, muteErr)
}

// toggle flips mute via wpctl, falling back to pactl, then invalidates the memo.
func (p *pulseService) toggle() {
	if p == nil || p.run == nil {
		return
	}
	if _, err := p.run("wpctl", "set-mute", p.wpctlDev, "toggle"); err == nil {
		p.invalidate()
		return
	}
	if _, err := p.run("pactl", "set-"+p.devKind+"-mute", p.pactlDev, "toggle"); err == nil {
		p.invalidate()
	}
}

// adjust changes volume by delta percentage via wpctl, falling back to pactl,
// then invalidates the memo.
func (p *pulseService) adjust(delta float64) {
	if p == nil || p.run == nil || delta == 0 {
		return
	}
	amount := fmt.Sprintf("%.0f%%", math.Abs(delta))
	wpctlAmount := amount + "+"
	pactlAmount := "+" + amount
	if delta < 0 {
		wpctlAmount = amount + "-"
		pactlAmount = "-" + amount
	}
	if _, err := p.run("wpctl", "set-volume", p.wpctlDev, wpctlAmount); err == nil {
		p.invalidate()
		return
	}
	if _, err := p.run("pactl", "set-"+p.devKind+"-volume", p.pactlDev, pactlAmount); err == nil {
		p.invalidate()
	}
}

// launchMixer opens pavucontrol (fire-and-forget).
func (p *pulseService) launchMixer() {
	if p == nil || p.run == nil {
		return
	}
	if _, err := p.run("pavucontrol"); err != nil {
		fmt.Fprintf(os.Stderr, "bar: %s launch pavucontrol: %v\n", p.label, err)
	}
}

func (p *pulseService) invalidate() {
	if p != nil && p.memo != nil {
		p.memo.Invalidate()
	}
}
