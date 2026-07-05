//go:build !nox11

package x11

import (
	"errors"
	"testing"

	"github.com/BurntSushi/xgb/xproto"

	"toolkit/core"
	"toolkit/testkit"
)

// startPopupHarnessOrSkip starts an Xvfb harness for override-redirect
// integration tests, skipping when neither a real display nor Xvfb is
// available.
func startPopupHarnessOrSkip(t *testing.T) *testkit.XvfbHarness {
	t.Helper()
	xh := testkit.NewXvfbHarness(testkit.XvfbPolicyAuto)
	if err := xh.Start(); err != nil {
		if errors.Is(err, testkit.ErrXvfbUnavailable) {
			t.Skip("Xvfb not available on PATH; skipping X11 integration test")
		}
		t.Fatalf("XvfbHarness.Start: %v", err)
	}
	return xh
}

// TestFloatingBottomRightIsOverrideRedirect verifies that PlaceFloatingBottomRight
// creates an override-redirect window (so tiling WMs like i3 cannot reposition it)
// and that the driver transfers keyboard focus to it. Regression test for the bar
// datepicker popup jumping to different positions depending on where the time
// widget was clicked.
func TestFloatingBottomRightIsOverrideRedirect(t *testing.T) {
	xh := startPopupHarnessOrSkip(t)
	defer xh.Close()
	t.Setenv("DISPLAY", xh.Display())

	d := NewDriver()
	d.SetPlacement(core.PlaceFloatingBottomRight)
	if err := d.Init(core.WindowConfig{Width: 320, Height: 240, Title: "or-popup-test", CloseOnOutsideClick: true}); err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer d.Close()

	conn := d.window.Conn()
	win := d.window.Window()

	attrs, err := xproto.GetWindowAttributes(conn, win).Reply()
	if err != nil {
		t.Fatalf("GetWindowAttributes: %v", err)
	}
	if !attrs.OverrideRedirect {
		t.Error("OverrideRedirect = false, want true for PlaceFloatingBottomRight popup")
	}

	// Keyboard focus is required so the datepicker's Escape/arrow nav works:
	// override-redirect windows are never focused by the WM.
	focus, err := xproto.GetInputFocus(conn).Reply()
	if err != nil {
		t.Fatalf("GetInputFocus: %v", err)
	}
	if focus.Focus != win {
		t.Errorf("input focus = %#x, want popup window %#x", focus.Focus, win)
	}
}

// TestFloatingCenteredIsOverrideRedirect verifies that PlaceFloatingCentered
// (notification list, searchtower launcher) creates an override-redirect
// window so tiling WMs like i3 cannot reposition it, and that the driver
// transfers keyboard focus to it.
func TestFloatingCenteredIsOverrideRedirect(t *testing.T) {
	xh := startPopupHarnessOrSkip(t)
	defer xh.Close()
	t.Setenv("DISPLAY", xh.Display())

	d := NewDriver()
	d.SetPlacement(core.PlaceFloatingCentered)
	if err := d.Init(core.WindowConfig{Width: 320, Height: 240, Title: "or-centered-test", CloseOnOutsideClick: true}); err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer d.Close()

	conn := d.window.Conn()
	win := d.window.Window()

	attrs, err := xproto.GetWindowAttributes(conn, win).Reply()
	if err != nil {
		t.Fatalf("GetWindowAttributes: %v", err)
	}
	if !attrs.OverrideRedirect {
		t.Error("OverrideRedirect = false, want true for PlaceFloatingCentered popup")
	}

	// Keyboard focus is required so the notification list / launcher keyboard
	// nav works: override-redirect windows are never focused by the WM.
	focus, err := xproto.GetInputFocus(conn).Reply()
	if err != nil {
		t.Fatalf("GetInputFocus: %v", err)
	}
	if focus.Focus != win {
		t.Errorf("input focus = %#x, want popup window %#x", focus.Focus, win)
	}
}

// TestBarPlacementIsNotOverrideRedirect verifies the bar (dock) placement stays
// WM-managed (override-redirect off) so the popup WM-bypass is scoped to
// floating placements only.
func TestBarPlacementIsNotOverrideRedirect(t *testing.T) {
	xh := startPopupHarnessOrSkip(t)
	defer xh.Close()
	t.Setenv("DISPLAY", xh.Display())

	d := NewDriver()
	d.SetPlacement(core.PlaceBarBottomLeft)
	if err := d.Init(core.WindowConfig{Width: 320, Height: 240, Title: "bar-test"}); err != nil {
		t.Fatalf("Init: %v", err)
	}
	attrs, err := xproto.GetWindowAttributes(d.window.Conn(), d.window.Window()).Reply()
	if cerr := d.Close(); cerr != nil {
		t.Errorf("Close: %v", cerr)
	}
	if err != nil {
		t.Fatalf("GetWindowAttributes: %v", err)
	}
	if attrs.OverrideRedirect {
		t.Error("OverrideRedirect = true, want false for PlaceBarBottomLeft")
	}
}

// TestPopupRestoresInputFocusOnClose verifies the driver hands keyboard focus
// back to the previously focused window when the popup closes. Input focus is a
// server-global property, so a separate connection observes the same value.
func TestPopupRestoresInputFocusOnClose(t *testing.T) {
	xh := startPopupHarnessOrSkip(t)
	defer xh.Close()
	t.Setenv("DISPLAY", xh.Display())

	conn, _, err := OpenX11Display("")
	if err != nil {
		t.Fatalf("OpenX11Display: %v", err)
	}
	defer conn.Close()

	before, err := xproto.GetInputFocus(conn).Reply()
	if err != nil {
		t.Fatalf("GetInputFocus before: %v", err)
	}

	d := NewDriver()
	d.SetPlacement(core.PlaceFloatingBottomRight)
	if err := d.Init(core.WindowConfig{Width: 320, Height: 240, Title: "focus-restore-test", CloseOnOutsideClick: true}); err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer d.Close() // idempotent safety net; Close is also called explicitly below

	// While the popup is open, focus is on it.
	openFocus, err := xproto.GetInputFocus(conn).Reply()
	if err != nil {
		t.Fatalf("GetInputFocus open: %v", err)
	}
	if openFocus.Focus != d.window.Window() {
		t.Fatalf("focus while open = %#x, want popup %#x", openFocus.Focus, d.window.Window())
	}

	if err := d.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	after, err := xproto.GetInputFocus(conn).Reply()
	if err != nil {
		t.Fatalf("GetInputFocus after: %v", err)
	}
	if after.Focus != before.Focus || after.RevertTo != before.RevertTo {
		t.Errorf("focus after close = (%#x,%d), want before (%#x,%d)",
			after.Focus, after.RevertTo, before.Focus, before.RevertTo)
	}
}
