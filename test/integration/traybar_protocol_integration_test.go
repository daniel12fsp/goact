//go:build integration

package integration

import (
	"context"
	"fmt"
	"io"
	"os"
	"sync"
	"testing"
	"time"

	module "bar/components"
	"bar/components/traybar"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"

	x11tray "toolkit/displayer/x11/tray"
)

func TestTraybar_X11Protocol_DockRequestRendersIcon(t *testing.T) {
	if os.Getenv("DISPLAY") == "" {
		t.Skip("DISPLAY not set")
	}

	barConn, err := xgb.NewConnDisplay("")
	if err != nil {
		t.Fatalf("connect bar X11: %v", err)
	}
	defer barConn.Close()

	setup := xproto.Setup(barConn)
	if setup == nil || len(setup.Roots) == 0 {
		t.Fatal("no X11 screens")
	}
	screen := setup.Roots[0]

	barWindow, err := xproto.NewWindowId(barConn)
	if err != nil {
		t.Fatalf("alloc bar window: %v", err)
	}

	// Minimal real window to serve as the reparent target for tray icons.
	if err := xproto.CreateWindowChecked(
		barConn,
		screen.RootDepth,
		barWindow,
		screen.Root,
		0, 0,
		800, 30,
		0,
		xproto.WindowClassInputOutput,
		screen.RootVisual,
		xproto.CwBackPixel|xproto.CwEventMask,
		[]uint32{screen.BlackPixel, xproto.EventMaskStructureNotify | xproto.EventMaskSubstructureNotify},
	).Check(); err != nil {
		t.Fatalf("create bar window: %v", err)
	}
	defer func() { _ = xproto.DestroyWindowChecked(barConn, barWindow).Check() }()

	if err := xproto.MapWindowChecked(barConn, barWindow).Check(); err != nil {
		t.Fatalf("map bar window: %v", err)
	}
	barConn.Sync()

	h := &traybarTestHost{barHeight: 30}
	h.window = &traybarTestWindowHandle{win: barWindow, conn: barConn, host: h}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	mod := traybar.New().(*traybar.TraybarModule)
	if err := mod.Configure(traybar.MonitorConfig{ShowOnMonitor: "all", IsPrimary: true, ForceTake: true}); err != nil {
		t.Fatalf("configure traybar: %v", err)
	}

	if err := mod.Start(ctx, h); err != nil {
		t.Fatalf("start traybar: %v", err)
	}
	defer mod.Stop()

	iconConn, err := xgb.NewConnDisplay("")
	if err != nil {
		t.Fatalf("connect icon X11: %v", err)
	}
	defer iconConn.Close()

	// Wait until the tray manager selection has an owner (the tray host's owner window).
	ownerWindow := waitForTraySelectionOwner(t, ctx, iconConn, 0)

	// Start forwarding X11 events from the bar connection to the tray host.
	h.startEventForwarderOnce()

	iconWindow := createAndMapIconWindow(t, iconConn)
	defer func() { _ = xproto.DestroyWindowChecked(iconConn, iconWindow).Check() }()

	sendDockRequest(t, iconConn, ownerWindow, iconWindow)

	// Poll until the icon is docked and traybar renders it.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			t.Fatalf("context done waiting for dock: %v", ctx.Err())
		default:
		}

		tree, err := mod.Render(ctx)
		if err == nil && tree != nil && tree.Root != nil && len(tree.Root.Children) >= 1 {
			// Stronger check: the icon window was reparented into the bar window.
			qt, qErr := xproto.QueryTree(iconConn, iconWindow).Reply()
			if qErr == nil && qt != nil && qt.Parent == barWindow {
				return
			}
		}

		time.Sleep(25 * time.Millisecond)
	}

	// Dump final state for debugging.
	final, _ := mod.Render(context.Background())
	if final == nil || final.Root == nil {
		t.Fatalf("icon was not docked/rendered (nil tree)")
	}
	t.Fatalf("icon was not docked/rendered (children=%d width=%d)", len(final.Root.Children), final.Root.Style.Width)
}

func waitForTraySelectionOwner(t *testing.T, ctx context.Context, conn *xgb.Conn, screenNum int) xproto.Window {
	t.Helper()

	name := fmt.Sprintf(x11tray.SystemTraySelectionFormat, screenNum)
	atom, err := xproto.InternAtom(conn, false, uint16(len(name)), name).Reply()
	if err != nil {
		t.Fatalf("intern tray atom: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			t.Fatalf("context done waiting for tray owner: %v", ctx.Err())
		default:
		}

		reply, err := xproto.GetSelectionOwner(conn, atom.Atom).Reply()
		if err == nil && reply != nil && reply.Owner != 0 {
			return reply.Owner
		}
		time.Sleep(25 * time.Millisecond)
	}

	t.Fatal("timed out waiting for tray selection owner")
	return 0
}

func createAndMapIconWindow(t *testing.T, conn *xgb.Conn) xproto.Window {
	t.Helper()
	setup := xproto.Setup(conn)
	if setup == nil || len(setup.Roots) == 0 {
		t.Fatal("no X11 screens")
	}
	screen := setup.Roots[0]

	win, err := xproto.NewWindowId(conn)
	if err != nil {
		t.Fatalf("alloc icon window: %v", err)
	}

	if err := xproto.CreateWindowChecked(
		conn,
		screen.RootDepth,
		win,
		screen.Root,
		0, 0,
		24, 24,
		1,
		xproto.WindowClassInputOutput,
		screen.RootVisual,
		xproto.CwBackPixel|xproto.CwEventMask,
		[]uint32{0x224466, xproto.EventMaskExposure | xproto.EventMaskStructureNotify},
	).Check(); err != nil {
		t.Fatalf("create icon window: %v", err)
	}

	if err := xproto.MapWindowChecked(conn, win).Check(); err != nil {
		t.Fatalf("map icon window: %v", err)
	}
	conn.Sync()

	return win
}

func sendDockRequest(t *testing.T, conn *xgb.Conn, ownerWindow xproto.Window, iconWindow xproto.Window) {
	t.Helper()

	opcodeAtom, err := xproto.InternAtom(conn, false, uint16(len(x11tray.AtomNetSystemTrayOpcode)), x11tray.AtomNetSystemTrayOpcode).Reply()
	if err != nil {
		t.Fatalf("intern opcode atom: %v", err)
	}

	data := []uint32{0, x11tray.OpcodeRequestDock, uint32(iconWindow), 0, 0}
	ev := xproto.ClientMessageEvent{Format: 32, Window: ownerWindow, Type: opcodeAtom.Atom}
	ev.Data = xproto.ClientMessageDataUnionData32New(data)

	// Match the tray_icon test client behavior: send directly to the owner window.
	xproto.SendEvent(conn, false, ownerWindow, xproto.EventMaskStructureNotify, string(ev.Bytes()))
	conn.Sync()
}

// --- test harness types ---

type traybarTestHost struct {
	window    module.WindowHandle
	barHeight int

	mu      sync.RWMutex
	handler func(xgb.Event) bool

	startOnce sync.Once
}

func (h *traybarTestHost) OpenConfig(string) (io.ReadCloser, error) { return nil, nil }
func (h *traybarTestHost) Subscribe(...module.EventType) <-chan module.Event {
	ch := make(chan module.Event)
	close(ch)
	return ch
}
func (h *traybarTestHost) Schedule(d time.Duration, fn func()) {
	go func() {
		time.Sleep(d)
		fn()
	}()
}
func (h *traybarTestHost) GetWindow() module.WindowHandle { return h.window }
func (h *traybarTestHost) GetBarHeight() int              { return h.barHeight }

func (h *traybarTestHost) setHandler(fn func(xgb.Event) bool) {
	h.mu.Lock()
	h.handler = fn
	h.mu.Unlock()
}

func (h *traybarTestHost) startEventForwarderOnce() {
	h.startOnce.Do(func() {
		h.mu.RLock()
		wh, _ := h.window.(*traybarTestWindowHandle)
		h.mu.RUnlock()
		if wh == nil || wh.conn == nil {
			return
		}

		go func() {
			for {
				ev, err := wh.conn.WaitForEvent()
				if err != nil || ev == nil {
					return
				}
				h.mu.RLock()
				handler := h.handler
				h.mu.RUnlock()
				if handler != nil {
					_ = handler(ev)
				}
			}
		}()
	})
}

type traybarTestWindowHandle struct {
	win  xproto.Window
	conn *xgb.Conn
	host *traybarTestHost
}

func (h *traybarTestWindowHandle) X11Window() xproto.Window { return h.win }
func (h *traybarTestWindowHandle) X11Conn() *xgb.Conn       { return h.conn }
func (h *traybarTestWindowHandle) RegisterTrayEventHandler(fn func(xgb.Event) bool) {
	if h.host != nil {
		h.host.setHandler(fn)
	}
}
