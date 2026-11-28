package shared

import (
	"errors"
	"testing"
)

func TestPulseMuteReadWithNonzeroVolume(t *testing.T) {
	for _, target := range []string{"sink", "source"} {
		for _, mute := range []string{"yes", "no", "error"} {
			t.Run(target+"/"+mute, func(t *testing.T) { checkPulseMute(t, target, mute) })
		}
	}
}

func checkPulseMute(t *testing.T, target, mute string) {
	t.Helper()
	calls := 0
	failure := errors.New("mute unavailable")
	cfg := AudioConfig{CommandOutFn: func(_ string, args ...string) ([]byte, error) {
		calls++
		if args[0] == "get-"+target+"-volume" {
			return []byte("Volume: front-left: 32768 / 50% / -20.00 dB"), nil
		}
		if args[0] != "get-"+target+"-mute" {
			t.Fatalf("unexpected query: %v", args)
		}
		if mute == "error" {
			return nil, failure
		}
		return []byte("Mute: " + mute), nil
	}}
	read := getPulseAudioVolume
	if target == "source" {
		read = getPulseAudioMicLevel
	}
	vol, muted, err := read(cfg)
	if calls != 2 || vol != 50 || muted != (mute == "yes") {
		t.Fatalf("calls=%d volume=%d muted=%v", calls, vol, muted)
	}
	if (err != nil) != (mute == "error") {
		t.Fatalf("unexpected error: %v", err)
	}
}
