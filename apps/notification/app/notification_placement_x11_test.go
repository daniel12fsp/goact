//go:build !nox11

package app_test

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/BurntSushi/xgb/xproto"

	x11driver "toolkit/adapter/x11"
	notif "toolkit/apps/notification/app"
	"toolkit/core"
	"toolkit/testkit"
)

// TestNotificationStartupX11IsCenteredAndPinned verifies the notification GUI
// launches as a centered, override-redirect (WM-unmanaged) window so tiling WMs
// like i3 cannot reposition it. Mirrors searchtower's placement test and adds
// the override-redirect assertion that is the actual guard against the drift
// bug reported on the notification popup.
func TestNotificationStartupX11IsCenteredAndPinned(t *testing.T) {
	xh := testkit.NewXvfbHarness(testkit.XvfbPolicyXvfbOnly)
	if err := xh.Start(); err != nil {
		if errors.Is(err, testkit.ErrXvfbUnavailable) {
			t.Skip("Xvfb not available on PATH; skipping notification X11 placement test")
		}
		t.Fatalf("XvfbHarness.Start: %v", err)
	}
	defer xh.Close()
	t.Setenv("DISPLAY", xh.Display())

	// Construct the notification app with a nonexistent daemon socket so the
	// initial poll fails harmlessly (SetDaemonDown); a long interval keeps the
	// poll goroutine quiet for the test. New starts the goroutine, so Close it.
	cfg := notif.DefaultConfig()
	cfg.SocketPath = filepath.Join(t.TempDir(), "no-daemon.sock")
	cfg.PollInterval = time.Hour
	a, err := notif.New(cfg)
	if err != nil {
		t.Fatalf("notif.New: %v", err)
	}
	defer func() { _ = a.Close() }()

	if got := a.WindowPlacement(); got != core.PlaceFloatingCentered {
		t.Fatalf("WindowPlacement = %v, want %v", got, core.PlaceFloatingCentered)
	}

	const w, h = 480, 600
	d := x11driver.NewDriver()
	d.SetPlacement(a.WindowPlacement())
	if err := d.Init(core.WindowConfig{Width: w, Height: h, Title: "notification-placement-test"}); err != nil {
		if errors.Is(err, x11driver.ErrX11Unavailable) {
			t.Skip("X11 unavailable; skipping notification X11 placement test")
		}
		t.Fatalf("x11 Init: %v", err)
	}
	defer d.Close()

	conn, screen, err := x11driver.OpenX11Display("")
	if err != nil {
		t.Fatalf("OpenX11Display: %v", err)
	}
	defer conn.Close()

	// (1) Centered: window origin matches ComputeWindowPosition for the monitor.
	origin, err := xproto.TranslateCoordinates(conn, xproto.Window(d.WindowID()), screen.Root, 0, 0).Reply()
	if err != nil {
		t.Fatalf("TranslateCoordinates: %v", err)
	}
	want := core.ComputeWindowPosition(int(screen.WidthInPixels), int(screen.HeightInPixels), w, h, a.WindowPlacement())
	if int(origin.DstX) != want.X || int(origin.DstY) != want.Y {
		t.Fatalf("x11 window origin = (%d,%d), want centered (%d,%d) for monitor %dx%d",
			origin.DstX, origin.DstY, want.X, want.Y, screen.WidthInPixels, screen.HeightInPixels)
	}

	// (2) Pinned: override-redirect so i3/tiling WMs cannot reposition the popup.
	attrs, err := xproto.GetWindowAttributes(conn, xproto.Window(d.WindowID())).Reply()
	if err != nil {
		t.Fatalf("GetWindowAttributes: %v", err)
	}
	if !attrs.OverrideRedirect {
		t.Fatal("OverrideRedirect = false, want true (notification popup must be WM-unmanaged so i3 cannot drift it)")
	}
}
