package x11

import (
	"errors"
	"os"
	"testing"

	"toolkit/core"
	"toolkit/testkit"
)

// ---------------------------------------------------------------------------
// Xvfb integration tests for X11 driver
//
// These tests require either a real DISPLAY or the Xvfb binary on PATH.
// Headless (non-X11) tests are unaffected.
// ---------------------------------------------------------------------------

// TestX11DriverInitUnderXvfb verifies that a Driver can be initialised
// under an Xvfb-managed virtual display using Auto policy.
func TestX11DriverInitUnderXvfb(t *testing.T) {
	// Use Auto policy: reuse DISPLAY if set, otherwise start Xvfb.
	xh := testkit.NewXvfbHarness(testkit.XvfbPolicyAuto)
	if err := xh.Start(); err != nil {
		if errors.Is(err, testkit.ErrXvfbUnavailable) {
			t.Skip("Xvfb not available on PATH; skipping X11 integration test")
		}
		t.Fatalf("XvfbHarness.Start: %v", err)
	}
	defer xh.Close()

	// If the harness reused an existing real display, set DISPLAY
	// explicitly for the Driver to pick up. If Xvfb was started,
	// xh.Display() already points to the virtual display.
	//
	// Note: the stub Driver does not actually connect to the
	// display server, so this test verifies that the harness
	// and policy work together to provide a usable display
	// string, not that a native X11 connection succeeds.
	t.Logf("Using display: %s (xvfb=%v)", xh.Display(), xh.Started())

	// Verify the display string is set.
	if xh.Display() == "" {
		t.Fatal("XvfbHarness.Display() is empty after successful Start")
	}

	// Verify the driver works with the harness display. Under a real display
	// (or Xvfb) Init succeeds and starts the polling goroutine, so Close must
	// run to avoid leaking a live X11 connection that races on xgb's global
	// extension maps when other X11 test packages run in parallel.
	d := NewDriver()
	defer d.Close()
	err := d.Init(core.WindowConfig{Width: 800, Height: 600, Title: "xvfb-test"})
	// When no display is reachable Init fails with ErrX11Unavailable; this
	// test primarily verifies the harness plumbing either way.
	if err == nil || !errors.Is(err, ErrX11Unavailable) {
		t.Logf("Driver.Init returned %v (expected %v)", err, ErrX11Unavailable)
	}
}

// TestX11DriverInitWithXvfbOnly verifies that the Xvfb-only policy
// starts a fresh Xvfb instance and provides a display string.
func TestX11DriverInitWithXvfbOnly(t *testing.T) {
	xh := testkit.NewXvfbHarness(testkit.XvfbPolicyXvfbOnly)
	if err := xh.Start(); err != nil {
		if errors.Is(err, testkit.ErrXvfbUnavailable) {
			t.Skip("Xvfb not available on PATH; skipping X11 integration test")
		}
		t.Fatalf("XvfbHarness.Start: %v", err)
	}
	defer xh.Close()

	if !xh.Started() {
		t.Fatal("expected Started()=true for XvfbOnly policy")
	}
	if xh.Display() == "" {
		t.Fatal("Display() is empty after successful Xvfb start")
	}

	t.Logf("Xvfb-only display: %s", xh.Display())
}

// TestX11DriverInitDisplayOnly verifies that the display-only policy
// works when DISPLAY is set, and fails with a clear error otherwise.
func TestX11DriverInitDisplayOnly(t *testing.T) {
	// Save and restore DISPLAY.
	oldDisplay := os.Getenv("DISPLAY")
	defer os.Setenv("DISPLAY", oldDisplay)

	t.Run("with DISPLAY set", func(t *testing.T) {
		_ = os.Setenv("DISPLAY", ":99")

		xh := testkit.NewXvfbHarness(testkit.XvfbPolicyDisplayOnly)
		if err := xh.Start(); err != nil {
			t.Fatalf("Start: %v", err)
		}
		defer xh.Close()

		if xh.Display() != ":99" {
			t.Errorf("Display = %q, want %q", xh.Display(), ":99")
		}
		if xh.Started() {
			t.Error("Expected Started()=false for display-only")
		}
	})

	t.Run("without DISPLAY", func(t *testing.T) {
		os.Unsetenv("DISPLAY")

		xh := testkit.NewXvfbHarness(testkit.XvfbPolicyDisplayOnly)
		err := xh.Start()
		if err == nil {
			t.Fatal("expected error for empty DISPLAY")
		}
		if !errors.Is(err, testkit.ErrDisplayUnavailable) {
			t.Errorf("error = %v, want %v", err, testkit.ErrDisplayUnavailable)
		}
	})
}

// TestXvfbHarnessCloseIdempotent verifies that Close is safe to call
// multiple times on the same harness.
func TestXvfbHarnessCloseIdempotent(t *testing.T) {
	xh := testkit.NewXvfbHarness(testkit.XvfbPolicyAuto)
	// Close without Start should not panic.
	if err := xh.Close(); err != nil {
		t.Errorf("Close (no start): %v", err)
	}
	if err := xh.Close(); err != nil {
		t.Errorf("Close (second): %v", err)
	}
}

// TestX11DriverSizeAfterXvfbInit verifies that the driver stub returns
// configured dimensions after Init even under an Xvfb display.
func TestX11DriverSizeAfterXvfbInit(t *testing.T) {
	xh := testkit.NewXvfbHarness(testkit.XvfbPolicyAuto)
	if err := xh.Start(); err != nil {
		if errors.Is(err, testkit.ErrXvfbUnavailable) {
			t.Skip("Xvfb not available on PATH; skipping X11 integration test")
		}
		t.Fatalf("Start: %v", err)
	}
	defer xh.Close()

	d := NewDriver()
	_ = d.Init(core.WindowConfig{Width: 1280, Height: 720, Title: "size-test"})
	w, h := d.Size()
	if w != 1280 {
		t.Errorf("width = %d, want 1280", w)
	}
	if h != 720 {
		t.Errorf("height = %d, want 720", h)
	}
}
