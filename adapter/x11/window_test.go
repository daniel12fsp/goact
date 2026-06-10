//go:build !nox11

package x11

import (
	"errors"
	"testing"

	"toolkit/testkit"
)

// TestOpenX11DisplayUnderXvfb verifies that an X11 display connection
// can be opened under a virtual display managed by Xvfb.
func TestOpenX11DisplayUnderXvfb(t *testing.T) {
	xh := testkit.NewXvfbHarness(testkit.XvfbPolicyAuto)
	if err := xh.Start(); err != nil {
		if errors.Is(err, testkit.ErrXvfbUnavailable) {
			t.Skip("Xvfb not available on PATH; skipping X11 integration test")
		}
		t.Fatalf("XvfbHarness.Start: %v", err)
	}
	defer xh.Close()

	t.Setenv("DISPLAY", xh.Display())

	conn, screen, err := OpenX11Display("")
	if err != nil {
		t.Fatalf("OpenX11Display: %v", err)
	}
	defer conn.Close()

	if conn == nil {
		t.Fatal("conn is nil")
	}
	if screen == nil {
		t.Fatal("screen is nil")
	}

	t.Logf("Screen: %dx%d, root=0x%x", screen.WidthInPixels, screen.HeightInPixels, screen.Root)
}

// TestNewWindowUnderXvfb verifies window creation, mapping, and cleanup.
func TestNewWindowUnderXvfb(t *testing.T) {
	xh := testkit.NewXvfbHarness(testkit.XvfbPolicyAuto)
	if err := xh.Start(); err != nil {
		if errors.Is(err, testkit.ErrXvfbUnavailable) {
			t.Skip("Xvfb not available on PATH; skipping X11 integration test")
		}
		t.Fatalf("XvfbHarness.Start: %v", err)
	}
	defer xh.Close()

	t.Setenv("DISPLAY", xh.Display())

	conn, screen, err := OpenX11Display("")
	if err != nil {
		t.Fatalf("OpenX11Display: %v", err)
	}
	defer conn.Close()

	w, err := NewX11Window(conn, screen, 0, 0, 800, 600, "test-window", false)
	if err != nil {
		t.Fatalf("NewX11Window: %v", err)
	}
	defer w.Destroy()

	if err := w.Map(); err != nil {
		t.Fatalf("Map: %v", err)
	}

	if err := w.Sync(); err != nil {
		t.Fatalf("Sync: %v", err)
	}

	wn, h := w.Size()
	if wn != 800 {
		t.Errorf("width = %d, want 800", wn)
	}
	if h != 600 {
		t.Errorf("height = %d, want 600", h)
	}

	if w.IsClosed() {
		t.Error("IsClosed() = true after Map, want false")
	}

	if err := w.Unmap(); err != nil {
		t.Fatalf("Unmap: %v", err)
	}
}

// TestNewWindowInvalidParams verifies that invalid parameters are rejected
// before any X11 side effects.
func TestNewWindowInvalidParams(t *testing.T) {
	t.Run("nil connection", func(t *testing.T) {
		_, err := NewX11Window(nil, nil, 0, 0, 800, 600, "test", false)
		if err == nil {
			t.Fatal("expected error for nil connection")
		}
	})

	t.Run("zero dimensions", func(t *testing.T) {
		// We need a real connection to test CreateWindow rejection,
		// but the NewX11Window function checks width/height before
		// any X11 calls, so this test is safe without a connection.
		_, err := NewX11Window(nil, nil, 0, 0, 0, 0, "test", false)
		if err == nil {
			t.Fatal("expected error for zero dimensions")
		}
	})
}

// TestGetPrimaryScreenGeometryUnderXvfb verifies screen geometry retrieval.
func TestGetPrimaryScreenGeometryUnderXvfb(t *testing.T) {
	xh := testkit.NewXvfbHarness(testkit.XvfbPolicyAuto)
	if err := xh.Start(); err != nil {
		if errors.Is(err, testkit.ErrXvfbUnavailable) {
			t.Skip("Xvfb not available on PATH; skipping X11 integration test")
		}
		t.Fatalf("XvfbHarness.Start: %v", err)
	}
	defer xh.Close()

	t.Setenv("DISPLAY", xh.Display())

	conn, screen, err := OpenX11Display("")
	if err != nil {
		t.Fatalf("OpenX11Display: %v", err)
	}
	defer conn.Close()

	w, h, err := GetPrimaryScreenGeometry(conn, screen)
	if err != nil {
		t.Fatalf("GetPrimaryScreenGeometry: %v", err)
	}
	if w <= 0 || h <= 0 {
		t.Fatalf("got invalid geometry: %dx%d", w, h)
	}
	t.Logf("Screen geometry: %dx%d", w, h)
}

// TestGetPrimaryScreenGeometryNilArgs verifies error on nil arguments.
func TestGetPrimaryScreenGeometryNilArgs(t *testing.T) {
	_, _, err := GetPrimaryScreenGeometry(nil, nil)
	if err == nil {
		t.Fatal("expected error for nil args")
	}
}

// TestWindowCloseIdempotent verifies that Close is safe to call multiple times.
func TestWindowCloseIdempotent(t *testing.T) {
	xh := testkit.NewXvfbHarness(testkit.XvfbPolicyAuto)
	if err := xh.Start(); err != nil {
		if errors.Is(err, testkit.ErrXvfbUnavailable) {
			t.Skip("Xvfb not available on PATH; skipping X11 integration test")
		}
		t.Fatalf("XvfbHarness.Start: %v", err)
	}
	defer xh.Close()

	t.Setenv("DISPLAY", xh.Display())

	conn, screen, err := OpenX11Display("")
	if err != nil {
		t.Fatalf("OpenX11Display: %v", err)
	}
	defer conn.Close()

	w, err := NewX11Window(conn, screen, 0, 0, 400, 300, "close-test", false)
	if err != nil {
		t.Fatalf("NewX11Window: %v", err)
	}

	// Multiple closes should not panic.
	if err := w.Destroy(); err != nil {
		t.Errorf("first Destroy: %v", err)
	}
	if err := w.Destroy(); err != nil {
		t.Errorf("second Destroy: %v", err)
	}
}
