package shared

import (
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
	t.Cleanup(func() {
		SetAudioConfig(AudioConfig{
			HasCommandFn:  hasCommand,
			CommandRunsFn: commandRuns,
		})
	})

	first := DetectAudioBackend()
	second := DetectAudioBackend()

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
	_ = DetectAudioBackend()
	if got := atomic.LoadInt32(&hasCommandCalls); got != hasBefore {
		t.Fatalf("expected no additional hasCommand probes after cache, got %d -> %d", hasBefore, got)
	}
	if got := atomic.LoadInt32(&commandRunsCalls); got != runsBefore {
		t.Fatalf("expected no additional commandRuns probes after cache, got %d -> %d", runsBefore, got)
	}
}
