package app_test

import (
	"path/filepath"
	"runtime"
	"testing"

	barapp "toolkit/apps/bar/app"
	"toolkit/automation"
	"toolkit/testkit"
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
	bar := barapp.NewBar(barapp.BarConfig{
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
	bar.Workspace().Signals().WMDetected.Set(true)
	bar.Workspace().Signals().Err.Set(false)

	bar.CPU().Signals().Usage.Set(25)
	bar.CPU().Signals().HasUsage.Set(true)
	bar.CPU().Signals().Err.Set(false)

	bar.RAM().Signals().UsedGB.Set(7.2)
	bar.RAM().Signals().TotalGB.Set(15.6)
	bar.RAM().Signals().Percentage.Set(46)
	bar.RAM().Signals().HasMetrics.Set(true)
	bar.RAM().Signals().Err.Set(false)

	bar.Disk().Signals().UsedGB.Set(120.5)
	bar.Disk().Signals().TotalGB.Set(500.0)
	bar.Disk().Signals().Percentage.Set(24)
	bar.Disk().Signals().HasMetrics.Set(true)
	bar.Disk().Signals().Err.Set(false)

	bar.Battery().Signals().Capacity.Set(85)
	bar.Battery().Signals().Status.Set("Discharging")
	bar.Battery().Signals().HasInfo.Set(true)
	bar.Battery().Signals().Err.Set(false)

	bar.Volume().Signals().Level.Set(50)
	bar.Volume().Signals().Muted.Set(false)
	bar.Volume().Signals().Err.Set(false)

	bar.Microphone().Signals().Level.Set(30)
	bar.Microphone().Signals().Muted.Set(false)
	bar.Microphone().Signals().Err.Set(false)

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
	bar := barapp.NewBar(barapp.BarConfig{
		CPUService:     &fakeCPUService{usage: 0},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 50, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})

	bar.Workspace().Signals().WMDetected.Set(true)
	bar.Workspace().Signals().Err.Set(false)

	bar.CPU().Signals().Err.Set(true)
	bar.CPU().Signals().HasUsage.Set(false)

	bar.RAM().Signals().UsedGB.Set(7.2)
	bar.RAM().Signals().TotalGB.Set(15.6)
	bar.RAM().Signals().Percentage.Set(46)
	bar.RAM().Signals().HasMetrics.Set(true)
	bar.RAM().Signals().Err.Set(false)

	bar.Disk().Signals().UsedGB.Set(120.5)
	bar.Disk().Signals().TotalGB.Set(500.0)
	bar.Disk().Signals().Percentage.Set(24)
	bar.Disk().Signals().HasMetrics.Set(true)
	bar.Disk().Signals().Err.Set(false)

	bar.Battery().Signals().Capacity.Set(85)
	bar.Battery().Signals().Status.Set("Discharging")
	bar.Battery().Signals().HasInfo.Set(true)
	bar.Battery().Signals().Err.Set(false)

	bar.Volume().Signals().Level.Set(50)
	bar.Volume().Signals().Muted.Set(false)
	bar.Volume().Signals().Err.Set(false)

	bar.Microphone().Signals().Level.Set(30)
	bar.Microphone().Signals().Muted.Set(false)
	bar.Microphone().Signals().Err.Set(false)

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
	bar := barapp.NewBar(barapp.BarConfig{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 50, muted: true},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})

	bar.Workspace().Signals().WMDetected.Set(true)
	bar.Workspace().Signals().Err.Set(false)

	bar.CPU().Signals().Usage.Set(25)
	bar.CPU().Signals().HasUsage.Set(true)
	bar.CPU().Signals().Err.Set(false)

	bar.RAM().Signals().UsedGB.Set(7.2)
	bar.RAM().Signals().TotalGB.Set(15.6)
	bar.RAM().Signals().Percentage.Set(46)
	bar.RAM().Signals().HasMetrics.Set(true)
	bar.RAM().Signals().Err.Set(false)

	bar.Disk().Signals().UsedGB.Set(120.5)
	bar.Disk().Signals().TotalGB.Set(500.0)
	bar.Disk().Signals().Percentage.Set(24)
	bar.Disk().Signals().HasMetrics.Set(true)
	bar.Disk().Signals().Err.Set(false)

	bar.Battery().Signals().Capacity.Set(85)
	bar.Battery().Signals().Status.Set("Discharging")
	bar.Battery().Signals().HasInfo.Set(true)
	bar.Battery().Signals().Err.Set(false)

	bar.Volume().Signals().Level.Set(50)
	bar.Volume().Signals().Muted.Set(true)
	bar.Volume().Signals().Err.Set(false)

	bar.Microphone().Signals().Level.Set(30)
	bar.Microphone().Signals().Muted.Set(false)
	bar.Microphone().Signals().Err.Set(false)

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
	bar := barapp.NewBar(barapp.BarConfig{
		CPUService:     &fakeCPUService{usage: 25},
		RAMService:     &fakeRAMService{},
		DiskService:    &fakeDiskService{},
		BatteryService: &fakeBatteryService{},
		VolumeService:  &fakeVolumeService{level: 0, muted: false},
		MicService:     &fakeMicService{level: 30},
		ClockService:   &fakeClockService{time: "2026-06-05 14:30:00"},
		WMService:      &fakeWMService{detected: true},
	})

	bar.Workspace().Signals().WMDetected.Set(true)
	bar.Workspace().Signals().Err.Set(false)

	bar.CPU().Signals().Usage.Set(25)
	bar.CPU().Signals().HasUsage.Set(true)
	bar.CPU().Signals().Err.Set(false)

	bar.RAM().Signals().UsedGB.Set(7.2)
	bar.RAM().Signals().TotalGB.Set(15.6)
	bar.RAM().Signals().Percentage.Set(46)
	bar.RAM().Signals().HasMetrics.Set(true)
	bar.RAM().Signals().Err.Set(false)

	bar.Disk().Signals().UsedGB.Set(120.5)
	bar.Disk().Signals().TotalGB.Set(500.0)
	bar.Disk().Signals().Percentage.Set(24)
	bar.Disk().Signals().HasMetrics.Set(true)
	bar.Disk().Signals().Err.Set(false)

	bar.Battery().Signals().Capacity.Set(85)
	bar.Battery().Signals().Status.Set("Discharging")
	bar.Battery().Signals().HasInfo.Set(true)
	bar.Battery().Signals().Err.Set(false)

	bar.Volume().Signals().Err.Set(true)

	bar.Microphone().Signals().Level.Set(30)
	bar.Microphone().Signals().Muted.Set(false)
	bar.Microphone().Signals().Err.Set(false)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{
		Golden: goldenPath("bar_vol_err"),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_Lifecycle_StartStop(t *testing.T) {
	bar := barapp.NewBar(barapp.BarConfig{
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
	bar := barapp.NewBar(barapp.BarConfig{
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
