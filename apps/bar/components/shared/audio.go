package shared

import (
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"sync"
)

var ErrNoAudioBackend = errors.New("no audio backend available")

const (
	AudioBackendPipeWire   = "pipewire"
	AudioBackendPulseAudio = "pulseaudio"
	AudioBackendALSA       = "alsa"
)

type AudioTarget int

const (
	AudioTargetSink AudioTarget = iota
	AudioTargetSource
)

// AudioConfig provides injection points for testing audio backends.
// Use [SetAudioConfig] to override in tests.
type AudioConfig struct {
	HasCommandFn  func(cmd string) bool
	CommandRunsFn func(cmd string, args ...string) bool
	CommandRunFn  func(cmd string, args ...string) error
	CommandOutFn  func(cmd string, args ...string) ([]byte, error)
}

//nolint:gochecknoglobals // process-wide config with sealed init and test seam
var audioCfg AudioConfig

func init() {
	audioCfg = withDefaultAudioConfig(AudioConfig{
		HasCommandFn:  hasCommand,
		CommandRunsFn: commandRuns,
		CommandRunFn:  runCommand,
		CommandOutFn:  commandOutput,
	})
}

// SetAudioConfig allows overriding command checks for testing.
func SetAudioConfig(cfg AudioConfig) {
	audioCfg = withDefaultAudioConfig(cfg)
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
	return cfg
}

//nolint:gochecknoglobals // process-wide cache for backend probing
var (
	audioBackendOnce   sync.Once
	audioBackendCached string
)

func ToggleMute(target AudioTarget) error {
	backend := DetectAudioBackend()
	cmd, args, err := muteCommand(backend, target)
	if err != nil {
		return err
	}
	return audioCfg.CommandRunFn(cmd, args...)
}

func SetVolume(target AudioTarget, delta int) error {
	backend := DetectAudioBackend()
	cmd, args, err := volumeCommand(backend, target, delta)
	if err != nil {
		return err
	}
	return audioCfg.CommandRunFn(cmd, args...)
}

func GetAudioVolume() (volume int, muted bool, err error) {
	backend := DetectAudioBackend()
	if backend == "" {
		return 0, false, ErrNoAudioBackend
	}

	switch backend {
	case AudioBackendPipeWire, AudioBackendPulseAudio:
		return getPulseAudioVolume()
	case AudioBackendALSA:
		return getALSAPulseVolume()
	default:
		return 0, false, ErrNoAudioBackend
	}
}

func GetMicLevel() (volume int, muted bool, err error) {
	backend := DetectAudioBackend()
	if backend == "" {
		return 0, false, ErrNoAudioBackend
	}

	switch backend {
	case AudioBackendPipeWire, AudioBackendPulseAudio:
		return getPulseAudioMicLevel()
	case AudioBackendALSA:
		return getALSAMicLevel()
	default:
		return 0, false, ErrNoAudioBackend
	}
}

func DetectAudioBackend() string {
	audioBackendOnce.Do(func() {
		audioBackendCached = detectAudioBackend()
	})
	return audioBackendCached
}

func detectAudioBackend() string {
	if audioCfg.HasCommandFn("pactl") && audioCfg.CommandRunsFn("pactl", "info") {
		if audioCfg.HasCommandFn("pw-cli") && audioCfg.CommandRunsFn("pw-cli", "info", "0") {
			return AudioBackendPipeWire
		}
		return AudioBackendPulseAudio
	}

	if audioCfg.HasCommandFn("amixer") && audioCfg.CommandRunsFn("amixer", "scontrols") {
		return AudioBackendALSA
	}

	return ""
}

func resetAudioBackendCache() {
	audioBackendCached = ""
	audioBackendOnce = sync.Once{}
}

func muteCommand(backend string, target AudioTarget) (string, []string, error) {
	switch backend {
	case AudioBackendPipeWire, AudioBackendPulseAudio:
		if target == AudioTargetSink {
			return "pactl", []string{"set-sink-mute", "@DEFAULT_SINK@", "toggle"}, nil
		}
		return "pactl", []string{"set-source-mute", "@DEFAULT_SOURCE@", "toggle"}, nil
	case AudioBackendALSA:
		if target == AudioTargetSink {
			return "amixer", []string{"set", "Master", "toggle"}, nil
		}
		return "amixer", []string{"set", "Capture", "toggle"}, nil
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
			return "pactl", []string{action, subject, fmt.Sprintf("+%d%%", delta)}, nil
		}
		return "pactl", []string{action, subject, fmt.Sprintf("%d%%", delta)}, nil
	case AudioBackendALSA:
		control := "Master"
		if target == AudioTargetSource {
			control = "Capture"
		}
		if delta > 0 {
			return "amixer", []string{"set", control, fmt.Sprintf("%d%%+", delta)}, nil
		}
		return "amixer", []string{"set", control, fmt.Sprintf("%d%%-", -delta)}, nil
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

func getPulseAudioVolume() (volume int, muted bool, err error) {
	output, err := audioCfg.CommandOutFn("pactl", "get-sink-volume", "@DEFAULT_SINK@")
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
					vol, _ := strconv.Atoi(pct)
					return vol, false, nil
				}
			}
		}
	}

	output, err = audioCfg.CommandOutFn("pactl", "get-sink-mute", "@DEFAULT_SINK@")
	if err == nil {
		muted = strings.Contains(string(output), "yes")
	}

	return 0, muted, nil
}

func getPulseAudioMicLevel() (volume int, muted bool, err error) {
	output, err := audioCfg.CommandOutFn("pactl", "get-source-volume", "@DEFAULT_SOURCE@")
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
					vol, _ := strconv.Atoi(pct)
					return vol, false, nil
				}
			}
		}
	}

	output, err = audioCfg.CommandOutFn("pactl", "get-source-mute", "@DEFAULT_SOURCE@")
	if err == nil {
		muted = strings.Contains(string(output), "yes")
	}

	return 0, muted, nil
}

func getALSAPulseVolume() (volume int, muted bool, err error) {
	output, err := audioCfg.CommandOutFn("amixer", "get", "Master")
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
					vol, _ := strconv.Atoi(volStr)
					return vol, false, nil
				}
			}
		}
	}

	return 0, false, nil
}

func getALSAMicLevel() (volume int, muted bool, err error) {
	output, err := audioCfg.CommandOutFn("amixer", "get", "Capture")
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
					vol, _ := strconv.Atoi(volStr)
					return vol, false, nil
				}
			}
		}
	}

	return 0, false, nil
}
