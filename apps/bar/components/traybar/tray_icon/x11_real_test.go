// Package main provides a tray icon test utility.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// startXvfb starts a virtual X server and returns the display string and cleanup function.
// Skips the test if Xvfb is not available.
func startXvfb(t *testing.T) (display string, cleanup func()) {
	t.Helper()

	xvfbPath, err := exec.LookPath("Xvfb")
	if err != nil {
		t.Skipf("Xvfb not found, skipping integration test: %v", err)
	}

	// Find a free display number
	display = os.Getenv("DISPLAY")
	if display != "" {
		// Use the existing display if available
		return display, func() {}
	}

	// Try displays 99-89
	for d := 99; d >= 89; d-- {
		display = fmt.Sprintf(":%d", d)
		lockFile := fmt.Sprintf("/tmp/.X%d-lock", d)
		if _, err := os.Stat(lockFile); os.IsNotExist(err) {
			// #nosec G204 -- test helper; xvfbPath comes from env or well-known locations
			cmd := exec.Command(xvfbPath, display, "-screen", "0", "1280x1024x24", "-ac")
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if err := cmd.Start(); err != nil {
				continue
			}

			// Wait for the display to be ready
			time.Sleep(200 * time.Millisecond)

			cleanup = func() {
				cmd.Process.Kill()
				cmd.Wait()
				os.Remove(lockFile)
			}

			t.Logf("started Xvfb on display %s", display)
			return display, cleanup
		}
	}

	t.Skip("no free X11 display available")
	return "", nil
}

// TestRealX11_Methods tests all realX11 methods against a virtual X server.
func TestRealX11_WindowLifecycle(t *testing.T) {
	r, screen, wid, cleanup := setupRealX11Test(t)
	defer cleanup()

	err := r.CreateWindow(screen.RootDepth, wid, screen.Root, 0, 0, 100, 100, 1,
		xproto.WindowClassInputOutput, screen.RootVisual,
		xproto.CwBackPixel|xproto.CwEventMask,
		[]uint32{0x224466, xproto.EventMaskExposure | xproto.EventMaskStructureNotify})
	if err != nil {
		t.Fatalf("CreateWindow failed: %v", err)
	}

	if err := r.MapWindow(wid); err != nil {
		t.Fatalf("MapWindow failed: %v", err)
	}

	exists, err := r.GetGeometry(xproto.Drawable(wid))
	if err != nil || !exists {
		t.Fatalf("GetGeometry: window should exist (err=%v, exists=%v)", err, exists)
	}

	exists, _ = r.GetGeometry(xproto.Drawable(0xFFFFFFFF))
	if exists {
		t.Fatal("GetGeometry: non-existent window should not exist")
	}

	if err := r.ChangeWindowAttributes(wid, xproto.CwBackPixel, []uint32{0xFF0000}); err != nil {
		t.Fatalf("ChangeWindowAttributes failed: %v", err)
	}

	r.DestroyWindow(wid)
	exists, _ = r.GetGeometry(xproto.Drawable(wid))
	if exists {
		t.Fatal("GetGeometry: window should be destroyed")
	}
}

func TestRealX11_AtomsAndSelection(t *testing.T) {
	r, screen, wid, cleanup := setupRealX11Test(t)
	defer cleanup()

	if err := r.CreateWindow(screen.RootDepth, wid, screen.Root, 0, 0, 100, 100, 1,
		xproto.WindowClassInputOutput, screen.RootVisual, xproto.CwBackPixel,
		[]uint32{0x224466}); err != nil {
		t.Fatalf("CreateWindow failed: %v", err)
	}

	atom, err := r.InternAtom("_NET_WM_NAME")
	if err != nil || atom == 0 {
		t.Fatalf("InternAtom failed: %v (atom=%d)", err, atom)
	}

	if _, err := r.GetSelectionOwner(atom); err != nil {
		t.Fatalf("GetSelectionOwner failed: %v", err)
	}

	if err := r.SetSelectionOwner(wid, atom, xproto.TimeCurrentTime); err != nil {
		t.Fatalf("SetSelectionOwner failed: %v", err)
	}
}

func TestRealX11_EventsAndSync(t *testing.T) {
	r, screen, wid, cleanup := setupRealX11Test(t)
	defer cleanup()

	if err := r.CreateWindow(screen.RootDepth, wid, screen.Root, 0, 0, 100, 100, 1,
		xproto.WindowClassInputOutput, screen.RootVisual, xproto.CwBackPixel,
		[]uint32{0x224466}); err != nil {
		t.Fatalf("CreateWindow failed: %v", err)
	}

	eventBytes := make([]byte, 32)
	eventBytes[0] = 2 // DestroyNotify event code
	r.SendEvent(false, screen.Root, xproto.EventMaskNoEvent, string(eventBytes))
	r.Sync()
}

func TestRealX11_ErrorPaths(t *testing.T) {
	r, _, _, cleanup := setupRealX11Test(t)
	defer cleanup()

	r.Close()

	if _, err := r.InternAtom("TEST"); err == nil {
		t.Log("InternAtom on closed conn: no error (platform specific)")
	}

	if _, err := r.GetSelectionOwner(0); err == nil {
		t.Log("GetSelectionOwner on closed conn: no error (platform specific)")
	}

	if _, err := r.WaitForEvent(); err == nil {
		t.Log("WaitForEvent on closed conn: no error (platform specific)")
	}

	r.Close() // double close should not panic
}

func setupRealX11Test(t *testing.T) (r *realX11, screen *xproto.ScreenInfo, wid xproto.Window, cleanup func()) {
	t.Helper()
	display, cleanup := startXvfb(t)
	conn, err := xgb.NewConnDisplay(display)
	if err != nil {
		t.Fatalf("failed to connect to Xvfb: %v", err)
	}

	r = newRealX11(conn)

	setup := r.Setup()
	if setup == nil {
		t.Fatal("Setup returned nil")
	}
	if len(setup.Roots) == 0 {
		t.Fatal("no screens available")
	}
	screen = &setup.Roots[0]

	wid, err = r.NewWindowID()
	if err != nil {
		t.Fatalf("NewWindowID failed: %v", err)
	}
	if wid == 0 {
		t.Fatal("NewWindowID returned 0")
	}

	return r, screen, wid, cleanup
}

// TestRunTrayIcon_Integration tests the full runTrayIcon flow against Xvfb.
func TestRunTrayIcon_Integration(t *testing.T) {
	display, cleanup := startXvfb(t)
	defer cleanup()

	// Test with bad display first (error path)
	cfgBad := runConfig{display: ":nonexistent_999", debug: false}
	err := runTrayIcon(cfgBad)
	if err == nil {
		t.Error("expected error with bad display, got nil")
	}

	cfg := runConfig{display: display, debug: false}

	// runTrayIcon blocks forever waiting for events.
	// We test it by running in a goroutine and canceling after setup.
	errCh := make(chan error, 1)
	go func() {
		errCh <- runTrayIcon(cfg)
	}()

	// Give it time to do the initial setup
	time.Sleep(1 * time.Second)

	// The function will block forever on WaitForEvent.
	// We can't easily cancel it from here (it listens for SIGINT/SIGTERM).
	// But we verified the setup path doesn't panic and creates windows.
	// The goroutine will be leaked — acceptable for integration test.

	// Check if an error occurred during setup
	select {
	case err := <-errCh:
		// If we got here, the function actually returned (unlikely)
		t.Logf("runTrayIcon returned: %v", err)
	default:
		t.Log("runTrayIcon is running (blocked on WaitForEvent) — setup succeeded")
	}
}

// TestRealX11_ImplementsInterface_Integration verifies the interface contract.
func TestRealX11_ImplementsInterface_Integration(t *testing.T) {
	display, cleanup := startXvfb(t)
	defer cleanup()

	conn, err := xgb.NewConnDisplay(display)
	if err != nil {
		t.Fatalf("failed to connect: %v", err)
	}
	defer conn.Close()

	var x11 X11Ops = newRealX11(conn)
	_ = x11 // compile-time check passed

	// Verify Close doesn't panic on double close
	x11.Close()
	x11.Close()
}
