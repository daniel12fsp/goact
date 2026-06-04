package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	x11driver "toolkit/adapter/x11"
	sampleapp "toolkit/apps/sample/app"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	renderhless "toolkit/renderer/headless"
	"toolkit/testkit"
)

// ---------------------------------------------------------------------------
// X11 snapshot command tests for the sample app
//
// These tests verify the X11 --snapshot path using an Xvfb harness when
// no real DISPLAY is available. Tests are skipped when Xvfb is not
// installed and no DISPLAY is set.
// ---------------------------------------------------------------------------

// TestSampleX11SnapshotWithXvfb verifies the full X11 snapshot pipeline
// for the sample app: init X11 driver, render the sample app tree into
// the X11 window, capture via GetImage, and save as PNG.
func TestSampleX11SnapshotWithXvfb(t *testing.T) {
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
		Width:  640,
		Height: 480,
		Title:  "Sample X11 Snapshot Test",
	})
	if err != nil {
		t.Fatalf("driver.Init: %v", err)
	}
	defer drv.Close()

	_ = target

	// Build sample app draw ops.
	screen := sampleapp.NewSampleScreen()
	node := renderScreen(screen)
	viewport := flex.Rect{Width: 640, Height: 480}
	positionedNodes, _ := layout.LayoutNode(&node, viewport)
	ops := layout.BuildDrawOps(positionedNodes)

	// Render into X11 window and capture via GetImage.
	buf, err := drv.RenderAndCapture(ops)
	if err != nil {
		t.Fatalf("RenderAndCapture: %v", err)
	}

	// Save as PNG.
	outputPath := filepath.Join(tmpDir, "snapshot-sample.png")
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
	if loaded.Width != 640 {
		t.Errorf("snapshot width: want 640, got %d", loaded.Width)
	}
	if loaded.Height != 480 {
		t.Errorf("snapshot height: want 480, got %d", loaded.Height)
	}
}

// TestSampleX11SnapshotOverwrite verifies that an existing snapshot PNG
// is overwritten deterministically by the X11 snapshot pipeline.
func TestSampleX11SnapshotOverwrite(t *testing.T) {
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

	outputPath := filepath.Join(tmpDir, "snapshot-sample.png")

	// First snapshot: initial state (count=0).
	drv1 := x11driver.NewDriver()
	_, err = drv1.Init(core.WindowConfig{Width: 640, Height: 480, Title: "Overwrite Test 1"})
	if err != nil {
		t.Fatalf("driver1.Init: %v", err)
	}

	screen1 := sampleapp.NewSampleScreen()
	node1 := renderScreen(screen1)
	viewport := flex.Rect{Width: 640, Height: 480}
	positionedNodes1, _ := layout.LayoutNode(&node1, viewport)
	ops1 := layout.BuildDrawOps(positionedNodes1)

	buf1, err := drv1.RenderAndCapture(ops1)
	if err != nil {
		t.Fatalf("first RenderAndCapture: %v", err)
	}
	if err := renderhless.SavePNG(buf1, outputPath); err != nil {
		t.Fatalf("first SavePNG: %v", err)
	}
	_ = drv1.Close()

	// Second snapshot with different state (count=3).
	drv2 := x11driver.NewDriver()
	_, err = drv2.Init(core.WindowConfig{Width: 640, Height: 480, Title: "Overwrite Test 2"})
	if err != nil {
		t.Fatalf("driver2.Init: %v", err)
	}

	screen2 := sampleapp.NewSampleScreen()
	screen2.Count().OnEvent(core.Event{
		Type: core.EventClick,
		Data: "sample:increment",
	})
	screen2.Count().OnEvent(core.Event{
		Type: core.EventClick,
		Data: "sample:increment",
	})
	screen2.Count().OnEvent(core.Event{
		Type: core.EventClick,
		Data: "sample:increment",
	})
	node2 := renderScreen(screen2)
	positionedNodes2, _ := layout.LayoutNode(&node2, viewport)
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
	if loaded2.Width != 640 || loaded2.Height != 480 {
		t.Errorf("after overwrite: dims %dx%d, want 640x480",
			loaded2.Width, loaded2.Height)
	}
}

// TestSampleX11SnapshotNoDisplay verifies that when --snapshot is used
// without --headless and no display is available, the driver init
// fails with a clear error (no silent headless fallback).
func TestSampleX11SnapshotNoDisplay(t *testing.T) {
	oldDisplay := os.Getenv("DISPLAY")
	defer os.Setenv("DISPLAY", oldDisplay)
	os.Unsetenv("DISPLAY")

	drv := x11driver.NewDriver()
	_, err := drv.Init(core.WindowConfig{Width: 640, Height: 480, Title: "No Display Test"})
	if err == nil {
		_ = drv.Close()
		t.Fatal("expected driver init error when DISPLAY is unset, got nil")
	}
}
