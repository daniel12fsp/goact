package bar

import (
	"errors"
	"testing"
	"time"

	"toolkit/testkit"
)

var errTest = errors.New("test error")

// ──────────────────────────────────────────────
// Config tests
// ──────────────────────────────────────────────

func TestDefaultConfigIntervals(t *testing.T) {
	t.Parallel()
	cfg := DefaultConfig()

	if cfg.CPUPollInterval != DefaultCPUPollInterval {
		t.Errorf("CPUPollInterval: want %v, got %v", DefaultCPUPollInterval, cfg.CPUPollInterval)
	}
	if cfg.VolumePollInterval != DefaultVolumePollInterval {
		t.Errorf("VolumePollInterval: want %v, got %v", DefaultVolumePollInterval, cfg.VolumePollInterval)
	}
	if cfg.ClockTickInterval != DefaultClockTickInterval {
		t.Errorf("ClockTickInterval: want %v, got %v", DefaultClockTickInterval, cfg.ClockTickInterval)
	}
	if cfg.Padding != DefaultPadding {
		t.Errorf("Padding: want %d, got %d", DefaultPadding, cfg.Padding)
	}
}

// ──────────────────────────────────────────────
// Fake CPU service tests
// ──────────────────────────────────────────────

func TestFakeCPUServiceNormal(t *testing.T) {
	t.Parallel()
	f := NewFakeCPUService()

	f.SetCPU(42.5)
	usage, err := f.CPU()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if usage != 42.5 {
		t.Errorf("CPU: want 42.5, got %v", usage)
	}
}

func TestFakeCPUServiceError(t *testing.T) {
	t.Parallel()
	f := NewFakeCPUService()

	f.SetError(errTest)
	_, err := f.CPU()
	if !errors.Is(err, errTest) {
		t.Errorf("CPU error: want %v, got %v", errTest, err)
	}
}

func TestFakeCPUServicePushSequence(t *testing.T) {
	t.Parallel()
	f := NewFakeCPUService()

	f.PushCPU(10.0, nil)
	f.PushCPU(20.0, errTest)
	f.PushCPU(30.0, nil)

	// First call returns first pushed result.
	u1, err1 := f.CPU()
	if u1 != 10.0 || err1 != nil {
		t.Errorf("first push: want (10, nil), got (%v, %v)", u1, err1)
	}

	// Second call returns second pushed result.
	u2, err2 := f.CPU()
	if u2 != 20.0 || !errors.Is(err2, errTest) {
		t.Errorf("second push: want (20, errTest), got (%v, %v)", u2, err2)
	}

	// Third call returns third pushed result.
	u3, err3 := f.CPU()
	if u3 != 30.0 || err3 != nil {
		t.Errorf("third push: want (30, nil), got (%v, %v)", u3, err3)
	}
}

func TestFakeCPUServiceReset(t *testing.T) {
	t.Parallel()
	f := NewFakeCPUService()

	f.SetCPU(99.9)
	f.PushCPU(1.0, nil)
	f.Reset()

	usage, err := f.CPU()
	if err != nil {
		t.Fatalf("unexpected error after reset: %v", err)
	}
	if usage != 0 {
		t.Errorf("CPU after reset: want 0, got %v", usage)
	}
}

// ──────────────────────────────────────────────
// Fake volume service tests
// ──────────────────────────────────────────────

func TestFakeVolumeServiceNormal(t *testing.T) {
	t.Parallel()
	f := NewFakeVolumeService()

	f.SetVolume(75.0)
	f.SetMuted(false)

	level, muted, err := f.Volume()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if level != 75.0 {
		t.Errorf("Volume: want 75, got %v", level)
	}
	if muted {
		t.Error("expected unmuted")
	}
}

func TestFakeVolumeServiceError(t *testing.T) {
	t.Parallel()
	f := NewFakeVolumeService()

	f.SetError(errTest)
	_, _, err := f.Volume()
	if !errors.Is(err, errTest) {
		t.Errorf("Volume error: want %v, got %v", errTest, err)
	}
}

func TestFakeVolumeServiceMuted(t *testing.T) {
	t.Parallel()
	f := NewFakeVolumeService()

	f.SetVolume(0.0)
	f.SetMuted(true)

	_, muted, err := f.Volume()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !muted {
		t.Error("expected muted")
	}
}

func TestFakeVolumeServicePushSequence(t *testing.T) {
	t.Parallel()
	f := NewFakeVolumeService()

	f.PushVolume(50.0, false, nil)
	f.PushVolume(0.0, true, errTest)

	// First call.
	l1, m1, e1 := f.Volume()
	if l1 != 50.0 || m1 || e1 != nil {
		t.Errorf("first push: want (50, false, nil), got (%v, %v, %v)", l1, m1, e1)
	}

	// Second call.
	l2, m2, e2 := f.Volume()
	if l2 != 0.0 || !m2 || !errors.Is(e2, errTest) {
		t.Errorf("second push: want (0, true, errTest), got (%v, %v, %v)", l2, m2, e2)
	}
}

func TestFakeVolumeServiceReset(t *testing.T) {
	t.Parallel()
	f := NewFakeVolumeService()

	f.SetVolume(100.0)
	f.SetMuted(true)
	f.SetError(errTest)
	f.Reset()

	level, muted, err := f.Volume()
	if err != nil {
		t.Fatalf("unexpected error after reset: %v", err)
	}
	if level != 0 {
		t.Errorf("Volume after reset: want 0, got %v", level)
	}
	if muted {
		t.Error("expected unmuted after reset")
	}
}

// ──────────────────────────────────────────────
// Fake clock service tests
// ──────────────────────────────────────────────

func TestFakeClockServiceFormattedNow(t *testing.T) {
	t.Parallel()
	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 15, 4, 5, 0, time.UTC))
	svc := NewFakeClockService(clk, time.Kitchen)

	now := svc.Now()
	// time.Kitchen format: "3:04PM" (no leading zero on hour, no seconds)
	if now != "3:04PM" {
		t.Errorf("Now: want %q, got %q", "3:04PM", now)
	}
}

func TestFakeClockServiceDefaultLayout(t *testing.T) {
	t.Parallel()
	clk := testkit.NewClockAt(time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC))
	svc := NewFakeClockService(clk, "")

	now := svc.Now()
	if now != "8:00AM" {
		t.Errorf("Now with default layout: want %q, got %q", "8:00AM", now)
	}
}

func TestFakeClockServiceCustomLayout(t *testing.T) {
	t.Parallel()
	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 15, 4, 5, 0, time.UTC))
	svc := NewFakeClockService(clk, "15:04:05")

	now := svc.Now()
	if now != "15:04:05" {
		t.Errorf("Now with custom layout: want %q, got %q", "15:04:05", now)
	}
}

func TestFakeClockServiceAdvancingTime(t *testing.T) {
	t.Parallel()
	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 12, 0, 0, 0, time.UTC))
	svc := NewFakeClockService(clk, time.RFC3339)

	first := svc.Now()
	if first != "2026-05-26T12:00:00Z" {
		t.Errorf("first Now: want %q, got %q", "2026-05-26T12:00:00Z", first)
	}

	clk.Advance(1 * time.Hour)
	second := svc.Now()
	if second != "2026-05-26T13:00:00Z" {
		t.Errorf("second Now after advance: want %q, got %q", "2026-05-26T13:00:00Z", second)
	}
}

// ──────────────────────────────────────────────
// Snapshot tests
// ──────────────────────────────────────────────

func TestCPUSnapshot(t *testing.T) {
	t.Parallel()
	snap := CPUSnapshot{Usage: 42.0, Error: nil}
	if snap.Usage != 42.0 {
		t.Errorf("Usage: want 42.0, got %v", snap.Usage)
	}
	if snap.Error != nil {
		t.Errorf("Error: want nil, got %v", snap.Error)
	}
}

func TestVolumeSnapshot(t *testing.T) {
	t.Parallel()
	snap := VolumeSnapshot{Level: 80.0, Muted: true, Error: errTest}
	if snap.Level != 80.0 {
		t.Errorf("Level: want 80.0, got %v", snap.Level)
	}
	if !snap.Muted {
		t.Error("expected Muted=true")
	}
	if !errors.Is(snap.Error, errTest) {
		t.Errorf("Error: want %v, got %v", errTest, snap.Error)
	}
}

func TestClockSnapshot(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 5, 26, 10, 30, 0, 0, time.UTC)
	snap := ClockSnapshot{Time: "10:30AM", Now: now}
	if snap.Time != "10:30AM" {
		t.Errorf("Time: want %q, got %q", "10:30AM", snap.Time)
	}
	if !snap.Now.Equal(now) {
		t.Errorf("Now: want %v, got %v", now, snap.Now)
	}
}
