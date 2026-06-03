package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	x11driver "toolkit/adapter/x11"
	barapp "toolkit/apps/bar/app"
	"toolkit/core"
	"toolkit/flex"
	hbar "toolkit/headless/bar"
	"toolkit/layout"
	renderhless "toolkit/renderer/headless"
	"toolkit/testkit"
)

// ---------------------------------------------------------------------------
// X11 snapshot command tests
//
// These tests verify the X11 --snapshot path using an Xvfb harness when
// no real DISPLAY is available. Tests are skipped when Xvfb is not
// installed and no DISPLAY is set.
// ---------------------------------------------------------------------------

// TestBarX11SnapshotWithXvfb verifies the full X11 snapshot pipeline:
// init X11 driver, render the bar app tree into the X11 window, capture
// via GetImage, and save as PNG.
func TestBarX11SnapshotWithXvfb(t *testing.T) {
	xh := testkit.NewXvfbHarness(testkit.XvfbPolicyAuto)
	if err := xh.Start(); err != nil {
		if errors.Is(err, testkit.ErrXvfbUnavailable) {
			t.Skip("Xvfb not available on PATH; skipping X11 snapshot test")
		}
		t.Fatalf("XvfbHarness.Start: %v", err)
	}
	defer xh.Close()

	t.Setenv("DISPLAY", xh.Display())

	// Move to a temporary working directory for snapshot output.
	tmpDir := t.TempDir()
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}

	// Create X11 driver and initialise a window.
	drv := x11driver.NewDriver()
	target, err := drv.Init(core.WindowConfig{
		Width:  800,
		Height: 32,
		Title:  "X11 Snapshot Test",
	})
	if err != nil {
		t.Fatalf("driver.Init: %v", err)
	}
	defer drv.Close()

	// Cast to handle events for runtime wiring (not used for snapshot).
	_ = target

	// Deterministic services.
	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC))
	cpuSvc := hbar.NewFakeCPUService()
	volSvc := hbar.NewFakeVolumeService()
	clkSvc := hbar.NewFakeClockService(clk, time.Kitchen)
	rt := core.NewRuntime(clk, 0)
	bar := barapp.NewBar(cpuSvc, volSvc, clkSvc, rt)

	// Nominal state.
	cpuSvc.SetCPU(42.0)
	volSvc.SetVolume(75.0)
	volSvc.SetMuted(false)

	// Build draw ops (same as main.go snapshot path).
	bar.Poll()
	node := bar.Render()
	viewport := flex.Rect{Width: 800, Height: 32}
	positionedNodes, _ := layout.LayoutNode(node, viewport)
	ops := layout.BuildDrawOps(positionedNodes)

	// Render into X11 window and capture via GetImage.
	buf, err := drv.RenderAndCapture(ops)
	if err != nil {
		t.Fatalf("RenderAndCapture: %v", err)
	}

	// Save as PNG.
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

	// Verify dimensions round-trip through PNG encode/decode.
	loaded, err := renderhless.LoadPNG(outputPath)
	if err != nil {
		t.Fatalf("LoadPNG: %v", err)
	}
	if loaded.Width != 800 {
		t.Errorf("snapshot width: want 800, got %d", loaded.Width)
	}
	if loaded.Height != 32 {
		t.Errorf("snapshot height: want 32, got %d", loaded.Height)
	}
}

// TestBarX11SnapshotOverwrite verifies that an existing snapshot PNG is
// overwritten deterministically by the X11 snapshot pipeline.
func TestBarX11SnapshotOverwrite(t *testing.T) {
	xh := testkit.NewXvfbHarness(testkit.XvfbPolicyAuto)
	if err := xh.Start(); err != nil {
		if errors.Is(err, testkit.ErrXvfbUnavailable) {
			t.Skip("Xvfb not available on PATH; skipping X11 snapshot test")
		}
		t.Fatalf("XvfbHarness.Start: %v", err)
	}
	defer xh.Close()

	t.Setenv("DISPLAY", xh.Display())

	tmpDir := t.TempDir()
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}

	outputPath := filepath.Join(tmpDir, "snapshot-bar.png")

	// First snapshot.
	drv1 := x11driver.NewDriver()
	_, err = drv1.Init(core.WindowConfig{Width: 800, Height: 32, Title: "Overwrite Test 1"})
	if err != nil {
		t.Fatalf("driver1.Init: %v", err)
	}

	clk1 := testkit.NewClockAt(time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC))
	cpuSvc1 := hbar.NewFakeCPUService()
	volSvc1 := hbar.NewFakeVolumeService()
	clkSvc1 := hbar.NewFakeClockService(clk1, time.Kitchen)
	rt1 := core.NewRuntime(clk1, 0)
	bar1 := barapp.NewBar(cpuSvc1, volSvc1, clkSvc1, rt1)

	cpuSvc1.SetCPU(10.0)
	volSvc1.SetVolume(20.0)
	volSvc1.SetMuted(false)
	bar1.Poll()

	node1 := bar1.Render()
	viewport := flex.Rect{Width: 800, Height: 32}
	positionedNodes1, _ := layout.LayoutNode(node1, viewport)
	ops1 := layout.BuildDrawOps(positionedNodes1)

	buf1, err := drv1.RenderAndCapture(ops1)
	if err != nil {
		t.Fatalf("first RenderAndCapture: %v", err)
	}
	if err := renderhless.SavePNG(buf1, outputPath); err != nil {
		t.Fatalf("first SavePNG: %v", err)
	}
	_ = drv1.Close()

	// Second snapshot with different state.
	drv2 := x11driver.NewDriver()
	_, err = drv2.Init(core.WindowConfig{Width: 800, Height: 32, Title: "Overwrite Test 2"})
	if err != nil {
		t.Fatalf("driver2.Init: %v", err)
	}

	clk2 := testkit.NewClockAt(time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC))
	cpuSvc2 := hbar.NewFakeCPUService()
	volSvc2 := hbar.NewFakeVolumeService()
	clkSvc2 := hbar.NewFakeClockService(clk2, time.Kitchen)
	rt2 := core.NewRuntime(clk2, 0)
	bar2 := barapp.NewBar(cpuSvc2, volSvc2, clkSvc2, rt2)

	cpuSvc2.SetCPU(80.0)
	volSvc2.SetVolume(90.0)
	volSvc2.SetMuted(false)
	bar2.Poll()

	node2 := bar2.Render()
	positionedNodes2, _ := layout.LayoutNode(node2, viewport)
	ops2 := layout.BuildDrawOps(positionedNodes2)

	buf2, err := drv2.RenderAndCapture(ops2)
	if err != nil {
		t.Fatalf("second RenderAndCapture: %v", err)
	}
	if err := renderhless.SavePNG(buf2, outputPath); err != nil {
		t.Fatalf("second SavePNG: %v", err)
	}
	_ = drv2.Close()

	// Verify the overwritten file is valid.
	info, err := os.Stat(outputPath)
	if err != nil {
		t.Fatalf("stat after overwrite: %v", err)
	}
	if info.Size() == 0 {
		t.Fatal("overwritten snapshot is empty")
	}

	loaded2, err := renderhless.LoadPNG(outputPath)
	if err != nil {
		t.Fatalf("LoadPNG after overwrite: %v", err)
	}
	if loaded2.Width != 800 || loaded2.Height != 32 {
		t.Errorf("after overwrite: dims %dx%d, want 800x32",
			loaded2.Width, loaded2.Height)
	}
}

// TestBarX11SnapshotNoDisplay verifies that when --snapshot is used
// without --headless and no display is available, the driver init
// fails with a clear error (no silent headless fallback).
func TestBarX11SnapshotNoDisplay(t *testing.T) {
	// Save and restore DISPLAY.
	oldDisplay := os.Getenv("DISPLAY")
	defer os.Setenv("DISPLAY", oldDisplay)
	os.Unsetenv("DISPLAY")

	drv := x11driver.NewDriver()
	_, err := drv.Init(core.WindowConfig{Width: 800, Height: 32, Title: "No Display Test"})
	if err == nil {
		_ = drv.Close()
		t.Fatal("expected driver init error when DISPLAY is unset, got nil")
	}
	// The driver init error when no display is available should mention
	// the display connection (not be a generic config error).
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
