// Package shared provides common utilities, types, and render helpers for bar
// components.
package shared

import (
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"sync"
)

// ErrNoAudioBackend is returned when no supported audio backend is available.
var ErrNoAudioBackend = errors.New("no audio backend available")

const (
	// AudioBackendPipeWire identifies the PipeWire audio backend.
	AudioBackendPipeWire = "pipewire"
	// AudioBackendPulseAudio identifies the PulseAudio backend.
	AudioBackendPulseAudio = "pulseaudio"
	// AudioBackendALSA identifies the ALSA backend.
	AudioBackendALSA = "alsa"

	cmdPactl  = "pactl"
	cmdAmixer = "amixer"
)

// AudioTarget specifies the target for audio operations (sink or source).
type AudioTarget int

const (
	// AudioTargetSink targets the audio output sink.
	AudioTargetSink AudioTarget = iota
	// AudioTargetSource targets the audio input source.
	AudioTargetSource
)

// AudioConfig provides injection points for testing audio backends.
// Use [SetAudioConfig] to override in tests.
type AudioConfig struct {
	HasCommandFn     func(cmd string) bool
	CommandRunsFn    func(cmd string, args ...string) bool
	CommandRunFn     func(cmd string, args ...string) error
	CommandOutFn     func(cmd string, args ...string) ([]byte, error)
	DetectBackendFn  func(cfg AudioConfig) string
}

// AudioBackend manages audio subsystem state: configuration and cached backend probe.
type AudioBackend struct {
	cfg           AudioConfig
	backendOnce   sync.Once
	backendCached string
}

var (
	audioDefaultOnce sync.Once
	audioDefault     *AudioBackend
)

func defaultAudioBackend() *AudioBackend {
	audioDefaultOnce.Do(func() {
		audioDefault = NewAudioBackend(AudioConfig{})
	})
	return audioDefault
}

// NewAudioBackend creates a new AudioBackend with the given config.
// A nil config uses real shell commands.
func NewAudioBackend(cfg AudioConfig) *AudioBackend {
	return &AudioBackend{cfg: withDefaultAudioConfig(cfg)}
}

// SetAudioConfig allows overriding command checks for testing.
func SetAudioConfig(cfg AudioConfig) {
	audioDefault = NewAudioBackend(cfg)
	audioDefaultOnce = sync.Once{}
	audioDefaultOnce.Do(func() {}) // mark as done
}

func withDefaultAudioConfig(cfg AudioConfig) AudioConfig {
	if cfg.HasCommandFn == nil {
		cfg.HasCommandFn = hasCommand
	}
	if cfg.CommandRunsFn == nil {
		cfg.CommandRunsFn = commandRuns
	}
	if cfg.CommandRunFn == nil {
		cfg.CommandRunFn = runCommand
	}
	if cfg.CommandOutFn == nil {
		cfg.CommandOutFn = commandOutput
	}
	if cfg.DetectBackendFn == nil {
		cfg.DetectBackendFn = detectAudioBackend
	}
	return cfg
}

// ToggleMute toggles the mute state for the given audio target.
func ToggleMute(target AudioTarget) error {
	ab := defaultAudioBackend()
	backend := ab.DetectAudioBackend()
	cmd, args, err := muteCommand(backend, target)
	if err != nil {
		return err
	}
	return ab.cfg.CommandRunFn(cmd, args...)
}

// SetVolume adjusts the volume for the given audio target by delta percent.
func SetVolume(target AudioTarget, delta int) error {
	ab := defaultAudioBackend()
	backend := ab.DetectAudioBackend()
	cmd, args, err := volumeCommand(backend, target, delta)
	if err != nil {
		return err
	}
	return ab.cfg.CommandRunFn(cmd, args...)
}

// GetAudioVolume returns the current output volume and mute state.
func GetAudioVolume() (volume int, muted bool, err error) {
	ab := defaultAudioBackend()
	backend := ab.DetectAudioBackend()
	if backend == "" {
		return 0, false, ErrNoAudioBackend
	}

	switch backend {
	case AudioBackendPipeWire, AudioBackendPulseAudio:
		return getPulseAudioVolume(ab.cfg)
	case AudioBackendALSA:
		return getALSAPulseVolume(ab.cfg)
	default:
		return 0, false, ErrNoAudioBackend
	}
}

// GetMicLevel returns the current microphone level and mute state.
func GetMicLevel() (volume int, muted bool, err error) {
	ab := defaultAudioBackend()
	backend := ab.DetectAudioBackend()
	if backend == "" {
		return 0, false, ErrNoAudioBackend
	}

	switch backend {
	case AudioBackendPipeWire, AudioBackendPulseAudio:
		return getPulseAudioMicLevel(ab.cfg)
	case AudioBackendALSA:
		return getALSAMicLevel(ab.cfg)
	default:
		return 0, false, ErrNoAudioBackend
	}
}

// DetectAudioBackend probes and returns the active audio backend.
func (ab *AudioBackend) DetectAudioBackend() string {
	ab.backendOnce.Do(func() {
		ab.backendCached = ab.cfg.DetectBackendFn(ab.cfg)
	})
	return ab.backendCached
}

func detectAudioBackend(cfg AudioConfig) string {
	if cfg.HasCommandFn(cmdPactl) && cfg.CommandRunsFn(cmdPactl, "info") {
		if cfg.HasCommandFn("pw-cli") && cfg.CommandRunsFn("pw-cli", "info", "0") {
			return AudioBackendPipeWire
		}
		return AudioBackendPulseAudio
	}

	if cfg.HasCommandFn(cmdAmixer) && cfg.CommandRunsFn(cmdAmixer, "scontrols") {
		return AudioBackendALSA
	}

	return ""
}

func resetAudioBackendCache() {
	ab := defaultAudioBackend()
	ab.backendCached = ""
	ab.backendOnce = sync.Once{}
}

func muteCommand(backend string, target AudioTarget) (string, []string, error) {
	switch backend {
	case AudioBackendPipeWire, AudioBackendPulseAudio:
		if target == AudioTargetSink {
			return cmdPactl, []string{"set-sink-mute", "@DEFAULT_SINK@", "toggle"}, nil
		}
		return cmdPactl, []string{"set-source-mute", "@DEFAULT_SOURCE@", "toggle"}, nil
	case AudioBackendALSA:
		if target == AudioTargetSink {
			return cmdAmixer, []string{"set", "Master", "toggle"}, nil
		}
		return cmdAmixer, []string{"set", "Capture", "toggle"}, nil
	default:
		return "", nil, ErrNoAudioBackend
	}
}

func volumeCommand(backend string, target AudioTarget, delta int) (string, []string, error) {
	switch backend {
	case AudioBackendPipeWire, AudioBackendPulseAudio:
		subject := "@DEFAULT_SINK@"
		action := "set-sink-volume"
		if target == AudioTargetSource {
			subject = "@DEFAULT_SOURCE@"
			action = "set-source-volume"
		}
		if delta > 0 {
			return cmdPactl, []string{action, subject, fmt.Sprintf("+%d%%", delta)}, nil
		}
		return cmdPactl, []string{action, subject, fmt.Sprintf("%d%%", delta)}, nil
	case AudioBackendALSA:
		control := "Master"
		if target == AudioTargetSource {
			control = "Capture"
		}
		if delta > 0 {
			return cmdAmixer, []string{"set", control, fmt.Sprintf("%d%%+", delta)}, nil
		}
		return cmdAmixer, []string{"set", control, fmt.Sprintf("%d%%-", -delta)}, nil
	default:
		return "", nil, ErrNoAudioBackend
	}
}

func hasCommand(cmd string) bool {
	_, err := exec.LookPath(cmd)
	return err == nil
}

func commandRuns(cmd string, args ...string) bool {
	return runCommand(cmd, args...) == nil
}

func runCommand(cmd string, args ...string) error {
	return exec.Command(cmd, args...).Run()
}

func commandOutput(cmd string, args ...string) ([]byte, error) {
	return exec.Command(cmd, args...).CombinedOutput()
}

func getPulseAudioVolume(cfg AudioConfig) (volume int, muted bool, err error) {
	output, err := cfg.CommandOutFn(cmdPactl, "get-sink-volume", "@DEFAULT_SINK@")
	if err != nil {
		return 0, false, fmt.Errorf("failed to get volume: %w", err)
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "Volume:") {
			fields := strings.Fields(line)
			for i, field := range fields {
				if strings.HasSuffix(field, "%") && i > 0 {
					pct := strings.TrimSuffix(field, "%")
					vol, err := strconv.Atoi(pct)
					if err != nil {
						continue
					}
					return vol, false, nil
				}
			}
		}
	}

	output, err = cfg.CommandOutFn(cmdPactl, "get-sink-mute", "@DEFAULT_SINK@")
	if err == nil {
		muted = strings.Contains(string(output), "yes")
	}

	return 0, muted, nil
}

func getPulseAudioMicLevel(cfg AudioConfig) (volume int, muted bool, err error) {
	output, err := cfg.CommandOutFn(cmdPactl, "get-source-volume", "@DEFAULT_SOURCE@")
	if err != nil {
		return 0, false, fmt.Errorf("failed to get mic level: %w", err)
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "Volume:") {
			fields := strings.Fields(line)
			for i, field := range fields {
				if strings.HasSuffix(field, "%") && i > 0 {
					pct := strings.TrimSuffix(field, "%")
					vol, err := strconv.Atoi(pct)
					if err != nil {
						continue
					}
					return vol, false, nil
				}
			}
		}
	}

	output, err = cfg.CommandOutFn(cmdPactl, "get-source-mute", "@DEFAULT_SOURCE@")
	if err == nil {
		muted = strings.Contains(string(output), "yes")
	}

	return 0, muted, nil
}

func getALSAPulseVolume(cfg AudioConfig) (volume int, muted bool, err error) {
	output, err := cfg.CommandOutFn(cmdAmixer, "get", "Master")
	if err != nil {
		return 0, false, fmt.Errorf("failed to get volume: %w", err)
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "Playback") {
			if strings.Contains(line, "[off]") {
				return 0, true, nil
			}
			idx := strings.Index(line, "[")
			if idx != -1 {
				line = line[idx+1:]
				idx = strings.Index(line, "%")
				if idx != -1 {
					volStr := line[:idx]
					vol, err := strconv.Atoi(volStr)
					if err != nil {
						continue
					}
					return vol, false, nil
				}
			}
		}
	}

	return 0, false, nil
}

func getALSAMicLevel(cfg AudioConfig) (volume int, muted bool, err error) {
	output, err := cfg.CommandOutFn(cmdAmixer, "get", "Capture")
	if err != nil {
		return 0, false, fmt.Errorf("failed to get mic level: %w", err)
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "Capture") {
			if strings.Contains(line, "[off]") {
				return 0, true, nil
			}
			idx := strings.Index(line, "[")
			if idx != -1 {
				line = line[idx+1:]
				idx = strings.Index(line, "%")
				if idx != -1 {
					volStr := line[:idx]
					vol, err := strconv.Atoi(volStr)
					if err != nil {
						continue
					}
					return vol, false, nil
				}
			}
		}
	}

	return 0, false, nil
}
