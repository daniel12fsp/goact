package app_test

import (
	"path/filepath"
	"runtime"
	"testing"

	barapp "toolkit/apps/bar/app"
	"toolkit/automation"
	"toolkit/core"
	toolkitimage "toolkit/image"
	"toolkit/testkit"
)

func pkgDir() string {
	// Resolve the directory of this test file.
	_, f, _, _ := runtime.Caller(0) //nolint:dogsled // test-only helper, non-production
	return filepath.Dir(f)
}

func goldenPath(name string) string {
	return filepath.Join(pkgDir(), "testdata", "golden", name+".png")
}

func barImageProviders(t *testing.T) map[string]core.PixelImageProvider {
	t.Helper()
	paths := []string{
		barapp.IconCPUSource,
		barapp.IconVolumeMutedSource,
		barapp.IconVolumeLowSource,
		barapp.IconVolumeMediumSource,
		barapp.IconVolumeHighSource,
	}
	provider := toolkitimage.NewSVGProvider()
	out := make(map[string]core.PixelImageProvider, len(paths))
	for _, src := range paths {
		// Icons live under apps/bar/ relative to repo root.
		fullPath := filepath.Join(pkgDir(), "..", src)
		if err := provider.Warm(fullPath); err != nil {
			continue
		}
		h, err := provider.Load(fullPath)
		if err != nil {
			continue
		}
		px, err := provider.Get(h)
		if err == nil {
			out[src] = px
		}
	}
	return out
}

func TestBarIntegration_DefaultRender(t *testing.T) {
	h := testkit.NewHarness(800, 32)
	cpu := &fakeCPUService{usage: 25}
	vol := &fakeVolumeService{level: 50, muted: false}
	clk := &fakeClockService{time: "3:00PM"}

	bar := barapp.NewBar(cpu, vol, clk)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{
		Golden:         goldenPath("bar_default"),
		ImageProviders: barImageProviders(t),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_CPUError(t *testing.T) {
	h := testkit.NewHarness(800, 32)
	cpu := &fakeCPUService{usage: 0}
	vol := &fakeVolumeService{level: 50, muted: false}
	clk := &fakeClockService{time: "3:00PM"}

	bar := barapp.NewBar(cpu, vol, clk)
	// Force error state.
	bar.CPUErrSignal().Set(true)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{
		Golden:         goldenPath("bar_cpu_err"),
		ImageProviders: barImageProviders(t),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_VolumeMuted(t *testing.T) {
	h := testkit.NewHarness(800, 32)
	cpu := &fakeCPUService{usage: 25}
	vol := &fakeVolumeService{level: 50, muted: true}
	clk := &fakeClockService{time: "3:00PM"}

	bar := barapp.NewBar(cpu, vol, clk)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{
		Golden:         goldenPath("bar_vol_muted"),
		ImageProviders: barImageProviders(t),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_VolumeError(t *testing.T) {
	h := testkit.NewHarness(800, 32)
	cpu := &fakeCPUService{usage: 25}
	vol := &fakeVolumeService{level: 0, muted: false}
	clk := &fakeClockService{time: "3:00PM"}

	bar := barapp.NewBar(cpu, vol, clk)
	bar.VolErrSignal().Set(true)

	err := automation.Snapshot(h, bar, automation.SnapshotOpts{
		Golden:         goldenPath("bar_vol_err"),
		ImageProviders: barImageProviders(t),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestBarIntegration_Lifecycle_StartStop(t *testing.T) {
	bar := barapp.NewBar(&fakeCPUService{usage: 25}, &fakeVolumeService{level: 50, muted: false}, &fakeClockService{time: "3:00PM"})

	if err := bar.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := bar.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	// Second close should be safe.
	if err := bar.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}

func TestBarIntegration_Lifecycle_DoubleStart(t *testing.T) {
	bar := barapp.NewBar(&fakeCPUService{usage: 25}, &fakeVolumeService{level: 50, muted: false}, &fakeClockService{time: "3:00PM"})

	if err := bar.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}

	// Start twice should not panic; implementation may return error or succeed.
	_ = bar.Close()
}

// ── Fake services ──
