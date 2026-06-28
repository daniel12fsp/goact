//go:build !nox11

package tray

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	xgb "github.com/BurntSushi/xgb"
	"github.com/BurntSushi/xgb/xproto"

	"toolkit/core"
	"toolkit/testkit"
)

func TestHostDockAndRestartAdoptUnderXvfb(t *testing.T) {
	xh := testkit.NewXvfbHarness(testkit.XvfbPolicyXvfbOnly)
	if err := xh.Start(); err != nil {
		if errors.Is(err, testkit.ErrXvfbUnavailable) {
			t.Skip("Xvfb not available on PATH; skipping tray recovery integration test")
		}
		t.Fatalf("XvfbHarness.Start: %v", err)
	}
	defer xh.Close()
	t.Setenv("DISPLAY", xh.Display())

	barConn := connectTrayTestX11(t)
	defer barConn.Close()
	itemConn := connectTrayTestX11(t)
	defer itemConn.Close()
	setup := xproto.Setup(barConn)
	screen := &setup.Roots[0]

	bar1 := createTrayTestWindow(t, barConn, screen, 300, 36)

	host1 := NewHost(16, 0, 36)
	host1.SetDiagnostics(true)
	if err := host1.Start(uintptr(bar1)); err != nil {
		t.Fatalf("host1.Start: %v", err)
	}
	itemSetup := xproto.Setup(itemConn)
	item := createTrayTestItem(t, itemConn, &itemSetup.Roots[0], "fake-tray")

	sendTrayDockRequest(t, itemConn, host1.ownerWindow, host1.atoms[AtomNetSystemTrayOpcode], item)
	waitForTrayActive(t, host1)
	icons1 := host1.Icons()
	if got := len(icons1); got != 1 {
		t.Fatalf("host1 icons = %d, want 1", got)
	}
	if len(icons1[0].Pixels) == 0 {
		t.Fatal("host1 icon pixels are empty")
	}

	if err := host1.Stop(); err != nil {
		t.Fatalf("host1.Stop: %v", err)
	}
	if err := xproto.ReparentWindowChecked(itemConn, item, screen.Root, 0, 0).Check(); err != nil {
		t.Fatalf("ReparentWindow item to root: %v", err)
	}
	itemConn.Sync()
	if err := xproto.DestroyWindowChecked(barConn, bar1).Check(); err != nil {
		t.Fatalf("DestroyWindow bar1: %v", err)
	}
	barConn.Sync()
	waitForRootChild(t, itemConn, screen.Root, item)

	bar2 := createTrayTestWindow(t, barConn, screen, 300, 36)
	host2 := NewHost(16, 0, 36)
	host2.SetDiagnostics(true)
	if err := host2.Start(uintptr(bar2)); err != nil {
		t.Fatalf("host2.Start: %v", err)
	}
	defer host2.Stop()

	waitForTrayActive(t, host2)
	icons := host2.Icons()
	if len(icons) != 1 {
		t.Fatalf("host2 icons = %d, want 1", len(icons))
	}
	if icons[0].Name != "fake-tray" {
		t.Fatalf("adopted icon name = %q, want fake-tray", icons[0].Name)
	}
	if len(icons[0].Pixels) == 0 {
		t.Fatal("adopted icon pixels are empty")
	}
	waitForWindowViewable(t, itemConn, item)
}

func TestHostStopReleasesSelectionUnderXvfb(t *testing.T) {
	xh := testkit.NewXvfbHarness(testkit.XvfbPolicyXvfbOnly)
	if err := xh.Start(); err != nil {
		if errors.Is(err, testkit.ErrXvfbUnavailable) {
			t.Skip("Xvfb not available on PATH; skipping tray release integration test")
		}
		t.Fatalf("XvfbHarness.Start: %v", err)
	}
	defer xh.Close()
	t.Setenv("DISPLAY", xh.Display())

	barConn := connectTrayTestX11(t)
	defer barConn.Close()
	setup := xproto.Setup(barConn)
	screen := &setup.Roots[0]
	bar := createTrayTestWindow(t, barConn, screen, 300, 36)

	var diagnostics bytes.Buffer
	host := NewHost(16, 0, 36)
	host.SetDiagnosticWriter(&diagnostics)
	if err := host.Start(uintptr(bar)); err != nil {
		t.Fatalf("host.Start: %v", err)
	}
	trayAtom := host.trayAtom
	ownerWindow := host.ownerWindow
	if owner := traySelectionOwner(t, barConn, trayAtom); owner != ownerWindow {
		t.Fatalf("selection owner before Stop = %d, want %d", owner, ownerWindow)
	}

	if err := host.Stop(); err != nil {
		t.Fatalf("host.Stop: %v", err)
	}
	if owner := traySelectionOwner(t, barConn, trayAtom); owner != 0 {
		t.Fatalf("selection owner after Stop = %d, want 0", owner)
	}
	if !strings.Contains(diagnostics.String(), "operation=tray_stop_release_selection") {
		t.Fatalf("missing release diagnostic; output=%q", diagnostics.String())
	}
}

func TestHostRecoveryNoCandidatesScansAllAttemptsUnderXvfb(t *testing.T) {
	xh := testkit.NewXvfbHarness(testkit.XvfbPolicyXvfbOnly)
	if err := xh.Start(); err != nil {
		if errors.Is(err, testkit.ErrXvfbUnavailable) {
			t.Skip("Xvfb not available on PATH; skipping tray recovery integration test")
		}
		t.Fatalf("XvfbHarness.Start: %v", err)
	}
	defer xh.Close()
	t.Setenv("DISPLAY", xh.Display())

	barConn := connectTrayTestX11(t)
	defer barConn.Close()
	setup := xproto.Setup(barConn)
	screen := &setup.Roots[0]
	bar := createTrayTestWindow(t, barConn, screen, 300, 36)

	var diagnostics bytes.Buffer
	host := NewHost(16, 0, 36)
	host.SetDiagnosticWriter(&diagnostics)
	if err := host.Start(uintptr(bar)); err != nil {
		t.Fatalf("host.Start: %v", err)
	}
	defer host.Stop()

	out := diagnostics.String()
	if got := strings.Count(out, "operation=tray_recovery_scan"); got != core.DefaultTrayRecoveryAttempts {
		t.Fatalf("recovery scan diagnostics = %d, want %d; output=%q", got, core.DefaultTrayRecoveryAttempts, out)
	}
	wantComplete := "operation=tray_recovery_complete severity=info result=no_candidates attempt=5"
	if !strings.Contains(out, wantComplete) {
		t.Fatalf("missing final no_candidates diagnostic %q; output=%q", wantComplete, out)
	}
}

func TestHostRestartAdoptsItemThatAppearsDuringRecoveryUnderXvfb(t *testing.T) {
	xh := testkit.NewXvfbHarness(testkit.XvfbPolicyXvfbOnly)
	if err := xh.Start(); err != nil {
		if errors.Is(err, testkit.ErrXvfbUnavailable) {
			t.Skip("Xvfb not available on PATH; skipping delayed tray recovery integration test")
		}
		t.Fatalf("XvfbHarness.Start: %v", err)
	}
	defer xh.Close()
	t.Setenv("DISPLAY", xh.Display())

	barConn := connectTrayTestX11(t)
	defer barConn.Close()
	itemConn := connectTrayTestX11(t)
	defer itemConn.Close()
	setup := xproto.Setup(barConn)
	screen := &setup.Roots[0]

	bar1 := createTrayTestWindow(t, barConn, screen, 300, 36)
	host1 := NewHost(16, 0, 36)
	if err := host1.Start(uintptr(bar1)); err != nil {
		t.Fatalf("host1.Start: %v", err)
	}
	itemSetup := xproto.Setup(itemConn)
	item := createTrayTestItem(t, itemConn, &itemSetup.Roots[0], "delayed-tray")
	sendTrayDockRequest(t, itemConn, host1.ownerWindow, host1.atoms[AtomNetSystemTrayOpcode], item)
	waitForTrayActive(t, host1)

	if err := host1.Stop(); err != nil {
		t.Fatalf("host1.Stop: %v", err)
	}

	bar2 := createTrayTestWindow(t, barConn, screen, 300, 36)
	reparentDone := make(chan error, 1)
	go func() {
		time.Sleep(75 * time.Millisecond)
		if err := xproto.ReparentWindowChecked(itemConn, item, screen.Root, 0, 0).Check(); err != nil {
			reparentDone <- err
			return
		}
		itemConn.Sync()
		if err := xproto.DestroyWindowChecked(barConn, bar1).Check(); err != nil {
			reparentDone <- err
			return
		}
		barConn.Sync()
		reparentDone <- nil
	}()

	host2 := NewHost(16, 0, 36)
	if err := host2.Start(uintptr(bar2)); err != nil {
		t.Fatalf("host2.Start: %v", err)
	}
	defer host2.Stop()

	if err := <-reparentDone; err != nil {
		t.Fatalf("delayed root reparent: %v", err)
	}
	waitForTrayActive(t, host2)
	icons := host2.Icons()
	if len(icons) != 1 {
		t.Fatalf("host2 icons = %d, want 1", len(icons))
	}
	if icons[0].Name != "delayed-tray" {
		t.Fatalf("adopted icon name = %q, want delayed-tray", icons[0].Name)
	}
	waitForWindowViewable(t, itemConn, item)
}

func connectTrayTestX11(t *testing.T) *xgb.Conn {
	t.Helper()

	conn, err := xgb.NewConnDisplay("")
	if err != nil {
		t.Fatalf("xgb.NewConnDisplay: %v", err)
	}
	return conn
}

func createTrayTestWindow(t *testing.T, conn *xgb.Conn, screen *xproto.ScreenInfo, width, height uint16) xproto.Window {
	t.Helper()

	win, err := xproto.NewWindowId(conn)
	if err != nil {
		t.Fatalf("NewWindowId: %v", err)
	}
	if err := xproto.CreateWindowChecked(
		conn,
		screen.RootDepth,
		win,
		screen.Root,
		0, 0,
		width, height,
		0,
		xproto.WindowClassInputOutput,
		screen.RootVisual,
		xproto.CwEventMask,
		[]uint32{xproto.EventMaskStructureNotify | xproto.EventMaskPropertyChange},
	).Check(); err != nil {
		t.Fatalf("CreateWindow: %v", err)
	}
	if err := xproto.MapWindowChecked(conn, win).Check(); err != nil {
		t.Fatalf("MapWindow: %v", err)
	}
	conn.Sync()
	return win
}

func createTrayTestItem(t *testing.T, conn *xgb.Conn, screen *xproto.ScreenInfo, name string) xproto.Window {
	t.Helper()

	win := createTrayTestWindow(t, conn, screen, 16, 16)
	xembedInfo := internTrayTestAtom(t, conn, AtomXEmbedInfo)
	wmClass := internTrayTestAtom(t, conn, AtomWMClass)

	data := make([]byte, 8)
	xgb.Put32(data[0:], XEmbedVersion)
	xgb.Put32(data[4:], XEmbedMappedFlag)
	if err := xproto.ChangePropertyChecked(conn, xproto.PropModeReplace, win, xembedInfo, xembedInfo, 32, 2, data).Check(); err != nil {
		t.Fatalf("ChangeProperty _XEMBED_INFO: %v", err)
	}
	classData := []byte(name)
	if err := xproto.ChangePropertyChecked(conn, xproto.PropModeReplace, win, wmClass, xproto.AtomString, 8, uint32(len(classData)), classData).Check(); err != nil {
		t.Fatalf("ChangeProperty WM_CLASS: %v", err)
	}
	conn.Sync()
	return win
}

func internTrayTestAtom(t *testing.T, conn *xgb.Conn, name string) xproto.Atom {
	t.Helper()

	reply, err := xproto.InternAtom(conn, false, uint16(len(name)), name).Reply()
	if err != nil {
		t.Fatalf("InternAtom(%q): %v", name, err)
	}
	return reply.Atom
}

func sendTrayDockRequest(t *testing.T, conn *xgb.Conn, owner xproto.Window, opcodeAtom xproto.Atom, item xproto.Window) {
	t.Helper()

	data := xproto.ClientMessageDataUnionData32New([]uint32{
		uint32(xproto.TimeCurrentTime),
		OpcodeRequestDock,
		uint32(item),
		0,
		0,
	})
	ev := xproto.ClientMessageEvent{
		Format: 32,
		Window: owner,
		Type:   opcodeAtom,
		Data:   data,
	}
	if err := xproto.SendEventChecked(conn, false, owner, xproto.EventMaskNoEvent, string(ev.Bytes())).Check(); err != nil {
		t.Fatalf("SendEvent REQUEST_DOCK: %v", err)
	}
	conn.Sync()
}

func traySelectionOwner(t *testing.T, conn *xgb.Conn, trayAtom xproto.Atom) xproto.Window {
	t.Helper()

	reply, err := xproto.GetSelectionOwner(conn, trayAtom).Reply()
	if err != nil {
		t.Fatalf("GetSelectionOwner: %v", err)
	}
	return reply.Owner
}

func waitForTrayActive(t *testing.T, host *Host) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if got := host.State(); got == core.TrayStateActive {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("tray state = %s, want %s", host.State(), core.TrayStateActive)
}

func waitForRootChild(t *testing.T, conn *xgb.Conn, root, child xproto.Window) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		tree, err := xproto.QueryTree(conn, root).Reply()
		if err != nil {
			t.Fatalf("QueryTree: %v", err)
		}
		for _, candidate := range tree.Children {
			if candidate == child {
				return
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("window %d was not reparented to root %d", child, root)
}

func waitForWindowViewable(t *testing.T, conn *xgb.Conn, window xproto.Window) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		attrs, err := xproto.GetWindowAttributes(conn, window).Reply()
		if err != nil {
			t.Fatalf("GetWindowAttributes: %v", err)
		}
		if attrs.MapState == xproto.MapStateViewable {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("window %d map state is not viewable", window)
}
