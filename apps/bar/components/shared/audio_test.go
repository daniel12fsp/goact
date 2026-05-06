package shared

import (
	"errors"
	"strings"
	"sync/atomic"
	"sync"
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

func TestDetectAudioBackend_PipeWire(t *testing.T) {
	t.Cleanup(resetAudioBackendCache)
	t.Cleanup(func() { SetAudioConfig(AudioConfig{}) })

	SetAudioConfig(AudioConfig{
		HasCommandFn: func(cmd string) bool {
			return cmd == "pactl" || cmd == "pw-cli"
		},
		CommandRunsFn: func(cmd string, args ...string) bool {
			if cmd == "pactl" {
				return true
			}
			if cmd == "pw-cli" && len(args) == 2 && args[0] == "info" {
				return true
			}
			return false
		},
	})

	backend := detectAudioBackend(AudioConfig{
		HasCommandFn: func(cmd string) bool {
			return cmd == "pactl" || cmd == "pw-cli"
		},
		CommandRunsFn: func(cmd string, args ...string) bool {
			if cmd == "pactl" {
				return true
			}
			if cmd == "pw-cli" && len(args) == 2 && args[0] == "info" {
				return true
			}
			return false
		},
	})
	if backend != AudioBackendPipeWire {
		t.Errorf("expected pipewire, got %q", backend)
	}
}

func TestDetectAudioBackend_PulseAudio(t *testing.T) {
	backend := detectAudioBackend(AudioConfig{
		HasCommandFn: func(cmd string) bool {
			return cmd == "pactl"
		},
		CommandRunsFn: func(cmd string, args ...string) bool {
			return cmd == "pactl"
		},
	})
	if backend != AudioBackendPulseAudio {
		t.Errorf("expected pulseaudio, got %q", backend)
	}
}

func TestDetectAudioBackend_ALSA(t *testing.T) {
	backend := detectAudioBackend(AudioConfig{
		HasCommandFn: func(cmd string) bool {
			return cmd == "amixer"
		},
		CommandRunsFn: func(cmd string, args ...string) bool {
			return cmd == "amixer"
		},
	})
	if backend != AudioBackendALSA {
		t.Errorf("expected alsa, got %q", backend)
	}
}

func TestDetectAudioBackend_None(t *testing.T) {
	backend := detectAudioBackend(AudioConfig{
		HasCommandFn:  func(cmd string) bool { return false },
		CommandRunsFn: func(cmd string, args ...string) bool { return false },
	})
	if backend != "" {
		t.Errorf("expected empty, got %q", backend)
	}
}

func TestMuteCommand_PulseAudioSink(t *testing.T) {
	cmd, args, err := muteCommand(AudioBackendPulseAudio, AudioTargetSink)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if cmd != "pactl" {
		t.Errorf("cmd = %q, want pactl", cmd)
	}
	if strings.Join(args, " ") != "set-sink-mute @DEFAULT_SINK@ toggle" {
		t.Errorf("args = %q", strings.Join(args, " "))
	}
}

func TestMuteCommand_PulseAudioSource(t *testing.T) {
	cmd, args, err := muteCommand(AudioBackendPulseAudio, AudioTargetSource)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if cmd != "pactl" {
		t.Errorf("cmd = %q, want pactl", cmd)
	}
	if strings.Join(args, " ") != "set-source-mute @DEFAULT_SOURCE@ toggle" {
		t.Errorf("args = %q", strings.Join(args, " "))
	}
}

func TestMuteCommand_ALSASink(t *testing.T) {
	cmd, args, err := muteCommand(AudioBackendALSA, AudioTargetSink)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if cmd != "amixer" {
		t.Errorf("cmd = %q, want amixer", cmd)
	}
	want := "set Master toggle"
	if strings.Join(args, " ") != want {
		t.Errorf("args = %q, want %q", strings.Join(args, " "), want)
	}
}

func TestMuteCommand_ALSASource(t *testing.T) {
	cmd, args, err := muteCommand(AudioBackendALSA, AudioTargetSource)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if cmd != "amixer" {
		t.Errorf("cmd = %q, want amixer", cmd)
	}
	want := "set Capture toggle"
	if strings.Join(args, " ") != want {
		t.Errorf("args = %q, want %q", strings.Join(args, " "), want)
	}
}

func TestMuteCommand_UnknownBackend(t *testing.T) {
	_, _, err := muteCommand("unknown", AudioTargetSink)
	if !errors.Is(err, ErrNoAudioBackend) {
		t.Errorf("expected ErrNoAudioBackend, got %v", err)
	}
}

func TestVolumeCommand_PulseAudioSinkPositive(t *testing.T) {
	cmd, args, err := volumeCommand(AudioBackendPulseAudio, AudioTargetSink, 5)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if cmd != "pactl" {
		t.Errorf("cmd = %q, want pactl", cmd)
	}
	want := "set-sink-volume @DEFAULT_SINK@ +5%"
	if strings.Join(args, " ") != want {
		t.Errorf("args = %q, want %q", strings.Join(args, " "), want)
	}
}

func TestVolumeCommand_PulseAudioSinkNegative(t *testing.T) {
	cmd, args, err := volumeCommand(AudioBackendPulseAudio, AudioTargetSink, -3)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if cmd != "pactl" {
		t.Errorf("cmd = %q, want pactl", cmd)
	}
	want := "set-sink-volume @DEFAULT_SINK@ -3%"
	if strings.Join(args, " ") != want {
		t.Errorf("args = %q, want %q", strings.Join(args, " "), want)
	}
}

func TestVolumeCommand_PulseAudioSourcePositive(t *testing.T) {
	cmd, args, err := volumeCommand(AudioBackendPulseAudio, AudioTargetSource, 10)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if cmd != "pactl" {
		t.Errorf("cmd = %q, want pactl", cmd)
	}
	want := "set-source-volume @DEFAULT_SOURCE@ +10%"
	if strings.Join(args, " ") != want {
		t.Errorf("args = %q, want %q", strings.Join(args, " "), want)
	}
}

func TestVolumeCommand_ALSASinkPositive(t *testing.T) {
	cmd, args, err := volumeCommand(AudioBackendALSA, AudioTargetSink, 5)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if cmd != "amixer" {
		t.Errorf("cmd = %q, want amixer", cmd)
	}
	want := "set Master 5%+"
	if strings.Join(args, " ") != want {
		t.Errorf("args = %q, want %q", strings.Join(args, " "), want)
	}
}

func TestVolumeCommand_ALSASinkNegative(t *testing.T) {
	cmd, args, err := volumeCommand(AudioBackendALSA, AudioTargetSink, -3)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if cmd != "amixer" {
		t.Errorf("cmd = %q, want amixer", cmd)
	}
	want := "set Master 3%-"
	if strings.Join(args, " ") != want {
		t.Errorf("args = %q, want %q", strings.Join(args, " "), want)
	}
}

func TestVolumeCommand_ALSASourcePositive(t *testing.T) {
	cmd, args, err := volumeCommand(AudioBackendALSA, AudioTargetSource, 7)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if cmd != "amixer" {
		t.Errorf("cmd = %q, want amixer", cmd)
	}
	want := "set Capture 7%+"
	if strings.Join(args, " ") != want {
		t.Errorf("args = %q, want %q", strings.Join(args, " "), want)
	}
}

func TestVolumeCommand_UnknownBackend(t *testing.T) {
	_, _, err := volumeCommand("unknown", AudioTargetSink, 5)
	if !errors.Is(err, ErrNoAudioBackend) {
		t.Errorf("expected ErrNoAudioBackend, got %v", err)
	}
}

func TestNewAudioBackend_NilConfig(t *testing.T) {
	ab := NewAudioBackend(AudioConfig{})
	if ab == nil {
		t.Fatal("expected non-nil backend")
	}
	// Should have default functions
	if ab.cfg.HasCommandFn == nil {
		t.Error("expected HasCommandFn to be set")
	}
	if ab.cfg.CommandRunsFn == nil {
		t.Error("expected CommandRunsFn to be set")
	}
}

func TestGetPulseAudioVolume_Mic(t *testing.T) {
	cfg := AudioConfig{
		HasCommandFn:  func(cmd string) bool { return true },
		CommandRunsFn: func(cmd string, args ...string) bool { return true },
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			if args[0] == "get-source-volume" {
				return []byte("Volume: front-left: 32768 / 50% / -20.00 dB\n"), nil
			}
			return nil, errors.New("unexpected")
		},
	}
	vol, muted, err := getPulseAudioMicLevel(cfg)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if vol != 50 {
		t.Errorf("vol = %d, want 50", vol)
	}
	if muted {
		t.Error("expected not muted")
	}
}

func TestGetPulseAudioMicLevel_FallsBackToMute(t *testing.T) {
	cfg := AudioConfig{
		HasCommandFn:  func(cmd string) bool { return true },
		CommandRunsFn: func(cmd string, args ...string) bool { return true },
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			switch args[0] {
			case "get-source-volume":
				return []byte("Volume: unavailable\n"), nil
			case "get-source-mute":
				return []byte("Mute: yes\n"), nil
			}
			return nil, errors.New("unexpected")
		},
	}
	_, muted, err := getPulseAudioMicLevel(cfg)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if !muted {
		t.Error("expected muted")
	}
}

func TestGetALSAPulseVolume(t *testing.T) {
	cfg := AudioConfig{
		HasCommandFn:  func(cmd string) bool { return true },
		CommandRunsFn: func(cmd string, args ...string) bool { return true },
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			return []byte("  Front Left: Playback 100 [50%] [on]\n"), nil
		},
	}
	vol, muted, err := getALSAPulseVolume(cfg)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if vol != 50 {
		t.Errorf("vol = %d, want 50", vol)
	}
	if muted {
		t.Error("expected not muted")
	}
}

func TestGetALSAPulseVolume_Muted(t *testing.T) {
	cfg := AudioConfig{
		HasCommandFn:  func(cmd string) bool { return true },
		CommandRunsFn: func(cmd string, args ...string) bool { return true },
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			return []byte("  Front Left: Playback 100 [50%] [off]\n"), nil
		},
	}
	_, muted, err := getALSAPulseVolume(cfg)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if !muted {
		t.Error("expected muted")
	}
}

func TestGetALSAMicLevel(t *testing.T) {
	cfg := AudioConfig{
		HasCommandFn:  func(cmd string) bool { return true },
		CommandRunsFn: func(cmd string, args ...string) bool { return true },
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			return []byte("  Front Left: Capture 100 [75%] [on]\n"), nil
		},
	}
	vol, muted, err := getALSAMicLevel(cfg)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if vol != 75 {
		t.Errorf("vol = %d, want 75", vol)
	}
	if muted {
		t.Error("expected not muted")
	}
}

func TestGetALSAMicLevel_Muted(t *testing.T) {
	cfg := AudioConfig{
		HasCommandFn:  func(cmd string) bool { return true },
		CommandRunsFn: func(cmd string, args ...string) bool { return true },
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			return []byte("  Front Left: Capture 100 [75%] [off]\n"), nil
		},
	}
	_, muted, err := getALSAMicLevel(cfg)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if !muted {
		t.Error("expected muted")
	}
}

func TestSetVolume_NegativeDelta(t *testing.T) {
	t.Cleanup(resetAudioBackendCache)
	t.Cleanup(func() { SetAudioConfig(AudioConfig{}) })

	var gotArgs []string
	SetAudioConfig(AudioConfig{
		HasCommandFn:  func(cmd string) bool { return cmd == "pactl" },
		CommandRunsFn: func(cmd string, args ...string) bool { return cmd == "pactl" },
		CommandRunFn: func(cmd string, args ...string) error {
			gotArgs = append([]string(nil), args...)
			return nil
		},
	})

	if err := SetVolume(AudioTargetSink, -5); err != nil {
		t.Fatalf("SetVolume error: %v", err)
	}
	want := "set-sink-volume @DEFAULT_SINK@ -5%"
	if strings.Join(gotArgs, " ") != want {
		t.Errorf("args = %q, want %q", strings.Join(gotArgs, " "), want)
	}
}

func TestToggleMute_Source(t *testing.T) {
	t.Cleanup(resetAudioBackendCache)
	t.Cleanup(func() { SetAudioConfig(AudioConfig{}) })

	var gotArgs []string
	SetAudioConfig(AudioConfig{
		HasCommandFn:  func(cmd string) bool { return cmd == "pactl" },
		CommandRunsFn: func(cmd string, args ...string) bool { return cmd == "pactl" },
		CommandRunFn: func(cmd string, args ...string) error {
			gotArgs = append([]string(nil), args...)
			return nil
		},
	})

	if err := ToggleMute(AudioTargetSource); err != nil {
		t.Fatalf("ToggleMute error: %v", err)
	}
	want := "set-source-mute @DEFAULT_SOURCE@ toggle"
	if strings.Join(gotArgs, " ") != want {
		t.Errorf("args = %q, want %q", strings.Join(gotArgs, " "), want)
	}
}

func TestGetMicLevel_PulseAudio(t *testing.T) {
	t.Cleanup(resetAudioBackendCache)
	t.Cleanup(func() { SetAudioConfig(AudioConfig{}) })

	SetAudioConfig(AudioConfig{
		HasCommandFn:  func(cmd string) bool { return cmd == "pactl" },
		CommandRunsFn: func(cmd string, args ...string) bool { return cmd == "pactl" },
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			return []byte("Volume: front-left: 40000 / 80% / -10.00 dB\n"), nil
		},
	})

	vol, muted, err := GetMicLevel()
	if err != nil {
		t.Fatalf("GetMicLevel error: %v", err)
	}
	if vol != 80 {
		t.Errorf("vol = %d, want 80", vol)
	}
	if muted {
		t.Error("expected not muted")
	}
}

func TestGetMicLevel_NoBackend(t *testing.T) {
	t.Cleanup(resetAudioBackendCache)
	t.Cleanup(func() { SetAudioConfig(AudioConfig{}) })

	SetAudioConfig(AudioConfig{
		HasCommandFn:  func(cmd string) bool { return false },
		CommandRunsFn: func(cmd string, args ...string) bool { return false },
	})

	_, _, err := GetMicLevel()
	if !errors.Is(err, ErrNoAudioBackend) {
		t.Errorf("expected ErrNoAudioBackend, got %v", err)
	}
}

func TestGetAudioVolume_NoBackend(t *testing.T) {
	t.Cleanup(resetAudioBackendCache)
	t.Cleanup(func() { SetAudioConfig(AudioConfig{}) })

	SetAudioConfig(AudioConfig{
		HasCommandFn:  func(cmd string) bool { return false },
		CommandRunsFn: func(cmd string, args ...string) bool { return false },
	})

	_, _, err := GetAudioVolume()
	if !errors.Is(err, ErrNoAudioBackend) {
		t.Errorf("expected ErrNoAudioBackend, got %v", err)
	}
}

func TestDefaultAudioBackend_FirstDo(t *testing.T) {
	// Directly reset the singleton to test the once.Do path
	audioDefault = nil
	audioDefaultOnce = sync.Once{}
	defer func() { audioDefault = nil; audioDefaultOnce = sync.Once{} }()
	ab := defaultAudioBackend()
	if ab == nil {
		t.Fatal("expected non-nil")
	}
	ab2 := defaultAudioBackend()
	if ab != ab2 {
		t.Error("expected same instance")
	}
}

func TestToggleMute_UnknownBackend(t *testing.T) {
	t.Cleanup(resetAudioBackendCache)
	t.Cleanup(func() { SetAudioConfig(AudioConfig{}) })

	SetAudioConfig(AudioConfig{
		HasCommandFn:  func(cmd string) bool { return false },
		CommandRunsFn: func(cmd string, args ...string) bool { return false },
	})

	err := ToggleMute(AudioTargetSink)
	if !errors.Is(err, ErrNoAudioBackend) {
		t.Errorf("expected ErrNoAudioBackend, got %v", err)
	}
}

func TestSetVolume_UnknownBackend(t *testing.T) {
	t.Cleanup(resetAudioBackendCache)
	t.Cleanup(func() { SetAudioConfig(AudioConfig{}) })

	SetAudioConfig(AudioConfig{
		HasCommandFn:  func(cmd string) bool { return false },
		CommandRunsFn: func(cmd string, args ...string) bool { return false },
	})

	err := SetVolume(AudioTargetSink, 5)
	if !errors.Is(err, ErrNoAudioBackend) {
		t.Errorf("expected ErrNoAudioBackend, got %v", err)
	}
}

func TestToggleMute_ErrorPath(t *testing.T) {
	t.Cleanup(resetAudioBackendCache)
	t.Cleanup(func() { SetAudioConfig(AudioConfig{}) })

	SetAudioConfig(AudioConfig{
		HasCommandFn:  func(cmd string) bool { return cmd == "pactl" },
		CommandRunsFn: func(cmd string, args ...string) bool { return cmd == "pactl" },
		CommandRunFn:  func(cmd string, args ...string) error { return errors.New("fail") },
	})

	err := ToggleMute(AudioTargetSink)
	if err == nil {
		t.Error("expected error")
	}
}

func TestSetVolume_ErrorPath(t *testing.T) {
	t.Cleanup(resetAudioBackendCache)
	t.Cleanup(func() { SetAudioConfig(AudioConfig{}) })

	SetAudioConfig(AudioConfig{
		HasCommandFn:  func(cmd string) bool { return cmd == "pactl" },
		CommandRunsFn: func(cmd string, args ...string) bool { return cmd == "pactl" },
		CommandRunFn:  func(cmd string, args ...string) error { return errors.New("fail") },
	})

	err := SetVolume(AudioTargetSink, 5)
	if err == nil {
		t.Error("expected error")
	}
}

func TestGetAudioVolume_ALSA(t *testing.T) {
	t.Cleanup(resetAudioBackendCache)
	t.Cleanup(func() { SetAudioConfig(AudioConfig{}) })

	SetAudioConfig(AudioConfig{
		HasCommandFn:  func(cmd string) bool { return cmd == "amixer" },
		CommandRunsFn: func(cmd string, args ...string) bool { return cmd == "amixer" },
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			return []byte("  Front Left: Playback 100 [75%] [on]\n"), nil
		},
	})

	vol, muted, err := GetAudioVolume()
	if err != nil {
		t.Fatalf("GetAudioVolume error: %v", err)
	}
	if vol != 75 || muted {
		t.Errorf("vol=%d muted=%v, want 75/false", vol, muted)
	}
}

func TestGetMicLevel_ALSA(t *testing.T) {
	t.Cleanup(resetAudioBackendCache)
	t.Cleanup(func() { SetAudioConfig(AudioConfig{}) })

	SetAudioConfig(AudioConfig{
		HasCommandFn:  func(cmd string) bool { return cmd == "amixer" },
		CommandRunsFn: func(cmd string, args ...string) bool { return cmd == "amixer" },
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			return []byte("  Front Left: Capture 100 [60%] [on]\n"), nil
		},
	})

	vol, muted, err := GetMicLevel()
	if err != nil {
		t.Fatalf("GetMicLevel error: %v", err)
	}
	if vol != 60 || muted {
		t.Errorf("vol=%d muted=%v, want 60/false", vol, muted)
	}
}

func TestHasCommandExists(t *testing.T) {
	if !hasCommand("echo") && !hasCommand("true") && !hasCommand("ls") {
		t.Skip("no known commands found in PATH")
	}
	if hasCommand("__nonexistent_command_xyz_12345__") {
		t.Error("expected false for nonexistent command")
	}
}

func TestCommandRuns(t *testing.T) {
	if !commandRuns("true") {
		t.Skip("true command not found")
	}
	if commandRuns("__nonexistent_command_xyz_12345__") {
		t.Error("expected false for nonexistent command")
	}
}

func TestRunCommand(t *testing.T) {
	err := runCommand("true")
	if err != nil {
		t.Skipf("true command failed: %v", err)
	}
}

func TestCommandOutput(t *testing.T) {
	out, err := commandOutput("echo", "hello")
	if err != nil {
		t.Skipf("echo command failed: %v", err)
	}
	if !strings.Contains(string(out), "hello") {
		t.Errorf("expected 'hello' in output, got %q", string(out))
	}
}

func TestGetPulseAudioVolume_NoPercentField(t *testing.T) {
	// Lines with Volume but no percentage field
	cfg := AudioConfig{
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			switch args[0] {
			case "get-sink-volume":
				return []byte("Volume: unknown format\n"), nil
			case "get-sink-mute":
				return []byte("Mute: no\n"), nil
			}
			return nil, errors.New("unexpected")
		},
	}
	vol, muted, err := getPulseAudioVolume(cfg)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if vol != 0 || muted {
		t.Errorf("vol=%d muted=%v, want 0/false", vol, muted)
	}
}

func TestGetALSAPulseVolume_NoPercent(t *testing.T) {
	cfg := AudioConfig{
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			return []byte("  Front Left: Playback [on] (no percent)\n"), nil
		},
	}
	vol, muted, err := getALSAPulseVolume(cfg)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	_ = vol
	_ = muted
}

func TestGetALSAMicLevel_NoPercent(t *testing.T) {
	cfg := AudioConfig{
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			return []byte("  Front Left: Capture [on] (no percent)\n"), nil
		},
	}
	vol, muted, err := getALSAMicLevel(cfg)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	_ = vol
	_ = muted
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

// --- GetAudioVolume ALSA path ---

func TestGetAudioVolume_ALSA_Backend(t *testing.T) {
	t.Cleanup(resetAudioBackendCache)
	t.Cleanup(func() { SetAudioConfig(AudioConfig{}) })
	resetAudioBackendCache()

	SetAudioConfig(AudioConfig{
		HasCommandFn:  func(cmd string) bool { return cmd == "amixer" },
		CommandRunsFn: func(cmd string, args ...string) bool { return cmd == "amixer" },
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			return []byte("  Front Left: Playback 100 [75%] [on]\n"), nil
		},
	})

	vol, muted, err := GetAudioVolume()
	if err != nil {
		t.Fatalf("GetAudioVolume error: %v", err)
	}
	if vol != 75 || muted {
		t.Errorf("vol=%d muted=%v, want 75/false", vol, muted)
	}
}

// --- GetMicLevel ALSA path ---

func TestGetMicLevel_ALSA_Backend(t *testing.T) {
	t.Cleanup(resetAudioBackendCache)
	t.Cleanup(func() { SetAudioConfig(AudioConfig{}) })
	resetAudioBackendCache()

	SetAudioConfig(AudioConfig{
		HasCommandFn:  func(cmd string) bool { return cmd == "amixer" },
		CommandRunsFn: func(cmd string, args ...string) bool { return cmd == "amixer" },
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			return []byte("  Front Left: Capture 100 [60%] [on]\n"), nil
		},
	})

	vol, muted, err := GetMicLevel()
	if err != nil {
		t.Fatalf("GetMicLevel error: %v", err)
	}
	if vol != 60 || muted {
		t.Errorf("vol=%d muted=%v, want 60/false", vol, muted)
	}
}

// --- getPulseAudioVolume mute fallback error ---

func TestGetPulseAudioVolume_MuteFallbackError(t *testing.T) {
	cfg := AudioConfig{
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			switch args[0] {
			case "get-sink-volume":
				return []byte("Volume: unavailable\n"), nil
			case "get-sink-mute":
				return nil, errors.New("mute check failed")
			}
			return nil, errors.New("unexpected")
		},
	}
	vol, muted, err := getPulseAudioVolume(cfg)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if vol != 0 {
		t.Errorf("vol = %d, want 0", vol)
	}
	_ = muted
}

// --- getPulseAudioMicLevel mute fallback error ---

func TestGetPulseAudioMicLevel_MuteFallbackError(t *testing.T) {
	cfg := AudioConfig{
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			switch args[0] {
			case "get-source-volume":
				return []byte("Volume: unavailable\n"), nil
			case "get-source-mute":
				return nil, errors.New("mute check failed")
			}
			return nil, errors.New("unexpected")
		},
	}
	vol, muted, err := getPulseAudioMicLevel(cfg)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if vol != 0 {
		t.Errorf("vol = %d, want 0", vol)
	}
	_ = muted
}

// --- getALSAPulseVolume edge cases ---

func TestGetALSAPulseVolume_EmptyOutput(t *testing.T) {
	cfg := AudioConfig{
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			return []byte("\n"), nil
		},
	}
	vol, muted, err := getALSAPulseVolume(cfg)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if vol != 0 {
		t.Errorf("vol = %d, want 0", vol)
	}
	_ = muted
}

// --- getALSAMicLevel empty output ---

func TestGetALSAMicLevel_EmptyOutput(t *testing.T) {
	cfg := AudioConfig{
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			return []byte("\n"), nil
		},
	}
	vol, muted, err := getALSAMicLevel(cfg)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if vol != 0 {
		t.Errorf("vol = %d, want 0", vol)
	}
	_ = muted
}

// --- error paths for getPulseAudioVolume, getPulseAudioMicLevel, getALSAPulseVolume, getALSAMicLevel ---

func TestGetPulseAudioVolume_CommandError(t *testing.T) {
	cfg := AudioConfig{
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			return nil, errors.New("pactl not found")
		},
	}
	vol, muted, err := getPulseAudioVolume(cfg)
	if err == nil {
		t.Fatal("expected error")
	}
	if vol != 0 || muted {
		t.Errorf("vol=%d muted=%v, want 0/false", vol, muted)
	}
}

func TestGetPulseAudioMicLevel_CommandError(t *testing.T) {
	cfg := AudioConfig{
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			return nil, errors.New("pactl not found")
		},
	}
	vol, muted, err := getPulseAudioMicLevel(cfg)
	if err == nil {
		t.Fatal("expected error")
	}
	if vol != 0 || muted {
		t.Errorf("vol=%d muted=%v, want 0/false", vol, muted)
	}
}

func TestGetALSAPulseVolume_CommandError(t *testing.T) {
	cfg := AudioConfig{
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			return nil, errors.New("amixer not found")
		},
	}
	vol, muted, err := getALSAPulseVolume(cfg)
	if err == nil {
		t.Fatal("expected error")
	}
	if vol != 0 || muted {
		t.Errorf("vol=%d muted=%v, want 0/false", vol, muted)
	}
}

func TestGetALSAMicLevel_CommandError(t *testing.T) {
	cfg := AudioConfig{
		CommandOutFn: func(cmd string, args ...string) ([]byte, error) {
			return nil, errors.New("amixer not found")
		},
	}
	vol, muted, err := getALSAMicLevel(cfg)
	if err == nil {
		t.Fatal("expected error")
	}
	if vol != 0 || muted {
		t.Errorf("vol=%d muted=%v, want 0/false", vol, muted)
	}
}

// --- GetAudioVolume and GetMicLevel with injected DetectBackendFn hitting default case ---

func TestGetAudioVolume_UnknownBackendDefault(t *testing.T) {
	t.Cleanup(resetAudioBackendCache)
	t.Cleanup(func() { SetAudioConfig(AudioConfig{}) })

	SetAudioConfig(AudioConfig{
		DetectBackendFn: func(cfg AudioConfig) string {
			return "unknown-backend"
		},
	})

	_, _, err := GetAudioVolume()
	if !errors.Is(err, ErrNoAudioBackend) {
		t.Errorf("expected ErrNoAudioBackend, got %v", err)
	}
}

func TestGetMicLevel_UnknownBackendDefault(t *testing.T) {
	t.Cleanup(resetAudioBackendCache)
	t.Cleanup(func() { SetAudioConfig(AudioConfig{}) })

	SetAudioConfig(AudioConfig{
		DetectBackendFn: func(cfg AudioConfig) string {
			return "unknown-backend"
		},
	})

	_, _, err := GetMicLevel()
	if !errors.Is(err, ErrNoAudioBackend) {
		t.Errorf("expected ErrNoAudioBackend, got %v", err)
	}
}

// --- DetectAudioBackend via injected DetectBackendFn ---

func TestDetectAudioBackend_InjectedFn(t *testing.T) {
	t.Cleanup(resetAudioBackendCache)
	t.Cleanup(func() { SetAudioConfig(AudioConfig{}) })

	SetAudioConfig(AudioConfig{
		DetectBackendFn: func(cfg AudioConfig) string {
			return AudioBackendALSA
		},
	})

	ab := defaultAudioBackend()
	backend := ab.DetectAudioBackend()
	if backend != AudioBackendALSA {
		t.Errorf("expected alsa, got %q", backend)
	}
}
