//go:build nox11

package x11

import (
	"testing"

	"toolkit/core"
)

// TestDriverImplementsCoreDriver ensures the stub satisfies the
// core.Driver interface at compile time.
func TestDriverImplementsCoreDriver(t *testing.T) {
	var _ core.Driver = NewDriver()
}

// TestNewDriver verifies default state.
func TestNewDriver(t *testing.T) {
	d := NewDriver()
	w, h := d.Size()
	if w != 0 || h != 0 {
		t.Errorf("Size() = (%d, %d), want (0, 0)", w, h)
	}
}

// TestInitReturnsErrX11Unavailable verifies that Init returns the
// expected sentinel error.
func TestInitReturnsErrX11Unavailable(t *testing.T) {
	d := NewDriver()
	err := d.Init(core.WindowConfig{Width: 800, Height: 600, Title: "test"})
	if err != ErrX11Unavailable {
		t.Errorf("Init error = %v, want %v", err, ErrX11Unavailable)
	}
}

// TestInitUpdatesSize verifies that Init normalizes config and
// Size() returns the configured dimensions even though Init fails.
func TestInitUpdatesSize(t *testing.T) {
	d := NewDriver()
	_ = d.Init(core.WindowConfig{Width: 1024, Height: 768})
	w, h := d.Size()
	if w != 1024 {
		t.Errorf("width = %d, want 1024", w)
	}
	if h != 768 {
		t.Errorf("height = %d, want 768", h)
	}
}

// TestInitAppliesDefaults verifies that Init normalizes zero values.
func TestInitAppliesDefaults(t *testing.T) {
	d := NewDriver()
	_ = d.Init(core.WindowConfig{})
	w, h := d.Size()
	if w != core.DefaultWindowWidth {
		t.Errorf("width = %d, want %d", w, core.DefaultWindowWidth)
	}
	if h != core.DefaultWindowHeight {
		t.Errorf("height = %d, want %d", h, core.DefaultWindowHeight)
	}
}

// TestSetPlacementIsNoOp verifies SetPlacement is accepted as a no-op for
// surface parity with the real x11 driver (the stub never creates a window).
func TestSetPlacementIsNoOp(t *testing.T) {
	d := NewDriver()
	d.SetPlacement(core.PlaceCentered) // must not panic
}

// TestPollReturnsErrX11Unavailable verifies Poll returns the sentinel error.
func TestPollReturnsErrX11Unavailable(t *testing.T) {
	d := NewDriver()
	if _, err := d.Poll(); err != ErrX11Unavailable {
		t.Errorf("Poll error = %v, want %v", err, ErrX11Unavailable)
	}
}

// TestPresentReturnsErrX11Unavailable verifies Present returns the sentinel error.
func TestPresentReturnsErrX11Unavailable(t *testing.T) {
	d := NewDriver()
	if err := d.Present(); err != ErrX11Unavailable {
		t.Errorf("Present error = %v, want %v", err, ErrX11Unavailable)
	}
}

// TestCloseReturnsErrX11Unavailable verifies Close returns the sentinel error.
func TestCloseReturnsErrX11Unavailable(t *testing.T) {
	d := NewDriver()
	if err := d.Close(); err != ErrX11Unavailable {
		t.Errorf("Close error = %v, want %v", err, ErrX11Unavailable)
	}
}

// TestSetCursorReturnsErrX11Unavailable verifies SetCursor returns the sentinel error.
func TestSetCursorReturnsErrX11Unavailable(t *testing.T) {
	d := NewDriver()
	if err := d.SetCursor(core.CursorArrow); err != ErrX11Unavailable {
		t.Errorf("SetCursor error = %v, want %v", err, ErrX11Unavailable)
	}
}

// TestClipboardReadReturnsErrX11Unavailable verifies clipboard Read returns
// the sentinel error.
func TestClipboardReadReturnsErrX11Unavailable(t *testing.T) {
	d := NewDriver()
	_, err := d.Clipboard().Read("text/plain")
	if err != ErrX11Unavailable {
		t.Errorf("Clipboard Read error = %v, want %v", err, ErrX11Unavailable)
	}
}

// TestClipboardWriteReturnsErrX11Unavailable verifies clipboard Write returns
// the sentinel error.
func TestClipboardWriteReturnsErrX11Unavailable(t *testing.T) {
	d := NewDriver()
	err := d.Clipboard().Write("text/plain", "hello")
	if err != ErrX11Unavailable {
		t.Errorf("Clipboard Write error = %v, want %v", err, ErrX11Unavailable)
	}
}

// TestCreateImageReturnsErrX11Unavailable verifies CreateImage returns the
// sentinel error.
func TestCreateImageReturnsErrX11Unavailable(t *testing.T) {
	d := NewDriver()
	_, err := d.CreateImage(core.ImageData{Width: 32, Height: 32, Pixels: make([]byte, 32*32*4)})
	if err != ErrX11Unavailable {
		t.Errorf("CreateImage error = %v, want %v", err, ErrX11Unavailable)
	}
}

// TestDiagnosticsReturnsZeroMetrics verifies Diagnostics returns a zero
// Metrics value rather than panicking or returning unexpected data.
func TestDiagnosticsReturnsZeroMetrics(t *testing.T) {
	d := NewDriver()
	m := d.Diagnostics()
	if len(m.Frames) != 0 {
		t.Errorf("Frames = %v, want empty", m.Frames)
	}
	if m.DroppedFrames != 0 {
		t.Errorf("DroppedFrames = %d, want 0", m.DroppedFrames)
	}
}
