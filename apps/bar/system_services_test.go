package main

import (
	"errors"
	"testing"
)

func TestParseCPUStat(t *testing.T) {
	t.Parallel()
	s, err := parseCPUStat([]byte("cpu  100 10 40 850 20 5 3 2 0 0\ncpu0 1 2 3 4\n"))
	if err != nil {
		t.Fatalf("parseCPUStat returned error: %v", err)
	}
	if s.idle != 870 {
		t.Errorf("idle = %d, want 870", s.idle)
	}
	if s.total != 1030 {
		t.Errorf("total = %d, want 1030", s.total)
	}
}

func TestCPUUsageDelta(t *testing.T) {
	t.Parallel()
	got := cpuUsage(cpuSample{idle: 900, total: 1000}, cpuSample{idle: 950, total: 1100})
	if got != 50 {
		t.Errorf("cpuUsage = %v, want 50", got)
	}
}

func TestSysCPUServiceKeepsPreviousSample(t *testing.T) {
	t.Parallel()
	samples := []cpuSample{{idle: 900, total: 1000}, {idle: 950, total: 1100}}
	next := 0
	svc := &sysCPUService{read: func() (cpuSample, error) {
		s := samples[next]
		next++
		return s, nil
	}}
	if got, err := svc.CPU(); err != nil || got != 10 {
		t.Fatalf("first CPU() = (%v, %v), want (10, nil)", got, err)
	}
	if got, err := svc.CPU(); err != nil || got != 50 {
		t.Fatalf("second CPU() = (%v, %v), want (50, nil)", got, err)
	}
}

func TestParseWPCTLVolume(t *testing.T) {
	t.Parallel()
	level, muted, err := parseWPCTLVolume([]byte("Volume: 0.47 [MUTED]\n"))
	if err != nil {
		t.Fatalf("parseWPCTLVolume returned error: %v", err)
	}
	if level != 47 || !muted {
		t.Errorf("parseWPCTLVolume = (%v, %v), want (47, true)", level, muted)
	}
}

func TestParsePactlVolumeAndMute(t *testing.T) {
	t.Parallel()
	level, err := parsePactlVolume([]byte("Volume: front-left: 32768 / 50% / -18.06 dB, front-right: 32768 / 50% / -18.06 dB\n"))
	if err != nil {
		t.Fatalf("parsePactlVolume returned error: %v", err)
	}
	if level != 50 {
		t.Errorf("level = %v, want 50", level)
	}
	muted, err := parsePactlMute([]byte("Mute: no\n"))
	if err != nil {
		t.Fatalf("parsePactlMute returned error: %v", err)
	}
	if muted {
		t.Error("muted = true, want false")
	}
}

func TestSysVolumeServiceFallsBackToPactl(t *testing.T) {
	t.Parallel()
	svc := &sysVolumeService{run: func(name string, args ...string) ([]byte, error) {
		switch name + " " + args[0] {
		case "wpctl get-volume":
			return nil, errors.New("missing wpctl")
		case "pactl get-sink-volume":
			return []byte("Volume: front-left: 65536 / 100% / 0.00 dB\n"), nil
		case "pactl get-sink-mute":
			return []byte("Mute: yes\n"), nil
		default:
			return nil, errors.New("unexpected command")
		}
	}}
	level, muted, err := svc.Volume()
	if err != nil {
		t.Fatalf("Volume returned error: %v", err)
	}
	if level != 100 || !muted {
		t.Errorf("Volume = (%v, %v), want (100, true)", level, muted)
	}
}

func TestParseMeminfo(t *testing.T) {
	t.Parallel()
	data := []byte("MemTotal:       16384000 kB\nMemFree:         2048000 kB\nMemAvailable:    8192000 kB\nBuffers:         1024000 kB\nCached:          4096000 kB\n")
	used, total, pct, err := parseMeminfo(data)
	if err != nil {
		t.Fatalf("parseMeminfo returned error: %v", err)
	}
	totalGB := float64(16384000) / (1024 * 1024)
	usedGB := float64(16384000-8192000) / (1024 * 1024)
	wantPct := int(float64(16384000-8192000) * 100 / float64(16384000))
	if total != totalGB {
		t.Errorf("total = %f, want %f", total, totalGB)
	}
	if used != usedGB {
		t.Errorf("used = %f, want %f", used, usedGB)
	}
	if pct != wantPct {
		t.Errorf("pct = %d, want %d", pct, wantPct)
	}
}

func TestParseMeminfoFallback(t *testing.T) {
	t.Parallel()
	// No MemAvailable — estimates from Free + Buffers + Cached.
	data := []byte("MemTotal: 16384000 kB\nMemFree: 2048000 kB\nBuffers: 1024000 kB\nCached: 4096000 kB\n")
	_, total, _, err := parseMeminfo(data)
	if err != nil {
		t.Fatalf("parseMeminfo returned error: %v", err)
	}
	if total != float64(16384000)/(1024*1024) {
		t.Errorf("total mismatch")
	}
}

func TestParseDisk(t *testing.T) {
	t.Parallel()
	out := []byte("Filesystem     1B-blocks      Used Available Use% Mounted on\n/dev/sda1     536870912000 128849018880 408021893120  25% /\n")
	used, total, pct, err := parseDisk(out, "/")
	if err != nil {
		t.Fatalf("parseDisk returned error: %v", err)
	}
	if total != 500.0 {
		t.Errorf("total = %f, want 500.0", total)
	}
	if used != 120.0 {
		t.Errorf("used = %f, want 120.0", used)
	}
	if pct != 24 {
		t.Errorf("pct = %d, want 24", pct)
	}
}

func TestSysMicServiceFallbackToPactl(t *testing.T) {
	t.Parallel()
	svc := &sysMicService{run: func(name string, args ...string) ([]byte, error) {
		switch name + " " + args[0] {
		case "wpctl get-volume":
			return nil, errors.New("missing wpctl")
		case "pactl get-source-volume":
			return []byte("Volume: front-left: 65536 / 100% / 0.00 dB\n"), nil
		case "pactl get-source-mute":
			return []byte("Mute: no\n"), nil
		default:
			return nil, errors.New("unexpected command")
		}
	}}
	level, muted, err := svc.Mic()
	if err != nil {
		t.Fatalf("Mic returned error: %v", err)
	}
	if level != 100 || muted {
		t.Errorf("Mic = (%v, %v), want (100, false)", level, muted)
	}
}

func TestParseWPCTLVolume_Unmuted(t *testing.T) {
	t.Parallel()
	level, muted, err := parseWPCTLVolume([]byte("Volume: 0.80\n"))
	if err != nil {
		t.Fatalf("parseWPCTLVolume returned error: %v", err)
	}
	if level != 80 || muted {
		t.Errorf("parseWPCTLVolume = (%v, %v), want (80, false)", level, muted)
	}
}

func TestClampPercent(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in, want float64
	}{
		{0, 0}, {50, 50}, {100, 100}, {-5, 0}, {150, 100},
	}
	for _, tc := range tests {
		got := clampPercent(tc.in)
		if got != tc.want {
			t.Errorf("clampPercent(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
