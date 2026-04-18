package shared

import (
	"fmt"
	"os/exec"

	"my_bar/internal/sysutil"
)

type AudioTarget int

const (
	AudioTargetSink AudioTarget = iota
	AudioTargetSource
)

func ToggleMute(target AudioTarget) error {
	backend := sysutil.DetectAudioBackend()
	cmd, err := muteCommand(backend, target)
	if err != nil {
		return err
	}
	return cmd.Run()
}

func SetVolume(target AudioTarget, delta int) error {
	backend := sysutil.DetectAudioBackend()
	cmd, err := volumeCommand(backend, target, delta)
	if err != nil {
		return err
	}
	return cmd.Run()
}

func muteCommand(backend string, target AudioTarget) (*exec.Cmd, error) {
	switch backend {
	case "pipewire", "pulseaudio":
		if target == AudioTargetSink {
			return exec.Command("pactl", "set-sink-mute", "@DEFAULT_SINK@", "toggle"), nil
		}
		return exec.Command("pactl", "set-source-mute", "@DEFAULT_SOURCE@", "toggle"), nil
	case "alsa":
		if target == AudioTargetSink {
			return exec.Command("amixer", "set", "Master", "toggle"), nil
		}
		return exec.Command("amixer", "set", "Capture", "toggle"), nil
	default:
		return nil, fmt.Errorf("no audio backend available")
	}
}

func volumeCommand(backend string, target AudioTarget, delta int) (*exec.Cmd, error) {
	switch backend {
	case "pipewire", "pulseaudio":
		subject := "@DEFAULT_SINK@"
		action := "set-sink-volume"
		if target == AudioTargetSource {
			subject = "@DEFAULT_SOURCE@"
			action = "set-source-volume"
		}
		if delta > 0 {
			return exec.Command("pactl", action, subject, fmt.Sprintf("+%d%%", delta)), nil
		}
		return exec.Command("pactl", action, subject, fmt.Sprintf("%d%%", delta)), nil
	case "alsa":
		control := "Master"
		if target == AudioTargetSource {
			control = "Capture"
		}
		if delta > 0 {
			return exec.Command("amixer", "set", control, fmt.Sprintf("%d%%+", delta)), nil
		}
		return exec.Command("amixer", "set", control, fmt.Sprintf("%d%%-", -delta)), nil
	default:
		return nil, fmt.Errorf("no audio backend available")
	}
}
