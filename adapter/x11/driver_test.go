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

	err := d.Init(core.WindowConfig{
		Width:  800,
		Height: 600,
		Title:  "test-x11-driver",
	})
	if err != nil {
		t.Fatalf("Init: %v", err)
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
	if err := d.Init(core.WindowConfig{Width: 320, Height: 240, Title: "resize-test"}); err != nil {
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

func TestDriverOutsideButtonPressEmitsClose(t *testing.T) {
	xh := testkit.NewXvfbHarness(testkit.XvfbPolicyXvfbOnly)
	if err := xh.Start(); err != nil {
		if errors.Is(err, testkit.ErrXvfbUnavailable) {
			t.Skip("Xvfb not available on PATH; skipping X11 integration test")
		}
		t.Fatalf("XvfbHarness.Start: %v", err)
	}
	defer xh.Close()

	t.Setenv("DISPLAY", xh.Display())

	d := NewDriver()
	if err := d.Init(core.WindowConfig{Width: 320, Height: 240, Title: "outside-click-test", CloseOnOutsideClick: true}); err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer d.Close()

	d.mu.Lock()
	d.processX11Event(xproto.ButtonPressEvent{RootX: 0, RootY: 0, Detail: xproto.ButtonIndex1})
	events := append([]core.Event(nil), d.events...)
	d.mu.Unlock()

	if len(events) != 1 || events[0].Type != core.EventClose {
		t.Fatalf("events = %#v, want one close event", events)
	}
}

func TestDriverButtonPressLocalizesRootCoordsInsideWindow(t *testing.T) {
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
	d.SetPlacement(core.PlaceFloatingBottomRight)
	if err := d.Init(core.WindowConfig{Width: 320, Height: 240, Title: "inside-click-test", CloseOnOutsideClick: true}); err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer d.Close()

	bounds, err := d.windowRootBounds()
	if err != nil {
		t.Fatalf("windowRootBounds: %v", err)
	}
	if !bounds.ok {
		t.Fatal("windowRootBounds not available")
	}
	if bounds.x == 0 && bounds.y == 0 {
		t.Skip("window is at root origin; root and local coordinates are indistinguishable")
	}

	rootX := int16(bounds.x + 37)
	rootY := int16(bounds.y + 41)
	d.mu.Lock()
	d.processX11Event(xproto.ButtonPressEvent{
		Event:  d.window.Screen().Root,
		RootX:  rootX,
		RootY:  rootY,
		EventX: rootX,
		EventY: rootY,
		Detail: xproto.ButtonIndex1,
	})
	events := append([]core.Event(nil), d.events...)
	d.mu.Unlock()

	if len(events) != 1 || events[0].Type != core.EventClick {
		t.Fatalf("events = %#v, want one click event", events)
	}
	pd, ok := events[0].Data.(core.PointerEventData)
	if !ok {
		t.Fatalf("event data = %T, want core.PointerEventData", events[0].Data)
	}
	if pd.X != 37 || pd.Y != 41 {
		t.Fatalf("click coords = (%.0f, %.0f), want local (37, 41)", pd.X, pd.Y)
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
			err := d.Init(core.WindowConfig{})
			if err != nil {
				t.Fatalf("Init: %v", err)
			}
			w, h := d.Size()
			if w <= 0 || h <= 0 {
				t.Errorf("Size = (%d, %d), want positive", w, h)
			}
		})
	})

	t.Run("explicit title", func(t *testing.T) {
		runWithXvfb(t, func(d *Driver) {
			err := d.Init(core.WindowConfig{
				Width: 1024, Height: 768, Title: "My App",
			})
			if err != nil {
				t.Fatalf("Init: %v", err)
			}
			_ = ""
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
	err := d.Init(core.WindowConfig{Width: 400, Height: 300, Title: "cursor-test"})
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

func TestRouteClipboardXEventHandlesSelectionNotifyImmediately(t *testing.T) {
	c := internalClipboard(NewClipboard(DefaultClipboardSeams(), 0))
	selection := xproto.Atom(99)
	pr := &pendingRead{resultCh: make(chan readResult, 1), propAtom: selection, target: TargetUTF8String}
	c.pending[selection] = pr

	if !routeClipboardXEvent(c, xproto.SelectionNotifyEvent{Selection: selection, Property: 0}) {
		t.Fatal("routeClipboardXEvent returned false for SelectionNotifyEvent")
	}

	select {
	case result := <-pr.resultCh:
		if !errors.Is(result.err, ErrSelectionUnavailable) {
			t.Fatalf("result err = %v, want ErrSelectionUnavailable", result.err)
		}
	default:
		t.Fatal("selection notify was not routed to clipboard immediately")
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

func TestPointerButtonMaskDown(t *testing.T) {
	t.Parallel()
	if pointerButtonMaskDown(0) {
		t.Fatal("zero mask reported button down")
	}
	if !pointerButtonMaskDown(xproto.KeyButMaskButton1) {
		t.Fatal("button1 mask not reported down")
	}
	if !pointerButtonMaskDown(xproto.KeyButMaskButton3) {
		t.Fatal("button3 mask not reported down")
	}
}

func TestPointInsideWindow(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		x    int
		y    int
		want bool
	}{
		{name: "top-left", x: 10, y: 20, want: true},
		{name: "inside", x: 109, y: 219, want: true},
		{name: "left", x: 9, y: 20, want: false},
		{name: "top", x: 10, y: 19, want: false},
		{name: "right-edge-exclusive", x: 110, y: 20, want: false},
		{name: "bottom-edge-exclusive", x: 10, y: 220, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := pointInsideWindow(tt.x, tt.y, 10, 20, 100, 200)
			if got != tt.want {
				t.Fatalf("pointInsideWindow(%d, %d) = %v, want %v", tt.x, tt.y, got, tt.want)
			}
		})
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
	err := d.Init(core.WindowConfig{
		Width:  -1, // should be normalised
		Height: 0,  // should be normalised
	})
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer d.Close()

	w, h := d.Size()
	if w <= 0 || h <= 0 {
		t.Errorf("Size = (%d, %d), want positive after normalisation", w, h)
	}
}

// ---------------------------------------------------------------------------
// Driver clipboard seam wiring tests (T1 reproduction + validation)
// ---------------------------------------------------------------------------

// TestDriverClipboardUsesRealX11Seams verifies that after Init with a real
// X11 connection, the driver's clipboard uses non-stub seams and can
// successfully claim CLIPBOARD ownership. Before the fix, DefaultClipboardSeams
// returned ErrX11Unavailable — this test proves the wiring is now correct.
func TestDriverClipboardUsesRealX11Seams(t *testing.T) {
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
	err := d.Init(core.WindowConfig{Width: 400, Height: 300, Title: "clipboard-test"})
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer d.Close()

	cb := d.Clipboard()
	if cb == nil {
		t.Fatal("Clipboard() returned nil after Init")
	}

	// Write should succeed (no ErrX11Unavailable).
	err = cb.Write(core.ClipboardText, "x11-clipboard-data")
	if err != nil {
		t.Fatalf("Clipboard.Write() error = %v, want nil (real X11 seams wired)", err)
	}

	// Verify CLIPBOARD ownership is now ours by checking the selection owner.
	xcb, ok := cb.(*clipboard)
	if !ok {
		t.Fatalf("Clipboard() is not *clipboard, got %T", cb)
	}
	selAtom := xcb.atoms.clipboard
	reply, err := xproto.GetSelectionOwner(xcb.conn, selAtom).Reply()
	if err != nil {
		t.Fatalf("GetSelectionOwner: %v", err)
	}
	if reply.Owner == 0 {
		t.Error("CLIPBOARD has no owner after Write")
	}
}

// TestDriverClipboardNotUnavailableAfterInit verifies that the driver's
// clipboard no longer returns ErrX11Unavailable after a successful Init.
func TestDriverClipboardNotUnavailableAfterInit(t *testing.T) {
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
	err := d.Init(core.WindowConfig{Width: 400, Height: 300, Title: "clipboard-stub-test"})
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer d.Close()

	cb := d.Clipboard()

	// Write should work now (real seams wired during Init).
	err = cb.Write(core.ClipboardText, "data")
	if errors.Is(err, ErrX11Unavailable) {
		t.Fatal("Clipboard.Write() returned ErrX11Unavailable — real seams not wired after Init")
	}
	if err != nil {
		t.Fatalf("Clipboard.Write() error = %v", err)
	}
}
