//go:build !nox11

package x11

import (
	"errors"
	"testing"

	"github.com/BurntSushi/xgb/xproto"

	"toolkit/core"
	"toolkit/testkit"
)

// TestNewDriver verifies the driver is created without side effects.
func TestNewDriver(t *testing.T) {
	d := NewDriver()
	if d == nil {
		t.Fatal("NewDriver() returned nil")
	}
	w, h := d.Size()
	if w != 0 || h != 0 {
		t.Errorf("Size() before Init = (%d, %d), want (0, 0)", w, h)
	}
}

// TestDriverInitCloseUnderXvfb verifies a complete X11 lifecycle:
// connect, window creation, event polling, present, and close.
func TestDriverInitCloseUnderXvfb(t *testing.T) {
	xh := testkit.NewXvfbHarness(testkit.XvfbPolicyAuto)
	if err := xh.Start(); err != nil {
		if errors.Is(err, testkit.ErrXvfbUnavailable) {
			t.Skip("Xvfb not available on PATH; skipping X11 integration test")
		}
		t.Fatalf("XvfbHarness.Start: %v", err)
	}
	defer xh.Close()

	t.Setenv("DISPLAY", xh.Display())

	d := NewDriver()

	target, err := d.Init(core.WindowConfig{
		Width:  800,
		Height: 600,
		Title:  "test-x11-driver",
	})
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	if target == nil {
		t.Fatal("Init returned nil target")
	}
	defer d.Close()

	w, h := d.Size()
	if w != 800 {
		t.Errorf("width = %d, want 800", w)
	}
	if h != 600 {
		t.Errorf("height = %d, want 600", h)
	}

	if _, err := d.Poll(); err != nil {
		t.Errorf("Poll: %v", err)
	}

	if err := d.Present(); err != nil {
		t.Errorf("Present: %v", err)
	}
}

func TestDriverConfigureNotifyUpdatesWindowSize(t *testing.T) {
	xh := testkit.NewXvfbHarness(testkit.XvfbPolicyAuto)
	if err := xh.Start(); err != nil {
		if errors.Is(err, testkit.ErrXvfbUnavailable) {
			t.Skip("Xvfb not available on PATH; skipping X11 integration test")
		}
		t.Fatalf("XvfbHarness.Start: %v", err)
	}
	defer xh.Close()

	t.Setenv("DISPLAY", xh.Display())

	d := NewDriver()
	if _, err := d.Init(core.WindowConfig{Width: 320, Height: 240, Title: "resize-test"}); err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer d.Close()

	d.mu.Lock()
	d.processX11Event(xproto.ConfigureNotifyEvent{Width: 640, Height: 1024})
	d.mu.Unlock()

	w, h := d.Size()
	if w != 640 || h != 1024 {
		t.Fatalf("Size() after ConfigureNotify = (%d, %d), want (640, 1024)", w, h)
	}
}

// TestDriverInitWithConfig verifies that Init with different configs works.
func TestDriverInitWithConfig(t *testing.T) {
	runWithXvfb := func(t *testing.T, fn func(*Driver)) {
		t.Helper()

		xh := testkit.NewXvfbHarness(testkit.XvfbPolicyAuto)
		if err := xh.Start(); err != nil {
			if errors.Is(err, testkit.ErrXvfbUnavailable) {
				t.Skip("Xvfb not available on PATH; skipping X11 integration test")
			}
			t.Fatalf("XvfbHarness.Start: %v", err)
		}
		defer xh.Close()

		t.Setenv("DISPLAY", xh.Display())

		d := NewDriver()
		defer d.Close()
		fn(d)
	}

	t.Run("default values", func(t *testing.T) {
		runWithXvfb(t, func(d *Driver) {
			target, err := d.Init(core.WindowConfig{})
			if err != nil {
				t.Fatalf("Init: %v", err)
			}
			if target == nil {
				t.Fatal("Init returned nil target")
			}
			w, h := d.Size()
			if w <= 0 || h <= 0 {
				t.Errorf("Size = (%d, %d), want positive", w, h)
			}
		})
	})

	t.Run("explicit title", func(t *testing.T) {
		runWithXvfb(t, func(d *Driver) {
			target, err := d.Init(core.WindowConfig{
				Width: 1024, Height: 768, Title: "My App",
			})
			if err != nil {
				t.Fatalf("Init: %v", err)
			}
			_ = target
		})
	})
}

// TestDriverCloseIdempotent verifies Close can be called multiple times.
func TestDriverCloseIdempotent(t *testing.T) {
	d := NewDriver()
	if err := d.Close(); err != nil {
		t.Errorf("first Close: %v", err)
	}
	if err := d.Close(); err != nil {
		t.Errorf("second Close: %v", err)
	}
}

// TestDriverSetCursor verifies SetCursor does not panic.
func TestDriverSetCursor(t *testing.T) {
	xh := testkit.NewXvfbHarness(testkit.XvfbPolicyAuto)
	if err := xh.Start(); err != nil {
		if errors.Is(err, testkit.ErrXvfbUnavailable) {
			t.Skip("Xvfb not available on PATH; skipping X11 integration test")
		}
		t.Fatalf("XvfbHarness.Start: %v", err)
	}
	defer xh.Close()

	t.Setenv("DISPLAY", xh.Display())

	d := NewDriver()
	_, err := d.Init(core.WindowConfig{Width: 400, Height: 300, Title: "cursor-test"})
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer d.Close()

	if err := d.SetCursor(core.CursorArrow); err != nil {
		t.Errorf("SetCursor: %v", err)
	}
}

// TestDriverClipboard verifies the clipboard adapter is returned.
func TestDriverClipboard(t *testing.T) {
	d := NewDriver()
	clip := d.Clipboard()
	if clip == nil {
		t.Fatal("Clipboard() returned nil")
	}
}

// TestDriverDiagnostics verifies that Diagnostics returns a zero value.
func TestDriverDiagnostics(t *testing.T) {
	d := NewDriver()
	m := d.Diagnostics()
	if len(m.Frames) != 0 {
		t.Errorf("Frames = %v, want empty", m.Frames)
	}
}

// TestDriverCreateImage verifies unsupported return.
func TestDriverCreateImage(t *testing.T) {
	d := NewDriver()
	_, err := d.CreateImage(core.ImageData{})
	if err == nil {
		t.Fatal("CreateImage: expected error for unsupported operation")
	}
}

// TestXgbEventToX11Event verifies the event conversion function produces
// the correct X11Event values for each X11 event type.
func TestXgbEventToX11Event(t *testing.T) {
	t.Run("KeyPress event", func(t *testing.T) {
		xev := xproto.KeyPressEvent{
			Detail: xproto.Keycode(38),
			EventX: 100,
			EventY: 200,
		}
		x11Ev := xgbEventToX11Event(xev)
		if x11Ev == nil {
			t.Fatal("got nil")
		}
		if x11Ev.Type != KeyPress {
			t.Errorf("Type = %d, want %d", x11Ev.Type, KeyPress)
		}
		if x11Ev.Keycode != 38 {
			t.Errorf("Keycode = %d, want 38", x11Ev.Keycode)
		}
	})

	t.Run("ButtonPress event", func(t *testing.T) {
		xev := xproto.ButtonPressEvent{
			Detail: xproto.Button(1),
			EventX: 50,
			EventY: 60,
		}
		x11Ev := xgbEventToX11Event(xev)
		if x11Ev == nil {
			t.Fatal("got nil")
		}
		if x11Ev.Type != ButtonPress {
			t.Errorf("Type = %d, want %d", x11Ev.Type, ButtonPress)
		}
		if x11Ev.Button != 1 {
			t.Errorf("Button = %d, want 1", x11Ev.Button)
		}
	})

	t.Run("MotionNotify event", func(t *testing.T) {
		xev := xproto.MotionNotifyEvent{
			EventX: 300,
			EventY: 400,
		}
		x11Ev := xgbEventToX11Event(xev)
		if x11Ev == nil {
			t.Fatal("got nil")
		}
		if x11Ev.Type != MotionNotify {
			t.Errorf("Type = %d, want %d", x11Ev.Type, MotionNotify)
		}
	})

	t.Run("ConfigureNotify event", func(t *testing.T) {
		xev := xproto.ConfigureNotifyEvent{
			Width:  uint16(1024),
			Height: uint16(768),
			X:      0,
			Y:      0,
		}
		x11Ev := xgbEventToX11Event(xev)
		if x11Ev == nil {
			t.Fatal("got nil")
		}
		if x11Ev.Type != ConfigureNotify {
			t.Errorf("Type = %d, want %d", x11Ev.Type, ConfigureNotify)
		}
		if x11Ev.Width != 1024 {
			t.Errorf("Width = %d, want 1024", x11Ev.Width)
		}
		if x11Ev.Height != 768 {
			t.Errorf("Height = %d, want 768", x11Ev.Height)
		}
	})

	t.Run("FocusIn event", func(t *testing.T) {
		xev := xproto.FocusInEvent{Detail: 1}
		x11Ev := xgbEventToX11Event(xev)
		if x11Ev == nil {
			t.Fatal("got nil")
		}
		if x11Ev.Type != FocusIn {
			t.Errorf("Type = %d, want %d", x11Ev.Type, FocusIn)
		}
	})

	t.Run("FocusOut event", func(t *testing.T) {
		xev := xproto.FocusOutEvent{Detail: 1}
		x11Ev := xgbEventToX11Event(xev)
		if x11Ev == nil {
			t.Fatal("got nil")
		}
		if x11Ev.Type != FocusOut {
			t.Errorf("Type = %d, want %d", x11Ev.Type, FocusOut)
		}
	})

	t.Run("DestroyNotify event (uses Window field)", func(t *testing.T) {
		xev := xproto.DestroyNotifyEvent{Window: 42}
		x11Ev := xgbEventToX11Event(xev)
		if x11Ev == nil {
			t.Fatal("got nil")
		}
		if x11Ev.Type != DestroyNotify {
			t.Errorf("Type = %d, want %d", x11Ev.Type, DestroyNotify)
		}
		if x11Ev.Window != 42 {
			t.Errorf("Window = %d, want 42", x11Ev.Window)
		}
	})

	t.Run("Expose event", func(t *testing.T) {
		xev := xproto.ExposeEvent{Width: uint16(200), Height: uint16(100)}
		x11Ev := xgbEventToX11Event(xev)
		if x11Ev == nil {
			t.Fatal("got nil")
		}
		if x11Ev.Type != Expose {
			t.Errorf("Type = %d, want %d", x11Ev.Type, Expose)
		}
		if x11Ev.Width != 200 {
			t.Errorf("Width = %d, want 200", x11Ev.Width)
		}
	})

	t.Run("unknown event type returns nil", func(t *testing.T) {
		x11Ev := xgbEventToX11Event(unknownEvent{})
		if x11Ev != nil {
			t.Errorf("expected nil for unknown event, got %+v", x11Ev)
		}
	})

	t.Run("MapNotify event (uses Window field)", func(t *testing.T) {
		xev := xproto.MapNotifyEvent{Window: 100}
		x11Ev := xgbEventToX11Event(xev)
		if x11Ev == nil {
			t.Fatal("got nil")
		}
		if x11Ev.Type != MapNotify {
			t.Errorf("Type = %d, want %d", x11Ev.Type, MapNotify)
		}
	})

	t.Run("UnmapNotify event (uses Window field)", func(t *testing.T) {
		xev := xproto.UnmapNotifyEvent{Window: 101}
		x11Ev := xgbEventToX11Event(xev)
		if x11Ev == nil {
			t.Fatal("got nil")
		}
		if x11Ev.Type != UnmapNotify {
			t.Errorf("Type = %d, want %d", x11Ev.Type, UnmapNotify)
		}
	})

	t.Run("EnterNotify event", func(t *testing.T) {
		xev := xproto.EnterNotifyEvent{
			Detail: 1,
			EventX: 10,
			EventY: 20,
		}
		x11Ev := xgbEventToX11Event(xev)
		if x11Ev == nil {
			t.Fatal("got nil")
		}
		if x11Ev.Type != EnterNotify {
			t.Errorf("Type = %d, want %d", x11Ev.Type, EnterNotify)
		}
		if x11Ev.EventX != 10 {
			t.Errorf("EventX = %d, want 10", x11Ev.EventX)
		}
	})

	t.Run("LeaveNotify event", func(t *testing.T) {
		xev := xproto.LeaveNotifyEvent{
			Detail: 2,
			EventX: 30,
			EventY: 40,
		}
		x11Ev := xgbEventToX11Event(xev)
		if x11Ev == nil {
			t.Fatal("got nil")
		}
		if x11Ev.Type != LeaveNotify {
			t.Errorf("Type = %d, want %d", x11Ev.Type, LeaveNotify)
		}
		if x11Ev.EventX != 30 {
			t.Errorf("EventX = %d, want 30", x11Ev.EventX)
		}
	})
}

// unknownEvent implements xgb.Event interface but matches no known
// event type in xgbEventToX11Event's type switch.
type unknownEvent struct{}

func (unknownEvent) Bytes() []byte  { return nil }
func (unknownEvent) String() string { return "unknown" }

// TestDriverInitNormalizesConfig verifies that Init normalises the config.
func TestDriverInitNormalizesConfig(t *testing.T) {
	xh := testkit.NewXvfbHarness(testkit.XvfbPolicyAuto)
	if err := xh.Start(); err != nil {
		if errors.Is(err, testkit.ErrXvfbUnavailable) {
			t.Skip("Xvfb not available on PATH; skipping X11 integration test")
		}
		t.Fatalf("XvfbHarness.Start: %v", err)
	}
	defer xh.Close()

	t.Setenv("DISPLAY", xh.Display())

	d := NewDriver()
	target, err := d.Init(core.WindowConfig{
		Width:  -1, // should be normalised
		Height: 0,  // should be normalised
	})
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer d.Close()
	_ = target

	w, h := d.Size()
	if w <= 0 || h <= 0 {
		t.Errorf("Size = (%d, %d), want positive after normalisation", w, h)
	}
}
