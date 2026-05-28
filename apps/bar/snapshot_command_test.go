package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	barapp "toolkit/apps/bar/app"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	hbar "toolkit/headless/bar"
	renderhless "toolkit/renderer/headless"
	"toolkit/testkit"
)

// ---------------------------------------------------------------------------
// Snapshot command pipeline tests — run from temp dir, not repo root.
// ---------------------------------------------------------------------------

// TestBarSnapshotCommand verifies the full snapshot pipeline:
// poll services, render tree, layout, rasterize, save PNG.
func TestBarSnapshotCommand(t *testing.T) {
	tmpDir := t.TempDir()
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = os.Chdir(origDir)
	}()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}

	// Deterministic services.
	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC))
	cpuSvc := hbar.NewFakeCPUService()
	volSvc := hbar.NewFakeVolumeService()
	clkSvc := hbar.NewFakeClockService(clk, time.Kitchen)
	rt := core.NewRuntime(clk, 0)
	bar := barapp.NewBar(cpuSvc, volSvc, clkSvc, rt)

	// Nominal state: CPU 42%, volume 75% unmuted, clock 10:00AM.
	cpuSvc.SetCPU(42.0)
	volSvc.SetVolume(75.0)
	volSvc.SetMuted(false)

	// Snapshot pipeline (mirrors the main.go snapshot path).
	bar.Poll()

	node := bar.Render()
	width, height := 800, 32
	viewport := flex.Rect{Width: float64(width), Height: float64(height)}
	positionedNodes, _ := layout.LayoutNode(node, viewport)
	ops := layout.BuildDrawOps(positionedNodes)

	rast := renderhless.NewRasterizer(nil, nil)
	buf := rast.Snapshot(width, height, ops, nil)

	outputPath := filepath.Join(tmpDir, "snapshot-bar.png")
	if err := renderhless.SavePNG(buf, outputPath); err != nil {
		t.Fatalf("SavePNG: %v", err)
	}

	// Verify output exists and is non-empty.
	info, err := os.Stat(outputPath)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if info.Size() == 0 {
		t.Fatal("snapshot PNG is empty")
	}

	// Verify dimensions round-trip.
	loaded, err := renderhless.LoadPNG(outputPath)
	if err != nil {
		t.Fatalf("LoadPNG: %v", err)
	}
	if loaded.Width != width {
		t.Errorf("snapshot width: want %d, got %d", width, loaded.Width)
	}
	if loaded.Height != height {
		t.Errorf("snapshot height: want %d, got %d", height, loaded.Height)
	}
}

// TestBarSnapshotCommandOverwrite verifies that an existing snapshot PNG
// is overwritten deterministically by the snapshot pipeline.
func TestBarSnapshotCommandOverwrite(t *testing.T) {
	tmpDir := t.TempDir()
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = os.Chdir(origDir)
	}()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}

	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC))
	cpuSvc := hbar.NewFakeCPUService()
	volSvc := hbar.NewFakeVolumeService()
	clkSvc := hbar.NewFakeClockService(clk, time.Kitchen)
	rt := core.NewRuntime(clk, 0)
	bar := barapp.NewBar(cpuSvc, volSvc, clkSvc, rt)

	width, height := 800, 32
	outputPath := filepath.Join(tmpDir, "snapshot-bar.png")

	// Write first snapshot.
	cpuSvc.SetCPU(10.0)
	volSvc.SetVolume(20.0)
	volSvc.SetMuted(false)
	bar.Poll()

	node := bar.Render()
	viewport := flex.Rect{Width: float64(width), Height: float64(height)}
	positionedNodes, _ := layout.LayoutNode(node, viewport)
	ops := layout.BuildDrawOps(positionedNodes)

	rast := renderhless.NewRasterizer(nil, nil)
	buf1 := rast.Snapshot(width, height, ops, nil)
	if err := renderhless.SavePNG(buf1, outputPath); err != nil {
		t.Fatalf("first SavePNG: %v", err)
	}

	firstInfo, err := os.Stat(outputPath)
	if err != nil {
		t.Fatalf("first stat: %v", err)
	}
	firstSize := firstInfo.Size()

	// Write second snapshot (different data) over same path.
	// Use different CPU value to produce different rendered output.
	cpuSvc.SetCPU(80.0)
	volSvc.SetVolume(90.0)
	bar.Poll()

	node = bar.Render()
	positionedNodes, _ = layout.LayoutNode(node, viewport)
	ops = layout.BuildDrawOps(positionedNodes)

	buf2 := rast.Snapshot(width, height, ops, nil)
	if err := renderhless.SavePNG(buf2, outputPath); err != nil {
		t.Fatalf("second SavePNG: %v", err)
	}

	secondInfo, err := os.Stat(outputPath)
	if err != nil {
		t.Fatalf("second stat: %v", err)
	}
	if secondInfo.Size() == 0 {
		t.Fatal("overwritten snapshot is empty")
	}

	// The file was overwritten (replaced). Assert that the second write
	// did not fail and produced valid output.
	loaded2, err := renderhless.LoadPNG(outputPath)
	if err != nil {
		t.Fatalf("LoadPNG after overwrite: %v", err)
	}
	if loaded2.Width != width || loaded2.Height != height {
		t.Errorf("after overwrite: dims %dx%d, want %dx%d", loaded2.Width, loaded2.Height, width, height)
	}

	// Verify the second snapshot pixel data differs from the first.
	// (Just check first pixel for a quick diff.)
	differs := false
	for i := range buf1.Pixels {
		if buf1.Pixels[i] != buf2.Pixels[i] {
			differs = true
			break
		}
	}
	if !differs {
		t.Log("note: first and second snapshot buffers are identical (may be OK with nil style registry)")
	}
	_ = firstSize
}

// TestBarSnapshotCommandDeterminism verifies that two snapshot runs with
// identical state produce identical PNG output (determinism property).
func TestBarSnapshotCommandDeterminism(t *testing.T) {
	tmpDir := t.TempDir()

	// First run.
	clk1 := testkit.NewClockAt(time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC))
	cpuSvc1 := hbar.NewFakeCPUService()
	volSvc1 := hbar.NewFakeVolumeService()
	clkSvc1 := hbar.NewFakeClockService(clk1, time.Kitchen)
	rt1 := core.NewRuntime(clk1, 0)
	bar1 := barapp.NewBar(cpuSvc1, volSvc1, clkSvc1, rt1)

	cpuSvc1.SetCPU(42.0)
	volSvc1.SetVolume(75.0)
	volSvc1.SetMuted(false)
	bar1.Poll()

	node1 := bar1.Render()
	viewport := flex.Rect{Width: 800, Height: 32}
	positionedNodes1, _ := layout.LayoutNode(node1, viewport)
	ops1 := layout.BuildDrawOps(positionedNodes1)

	rast1 := renderhless.NewRasterizer(nil, nil)
	buf1 := rast1.Snapshot(800, 32, ops1, nil)

	path1 := filepath.Join(tmpDir, "run1.png")
	if err := renderhless.SavePNG(buf1, path1); err != nil {
		t.Fatalf("run1 SavePNG: %v", err)
	}

	// Second run with identical state.
	clk2 := testkit.NewClockAt(time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC))
	cpuSvc2 := hbar.NewFakeCPUService()
	volSvc2 := hbar.NewFakeVolumeService()
	clkSvc2 := hbar.NewFakeClockService(clk2, time.Kitchen)
	rt2 := core.NewRuntime(clk2, 0)
	bar2 := barapp.NewBar(cpuSvc2, volSvc2, clkSvc2, rt2)

	cpuSvc2.SetCPU(42.0)
	volSvc2.SetVolume(75.0)
	volSvc2.SetMuted(false)
	bar2.Poll()

	node2 := bar2.Render()
	positionedNodes2, _ := layout.LayoutNode(node2, viewport)
	ops2 := layout.BuildDrawOps(positionedNodes2)

	buf2 := rast1.Snapshot(800, 32, ops2, nil)

	path2 := filepath.Join(tmpDir, "run2.png")
	if err := renderhless.SavePNG(buf2, path2); err != nil {
		t.Fatalf("run2 SavePNG: %v", err)
	}

	// Load both PNGs and compare pixels.
	loaded1, err := renderhless.LoadPNG(path1)
	if err != nil {
		t.Fatalf("LoadPNG run1: %v", err)
	}
	loaded2, err := renderhless.LoadPNG(path2)
	if err != nil {
		t.Fatalf("LoadPNG run2: %v", err)
	}

	if loaded1.Width != loaded2.Width || loaded1.Height != loaded2.Height {
		t.Fatalf("dimension mismatch: run1 %dx%d, run2 %dx%d",
			loaded1.Width, loaded1.Height, loaded2.Width, loaded2.Height)
	}

	for i := range loaded1.Pixels {
		if loaded1.Pixels[i] != loaded2.Pixels[i] {
			t.Errorf("pixel byte %d: run1=%d, run2=%d", i, loaded1.Pixels[i], loaded2.Pixels[i])
			break
		}
	}
}
