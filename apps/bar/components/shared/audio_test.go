package shared

import (
	"errors"
	"strings"
	"sync/atomic"
	"testing"
)

func TestDetectAudioBackend_CachesProbeResult(t *testing.T) {
	t.Cleanup(resetAudioBackendCache)

	var hasCommandCalls int32
	var commandRunsCalls int32

	SetAudioConfig(AudioConfig{
		HasCommandFn: func(cmd string) bool {
			atomic.AddInt32(&hasCommandCalls, 1)
			return cmd == "pactl"
		},
		CommandRunsFn: func(cmd string, args ...string) bool {
			atomic.AddInt32(&commandRunsCalls, 1)
			return cmd == "pactl"
		},
	})
	t.Cleanup(func() { SetAudioConfig(AudioConfig{}) })

	ab := defaultAudioBackend()
	first := ab.DetectAudioBackend()
	second := ab.DetectAudioBackend()

	if first != AudioBackendPulseAudio {
		t.Fatalf("expected first detection to be pulseaudio, got %q", first)
	}
	if second != first {
		t.Fatalf("expected second detection to use cache and match first (%q), got %q", first, second)
	}

	if got := atomic.LoadInt32(&hasCommandCalls); got == 0 {
		t.Fatalf("expected command probing on first call")
	}
	if got := atomic.LoadInt32(&commandRunsCalls); got == 0 {
		t.Fatalf("expected runnable checks on first call")
	}

	hasBefore := atomic.LoadInt32(&hasCommandCalls)
	runsBefore := atomic.LoadInt32(&commandRunsCalls)
	_ = ab.DetectAudioBackend()
	if got := atomic.LoadInt32(&hasCommandCalls); got != hasBefore {
		t.Fatalf("expected no additional hasCommand probes after cache, got %d -> %d", hasBefore, got)
	}
	if got := atomic.LoadInt32(&commandRunsCalls); got != runsBefore {
		t.Fatalf("expected no additional commandRuns probes after cache, got %d -> %d", runsBefore, got)
	}
}

func TestToggleMute_UsesInjectedCommandRunner(t *testing.T) {
	t.Cleanup(resetAudioBackendCache)
	t.Cleanup(func() { SetAudioConfig(AudioConfig{}) })

	var gotCmd string
	var gotArgs []string
	SetAudioConfig(AudioConfig{
		HasCommandFn:  func(cmd string) bool { return cmd == "pactl" },
		CommandRunsFn: func(cmd string, args ...string) bool { return cmd == "pactl" },
		CommandRunFn: func(cmd string, args ...string) error {
			gotCmd = cmd
			gotArgs = append([]string(nil), args...)
			return nil
		},
	})

	if err := ToggleMute(AudioTargetSink); err != nil {
		t.Fatalf("ToggleMute error: %v", err)
	}
	if gotCmd != "pactl" {
		t.Fatalf("command = %q, want pactl", gotCmd)
	}
	want := []string{"set-sink-mute", "@DEFAULT_SINK@", "toggle"}
	if strings.Join(gotArgs, " ") != strings.Join(want, " ") {
		t.Fatalf("args = %q, want %q", strings.Join(gotArgs, " "), strings.Join(want, " "))
	}
}

func TestSetVolume_UsesInjectedCommandRunner(t *testing.T) {
	t.Cleanup(resetAudioBackendCache)
	t.Cleanup(func() { SetAudioConfig(AudioConfig{}) })

	var gotCmd string
	var gotArgs []string
	SetAudioConfig(AudioConfig{
		HasCommandFn:  func(cmd string) bool { return cmd == "pactl" },
		CommandRunsFn: func(cmd string, args ...string) bool { return cmd == "pactl" },
		CommandRunFn: func(cmd string, args ...string) error {
			gotCmd = cmd
			gotArgs = append([]string(nil), args...)
			return nil
		},
	})

	if err := SetVolume(AudioTargetSource, 7); err != nil {
		t.Fatalf("SetVolume error: %v", err)
	}
	if gotCmd != "pactl" {
		t.Fatalf("command = %q, want pactl", gotCmd)
	}
	want := []string{"set-source-volume", "@DEFAULT_SOURCE@", "+7%"}
	if strings.Join(gotArgs, " ") != strings.Join(want, " ") {
		t.Fatalf("args = %q, want %q", strings.Join(gotArgs, " "), strings.Join(want, " "))
	}
}

func TestGetAudioVolume_UsesInjectedOutput(t *testing.T) {
	t.Cleanup(resetAudioBackendCache)
	t.Cleanup(func() { SetAudioConfig(AudioConfig{}) })

	SetAudioConfig(AudioConfig{
		HasCommandFn:  func(cmd string) bool { return cmd == "pactl" },
		CommandRunsFn: func(cmd string, args ...string) bool { return cmd == "pactl" },
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			if cmd == "pactl" && len(args) == 2 && args[0] == "get-sink-volume" {
				return []byte("Volume: front-left: 65536 / 42% / 0.00 dB\n"), nil
			}
			return nil, errors.New("unexpected command")
		},
	})

	vol, muted, err := GetAudioVolume()
	if err != nil {
		t.Fatalf("GetAudioVolume error: %v", err)
	}
	if vol != 42 || muted {
		t.Fatalf("volume/muted = %d/%v, want 42/false", vol, muted)
	}
}

func TestGetAudioVolume_FallsBackToMuteWhenNoPercentFound(t *testing.T) {
	t.Cleanup(resetAudioBackendCache)
	t.Cleanup(func() { SetAudioConfig(AudioConfig{}) })

	SetAudioConfig(AudioConfig{
		HasCommandFn:  func(cmd string) bool { return cmd == "pactl" },
		CommandRunsFn: func(cmd string, args ...string) bool { return cmd == "pactl" },
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			if cmd != "pactl" || len(args) == 0 {
				return nil, errors.New("unexpected command")
			}
			switch args[0] {
			case "get-sink-volume":
				return []byte("Volume: unavailable\n"), nil
			case "get-sink-mute":
				return []byte("Mute: yes\n"), nil
			default:
				return nil, errors.New("unexpected args")
			}
		},
	})

	vol, muted, err := GetAudioVolume()
	if err != nil {
		t.Fatalf("GetAudioVolume error: %v", err)
	}
	if vol != 0 || !muted {
		t.Fatalf("volume/muted = %d/%v, want 0/true", vol, muted)
	}
}
