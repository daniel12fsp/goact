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
	_, f, _, _ := runtime.Caller(0) //nolint:dogsled // test-only helper, non-production
	return filepath.Dir(f)
}

func goldenPath(name string) string {
	return filepath.Join(pkgDir(), "testdata", "golden", name+".png")
}

func TestBarIntegration_DefaultRender(t *testing.T) {
	h := testkit.NewHarness(800, 32)
	bar := barapp.NewBar(
		&fakeCPUService{usage: 25},
		&fakeVolumeService{level: 50, muted: false},
		&fakeClockService{time: "3:00PM"},
		testImgProvider(),
	)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{
		Golden: goldenPath("bar_default"),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_CPUError(t *testing.T) {
	h := testkit.NewHarness(800, 32)
	bar := barapp.NewBar(
		&fakeCPUService{usage: 0},
		&fakeVolumeService{level: 50, muted: false},
		&fakeClockService{time: "3:00PM"},
		testImgProvider(),
	)
	bar.CPUSegment().Signals().Err.Set(true)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{
		Golden: goldenPath("bar_cpu_err"),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_VolumeMuted(t *testing.T) {
	h := testkit.NewHarness(800, 32)
	bar := barapp.NewBar(
		&fakeCPUService{usage: 25},
		&fakeVolumeService{level: 50, muted: true},
		&fakeClockService{time: "3:00PM"},
		testImgProvider(),
	)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{
		Golden: goldenPath("bar_vol_muted"),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_VolumeError(t *testing.T) {
	h := testkit.NewHarness(800, 32)
	bar := barapp.NewBar(
		&fakeCPUService{usage: 25},
		&fakeVolumeService{level: 0, muted: false},
		&fakeClockService{time: "3:00PM"},
		testImgProvider(),
	)
	bar.VolumeSegment().Signals().Err.Set(true)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{
		Golden: goldenPath("bar_vol_err"),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_Lifecycle_StartStop(t *testing.T) {
	bar := barapp.NewBar(
		&fakeCPUService{usage: 25},
		&fakeVolumeService{level: 50, muted: false},
		&fakeClockService{time: "3:00PM"},
		testImgProvider(),
	)

	if err := bar.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := bar.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := bar.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}

func TestBarIntegration_Lifecycle_DoubleStart(t *testing.T) {
	bar := barapp.NewBar(
		&fakeCPUService{usage: 25},
		&fakeVolumeService{level: 50, muted: false},
		&fakeClockService{time: "3:00PM"},
		testImgProvider(),
	)

	if err := bar.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	_ = bar.Close()
}
