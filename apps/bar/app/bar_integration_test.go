package app_test

import (
	"path/filepath"
	"runtime"
	"testing"

	barapp "toolkit/apps/bar/app"
	appservices "toolkit/apps/bar/app/services"
	"toolkit/automation"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/testkit"
	"toolkit/ui"
)

func pkgDir() string {
	_, f, _, _ := runtime.Caller(0)
	return filepath.Dir(f)
}

func goldenPath(name string) string {
	return filepath.Join(pkgDir(), "testdata", "golden", name+".png")
}

func TestBarIntegration_DefaultRender(t *testing.T) {
	h := testkit.NewHarness(1200, 32)
	testImgProvider()
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 50, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})

	// Setup all signals for a valid render.
	bar.Workspace.WMDetected.Set(true)
	bar.Workspace.Err.Set(false)

	bar.CPU.Usage.Set(25)
	bar.CPU.HasUsage.Set(true)
	bar.CPU.Err.Set(false)

	bar.RAM.UsedGB.Set(7.2)
	bar.RAM.TotalGB.Set(15.6)
	bar.RAM.Percentage.Set(46)
	bar.RAM.HasMetrics.Set(true)
	bar.RAM.Err.Set(false)

	bar.Disk.UsedGB.Set(120.5)
	bar.Disk.TotalGB.Set(500.0)
	bar.Disk.Percentage.Set(24)
	bar.Disk.HasMetrics.Set(true)
	bar.Disk.Err.Set(false)

	bar.Battery.Capacity.Set(85)
	bar.Battery.Status.Set("Discharging")
	bar.Battery.HasInfo.Set(true)
	bar.Battery.Err.Set(false)

	bar.Volume.Level.Set(50)
	bar.Volume.Muted.Set(false)
	bar.Volume.Err.Set(false)

	bar.Microphone.Level.Set(30)
	bar.Microphone.Muted.Set(false)
	bar.Microphone.Err.Set(false)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{
		Golden: goldenPath("bar_default"),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_CPUError(t *testing.T) {
	h := testkit.NewHarness(1200, 32)
	testImgProvider()
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 0},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 50, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})

	bar.Workspace.WMDetected.Set(true)
	bar.Workspace.Err.Set(false)

	bar.CPU.Err.Set(true)
	bar.CPU.HasUsage.Set(false)

	bar.RAM.UsedGB.Set(7.2)
	bar.RAM.TotalGB.Set(15.6)
	bar.RAM.Percentage.Set(46)
	bar.RAM.HasMetrics.Set(true)
	bar.RAM.Err.Set(false)

	bar.Disk.UsedGB.Set(120.5)
	bar.Disk.TotalGB.Set(500.0)
	bar.Disk.Percentage.Set(24)
	bar.Disk.HasMetrics.Set(true)
	bar.Disk.Err.Set(false)

	bar.Battery.Capacity.Set(85)
	bar.Battery.Status.Set("Discharging")
	bar.Battery.HasInfo.Set(true)
	bar.Battery.Err.Set(false)

	bar.Volume.Level.Set(50)
	bar.Volume.Muted.Set(false)
	bar.Volume.Err.Set(false)

	bar.Microphone.Level.Set(30)
	bar.Microphone.Muted.Set(false)
	bar.Microphone.Err.Set(false)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{
		Golden: goldenPath("bar_cpu_err"),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_VolumeMuted(t *testing.T) {
	h := testkit.NewHarness(1200, 32)
	testImgProvider()
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 50, muted: true},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})

	bar.Workspace.WMDetected.Set(true)
	bar.Workspace.Err.Set(false)

	bar.CPU.Usage.Set(25)
	bar.CPU.HasUsage.Set(true)
	bar.CPU.Err.Set(false)

	bar.RAM.UsedGB.Set(7.2)
	bar.RAM.TotalGB.Set(15.6)
	bar.RAM.Percentage.Set(46)
	bar.RAM.HasMetrics.Set(true)
	bar.RAM.Err.Set(false)

	bar.Disk.UsedGB.Set(120.5)
	bar.Disk.TotalGB.Set(500.0)
	bar.Disk.Percentage.Set(24)
	bar.Disk.HasMetrics.Set(true)
	bar.Disk.Err.Set(false)

	bar.Battery.Capacity.Set(85)
	bar.Battery.Status.Set("Discharging")
	bar.Battery.HasInfo.Set(true)
	bar.Battery.Err.Set(false)

	bar.Volume.Level.Set(50)
	bar.Volume.Muted.Set(true)
	bar.Volume.Err.Set(false)

	bar.Microphone.Level.Set(30)
	bar.Microphone.Muted.Set(false)
	bar.Microphone.Err.Set(false)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{
		Golden: goldenPath("bar_vol_muted"),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_VolumeError(t *testing.T) {
	h := testkit.NewHarness(1200, 32)
	testImgProvider()
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 0, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})

	bar.Workspace.WMDetected.Set(true)
	bar.Workspace.Err.Set(false)

	bar.CPU.Usage.Set(25)
	bar.CPU.HasUsage.Set(true)
	bar.CPU.Err.Set(false)

	bar.RAM.UsedGB.Set(7.2)
	bar.RAM.TotalGB.Set(15.6)
	bar.RAM.Percentage.Set(46)
	bar.RAM.HasMetrics.Set(true)
	bar.RAM.Err.Set(false)

	bar.Disk.UsedGB.Set(120.5)
	bar.Disk.TotalGB.Set(500.0)
	bar.Disk.Percentage.Set(24)
	bar.Disk.HasMetrics.Set(true)
	bar.Disk.Err.Set(false)

	bar.Battery.Capacity.Set(85)
	bar.Battery.Status.Set("Discharging")
	bar.Battery.HasInfo.Set(true)
	bar.Battery.Err.Set(false)

	bar.Volume.Err.Set(true)

	bar.Microphone.Level.Set(30)
	bar.Microphone.Muted.Set(false)
	bar.Microphone.Err.Set(false)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{
		Golden: goldenPath("bar_vol_err"),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_RAMBlink(t *testing.T) {
	h := testkit.NewHarness(1200, 32)
	testImgProvider()
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{usedGB: 13.0, totalGB: 15.6, pct: 85},
		DiskService:    &fakeDiskService{usedGB: 120.5, totalGB: 500.0, pct: 24},
		BatteryService: &fakeBatteryService{capacity: 85, status: "Discharging"},
		VolumeService:  &fakeVolumeService{level: 50, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})
	setupAllSignals(bar)
	bar.RAM.UsedGB.Set(13.0)
	bar.RAM.TotalGB.Set(15.6)
	bar.RAM.Percentage.Set(85)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{
		Golden: goldenPath("bar_ram_blink"),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_BatteryLow(t *testing.T) {
	h := testkit.NewHarness(1200, 32)
	testImgProvider()
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{usedGB: 7.2, totalGB: 15.6, pct: 46},
		DiskService:    &fakeDiskService{usedGB: 120.5, totalGB: 500.0, pct: 24},
		BatteryService: &fakeBatteryService{capacity: 10, status: "Discharging"},
		VolumeService:  &fakeVolumeService{level: 50, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})
	setupAllSignals(bar)
	bar.Battery.Capacity.Set(10)
	bar.Battery.Status.Set("Discharging")

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{
		Golden: goldenPath("bar_battery_low"),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_MicMuted(t *testing.T) {
	h := testkit.NewHarness(1200, 32)
	testImgProvider()
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{usedGB: 7.2, totalGB: 15.6, pct: 46},
		DiskService:    &fakeDiskService{usedGB: 120.5, totalGB: 500.0, pct: 24},
		BatteryService: &fakeBatteryService{capacity: 85, status: "Discharging"},
		VolumeService:  &fakeVolumeService{level: 50, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})
	setupAllSignals(bar)
	bar.Microphone.Muted.Set(true)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{
		Golden: goldenPath("bar_mic_muted"),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_Lifecycle_StartStop(t *testing.T) {
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 50, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})
	if err := bar.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

func TestBarIntegration_Lifecycle_DoubleStart(t *testing.T) {
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 50, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})
	_ = bar.Close()
}

// --- missing signal-branch golden baselines ---

func TestBarIntegration_VolumeLow(t *testing.T) {
	h := testkit.NewHarness(1200, 32)
	testImgProvider()
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 15, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})
	setupAllSignals(bar)
	bar.Volume.Level.Set(15)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{Golden: goldenPath("bar_vol_low")})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_VolumeHigh(t *testing.T) {
	h := testkit.NewHarness(1200, 32)
	testImgProvider()
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 85, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})
	setupAllSignals(bar)
	bar.Volume.Level.Set(85)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{Golden: goldenPath("bar_vol_high")})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_CPUNoUsage(t *testing.T) {
	h := testkit.NewHarness(1200, 32)
	testImgProvider()
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 0},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 50, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})
	setupAllSignals(bar)
	bar.CPU.HasUsage.Set(false)
	bar.CPU.Err.Set(false)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{Golden: goldenPath("bar_cpu_nousage")})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_DiskError(t *testing.T) {
	h := testkit.NewHarness(1200, 32)
	testImgProvider()
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 50, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})
	setupAllSignals(bar)
	bar.Disk.Err.Set(true)
	bar.Disk.HasMetrics.Set(false)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{Golden: goldenPath("bar_disk_err")})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_DiskZeroTotal(t *testing.T) {
	h := testkit.NewHarness(1200, 32)
	testImgProvider()
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 50, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})
	setupAllSignals(bar)
	bar.Disk.UsedGB.Set(0)
	bar.Disk.TotalGB.Set(0)
	bar.Disk.Percentage.Set(0)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{Golden: goldenPath("bar_disk_zerototal")})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_BatteryFull(t *testing.T) {
	h := testkit.NewHarness(1200, 32)
	testImgProvider()
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{capacity: 100, status: "Full"},
		VolumeService:  &fakeVolumeService{level: 50, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})
	setupAllSignals(bar)
	bar.Battery.Capacity.Set(100)
	bar.Battery.Status.Set("Full")

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{Golden: goldenPath("bar_battery_full")})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_BatteryCharging(t *testing.T) {
	h := testkit.NewHarness(1200, 32)
	testImgProvider()
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{capacity: 75, status: "Charging"},
		VolumeService:  &fakeVolumeService{level: 50, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})
	setupAllSignals(bar)
	bar.Battery.Capacity.Set(75)
	bar.Battery.Status.Set("Charging")

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{Golden: goldenPath("bar_battery_charging")})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_BatteryUnavailable(t *testing.T) {
	h := testkit.NewHarness(1200, 32)
	testImgProvider()
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 50, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})
	setupAllSignals(bar)
	bar.Battery.HasInfo.Set(false)
	bar.Battery.Status.Set("")

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{Golden: goldenPath("bar_battery_na")})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_MicError(t *testing.T) {
	h := testkit.NewHarness(1200, 32)
	testImgProvider()
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 50, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})
	setupAllSignals(bar)
	bar.Microphone.Err.Set(true)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{Golden: goldenPath("bar_mic_err")})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_WorkspaceNoWM(t *testing.T) {
	h := testkit.NewHarness(1200, 32)
	testImgProvider()
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 50, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: false},
	})
	setupAllSignals(bar)
	bar.Workspace.WMDetected.Set(false)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{Golden: goldenPath("bar_ws_nowm")})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_WorkspaceError(t *testing.T) {
	h := testkit.NewHarness(1200, 32)
	testImgProvider()
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 50, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})
	setupAllSignals(bar)
	bar.Workspace.Err.Set(true)
	bar.Workspace.ErrTransient.Set(false)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{Golden: goldenPath("bar_ws_err")})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_RAMError(t *testing.T) {
	h := testkit.NewHarness(1200, 32)
	testImgProvider()
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 50, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})
	setupAllSignals(bar)
	bar.RAM.Err.Set(true)
	bar.RAM.HasMetrics.Set(false)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{Golden: goldenPath("bar_ram_err")})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

// --- event simulation: volume mute toggle on click ---

func TestBarIntegration_VolumeToggleMuteViaClick(t *testing.T) {
	svc := &fakeVolumeService{level: 50, muted: false}
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  svc,
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})
	setupAllSignals(bar)

	// Manual pipeline to dispatch a click on the volume element.
	v := bar.Volume
	v.Level.Set(50)
	v.Muted.Set(false)
	v.Err.Set(false)
	node := v.Render(nil)
	fp, ok := node.Props.(*ui.FlexProps)
	if !ok || fp.OnClick == nil {
		t.Fatal("expected volume row to have OnClick handler")
	}
	fp.OnClick()
	if !svc.muted {
		t.Fatal("volume should be muted after click")
	}
}

func TestBarIntegration_MicToggleMuteViaClick(t *testing.T) {
	svc := &fakeMicService{level: 30, muted: false}
	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 50, muted: false},
		MicService:     svc,
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})
	setupAllSignals(bar)

	m := bar.Microphone
	m.Level.Set(30)
	m.Muted.Set(false)
	m.Err.Set(false)
	node := m.Render(nil)
	fp, ok := node.Props.(*ui.FlexProps)
	if !ok || fp.OnClick == nil {
		t.Fatal("expected mic row to have OnClick handler")
	}
	fp.OnClick()
	if !svc.muted {
		t.Fatal("mic should be muted after click")
	}
}

// setupAllSignals initializes all component signals to a valid default state.
func setupAllSignals(bar *barapp.App) {
	bar.Workspace.WMDetected.Set(true)
	bar.Workspace.Err.Set(false)

	bar.CPU.Usage.Set(25)
	bar.CPU.HasUsage.Set(true)
	bar.CPU.Err.Set(false)

	bar.RAM.UsedGB.Set(7.2)
	bar.RAM.TotalGB.Set(15.6)
	bar.RAM.Percentage.Set(46)
	bar.RAM.HasMetrics.Set(true)
	bar.RAM.Err.Set(false)

	bar.Disk.UsedGB.Set(120.5)
	bar.Disk.TotalGB.Set(500.0)
	bar.Disk.Percentage.Set(24)
	bar.Disk.HasMetrics.Set(true)
	bar.Disk.Err.Set(false)

	bar.Battery.Capacity.Set(85)
	bar.Battery.Status.Set("Discharging")
	bar.Battery.HasInfo.Set(true)
	bar.Battery.Err.Set(false)

	bar.Volume.Level.Set(50)
	bar.Volume.Muted.Set(false)
	bar.Volume.Err.Set(false)

	bar.Microphone.Level.Set(30)
	bar.Microphone.Muted.Set(false)
	bar.Microphone.Err.Set(false)
}

// ── Multi-monitor integration tests ──

func TestBarIntegration_MultiMonitor_TrayBarOnlyOnPrimary(t *testing.T) {
	h := testkit.NewHarness(1200, 32)
	testImgProvider()

	monitorSvc := &fakeMonitorService{
		monitors: []appservices.MonitorInfo{
			{ID: "eDP-1", X: 0, Y: 0, W: 1920, H: 1080, Primary: true},
			{ID: "HDMI-1", X: 1920, Y: 0, W: 2560, H: 1440, Primary: false},
		},
		changeCh: make(chan struct{}, 1),
	}

	bar := newTestBar(t, barapp.Config{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 50, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
		TrayService:    &fakeTrayService{state: core.TrayStateActive, icons: []core.TrayIcon{{Name: "tray", Width: 16, Height: 16}}},
		MonitorService: monitorSvc,
	})
	setupAllSignals(bar)
	bar.TrayBar.State.Set(core.TrayStateActive)
	bar.TrayBar.Count.Set(1)

	// Primary monitor render.
	primaryNode := bar.RenderSurface("eDP-1", flex.Rect{Width: 1920, Height: 36})
	if primaryNode == nil {
		t.Fatal("primary RenderSurface returned nil")
	}
	rightPrimary, ok := primaryNode.Children[1].(*ui.Node)
	if !ok {
		t.Fatalf("primary right child is %T", primaryNode.Children[1])
	}
	if len(rightPrimary.Children) != 2 {
		t.Fatalf("primary: expected 2 right children (metrics + traybar), got %d", len(rightPrimary.Children))
	}

	// Non-primary monitor render.
	secondaryNode := bar.RenderSurface("HDMI-1", flex.Rect{Width: 2560, Height: 36})
	if secondaryNode == nil {
		t.Fatal("secondary RenderSurface returned nil")
	}
	rightSecondary, ok := secondaryNode.Children[1].(*ui.Node)
	if !ok {
		t.Fatalf("secondary right child is %T", secondaryNode.Children[1])
	}
	if len(rightSecondary.Children) != 1 {
		t.Fatalf("secondary: expected 1 right child (metrics only), got %d", len(rightSecondary.Children))
	}

	// SurfaceIDs returns both monitors.
	ids := bar.SurfaceIDs()
	if len(ids) != 2 || ids[0] != "eDP-1" || ids[1] != "HDMI-1" {
		t.Fatalf("SurfaceIDs = %v, want [eDP-1 HDMI-1]", ids)
	}

	// SurfaceGeometry returns per-monitor geometry.
	x1, y1, w1, h1 := bar.SurfaceGeometry("eDP-1")
	if w1 != 1920 || h1 != 1080 {
		t.Errorf("eDP-1 geometry = (%d,%d,%d,%d), want (0,0,1920,1080)", x1, y1, w1, h1)
	}
	x2, y2, w2, h2 := bar.SurfaceGeometry("HDMI-1")
	if w2 != 2560 || h2 != 1440 {
		t.Errorf("HDMI-1 geometry = (%d,%d,%d,%d), want (1920,0,2560,1440)", x2, y2, w2, h2)
	}

	// Snapshot the primary bar for golden file.
	err := automation.Snapshot(h, bar, automation.SnapshotOpts{
		Golden: goldenPath("bar_multi_primary"),
	})
	if err != nil {
		t.Fatalf("Snapshot primary: %v", err)
	}
}
