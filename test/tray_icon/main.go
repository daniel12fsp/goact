package main

import (
	"context"
	"encoding/binary"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

//nolint:gochecknoglobals // CLI flags are process-level configuration
var (
	flagDisplay = flag.String("display", "", "X11 display (default: $DISPLAY)")
	flagDebug   = flag.Bool("debug", false, "Enable debug logs")
)

// iconState holds the mutable icon window state, protected by iconMu.
var (
	iconMu    sync.Mutex
	iconState = iconStateData{}
)

type iconStateData struct {
	window xproto.Window
	docked bool
}

const (
	atomManager             = "MANAGER"
	atomNetSystemTrayOpcode = "_NET_SYSTEM_TRAY_OPCODE"
	systemTraySelectionFmt  = "_NET_SYSTEM_TRAY_S%d"
	dockSocketPath          = "/tmp/my_bar_tray_dock.sock"
)

const (
	opcodeRequestDock = 0
)

// Cached atoms populated on first MANAGER message receipt.
var (
	managerAtomOnce    sync.Once
	cachedManagerAtom  xproto.Atom
	cachedTrayAtom     xproto.Atom
)

func main() {
	flag.Parse()

	display := *flagDisplay
	if display == "" {
		display = os.Getenv("DISPLAY")
		if display == "" {
			display = ":0"
		}
	}

	log.Printf("connecting to display: %s", display)

	if err := runTrayIcon(display); err != nil {
		log.Fatalf("tray icon error: %v", err)
	}
}

//nolint:gocyclo // startup + event loop intentionally handles multiple independent paths
func runTrayIcon(display string) error {
	conn, err := xgb.NewConnDisplay(display)
	if err != nil {
		return fmt.Errorf("failed to connect to X11 display %s: %w", display, err)
	}
	defer conn.Close()

	setup := xproto.Setup(conn)
	if len(setup.Roots) == 0 {
		return fmt.Errorf("no screens available")
	}
	screen := &setup.Roots[0]

	iconWindow, err := xproto.NewWindowId(conn)
	if err != nil {
		return fmt.Errorf("failed to create window: %w", err)
	}

	size := uint16(24)
	err = xproto.CreateWindowChecked(
		conn,
		screen.RootDepth,
		iconWindow,
		screen.Root,
		0, 0,
		size, size,
		1,
		xproto.WindowClassInputOutput,
		screen.RootVisual,
		xproto.CwBackPixel|xproto.CwEventMask,
		[]uint32{0x224466, xproto.EventMaskExposure | xproto.EventMaskButtonPress | xproto.EventMaskStructureNotify},
	).Check()
	if err != nil {
		return fmt.Errorf("failed to create window: %w", err)
	}

	iconMu.Lock()
	iconState.window = iconWindow
	iconState.docked = false
	iconMu.Unlock()

	err = xproto.MapWindowChecked(conn, iconWindow).Check()
	if err != nil {
		return fmt.Errorf("failed to map window: %w", err)
	}

	log.Printf("icon window created: %d", iconWindow)

	time.Sleep(500 * time.Millisecond)

	trayAtomName := fmt.Sprintf(systemTraySelectionFmt, 0)
	trayAtom, err := xproto.InternAtom(conn, false, uint16(len(trayAtomName)), trayAtomName).Reply()
	if err != nil {
		log.Printf("failed to intern tray atom: %v", err)
		return nil
	}

	currentOwner, err := xproto.GetSelectionOwner(conn, trayAtom.Atom).Reply()
	if err != nil {
		log.Printf("failed to get selection owner: %v", err)
		return nil
	}

	// If another tray already owns the selection, do NOT acquire it —
	// just send dock requests to the existing owner.
	if currentOwner.Owner == 0 {
		err = acquireSystemTray(conn, screen, iconWindow)
		if err != nil {
			log.Printf("failed to acquire system tray: %v", err)
		}
	} else {
		log.Printf("system tray already owned by window %d", currentOwner.Owner)
	}

	// Select StructureNotify on the root window so we receive MANAGER
	// ClientMessage announcements when another tray wants to take over.
	_ = xproto.ChangeWindowAttributesChecked(
		conn, screen.Root,
		xproto.CwEventMask,
		[]uint32{xproto.EventMaskStructureNotify},
	).Check()

	sendDockRequestSocket(iconWindow)

	time.Sleep(100 * time.Millisecond)
	sendDockRequestX11(conn, screen, iconWindow)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Printf("shutting down")
		cancel()
	}()

	// Periodically re-check the selection owner and re-dock if it changed.
	// If our window was destroyed (e.g. bar crashed while we were docked),
	// recreate it before sending the dock request.
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				iconMu.Lock()
				w := iconState.window
				docked := iconState.docked
				iconMu.Unlock()
				// If our window was destroyed while docked, don't keep
				// sending stale requests — wait for the MANAGER handler
				// or DestroyNotify to recreate it.
				if w == 0 && !docked {
					continue
				}
				if w != 0 {
					sendDockRequestX11(conn, screen, w)
				}
			}
		}
	}()

	return waitForTrayEvents(ctx, conn, screen, iconWindow)
}

func waitForTrayEvents(ctx context.Context, conn *xgb.Conn, screen *xproto.ScreenInfo, iconWindow xproto.Window) error {
	eventChan := make(chan error, 1)
	go func() {
		for {
			ev, err := conn.WaitForEvent()
			if err != nil {
				eventChan <- err
				return
			}
			if ev == nil {
				continue
			}
			handleTrayEvent(ev, conn, screen)
		}
	}()

	select {
	case <-ctx.Done():
		iconMu.Lock()
		w := iconState.window
		iconMu.Unlock()
		if w != 0 {
			xproto.DestroyWindow(conn, w)
		}
		return ctx.Err()
	case err := <-eventChan:
		return err
	}
}

func handleTrayEvent(ev xgb.Event, conn *xgb.Conn, screen *xproto.ScreenInfo) {
	if *flagDebug {
		log.Printf("event: %T %+v", ev, ev)
	}

	switch e := ev.(type) {
	case xproto.ExposeEvent:
		iconMu.Lock()
		w := iconState.window
		iconMu.Unlock()
		if w != 0 && e.Window == w && e.Count == 0 {
			log.Printf("window exposed")
			sendDockRequestSocket(w)
			sendDockRequestX11(conn, screen, w)
		}
	case xproto.DestroyNotifyEvent:
		iconMu.Lock()
		oldW := iconState.window
		wasDocked := iconState.docked
		if e.Window == oldW {
			iconState.window = 0
			iconState.docked = false
		}
		iconMu.Unlock()
		if e.Window == oldW {
			if wasDocked {
				log.Printf("icon window %d destroyed (was docked in bar that went away)", oldW)
			} else {
				log.Printf("icon window %d destroyed unexpectedly", oldW)
			}
			// Recreate the window and re-dock.
			newW, err := recreateIconWindow(conn, screen)
			if err != nil {
				log.Printf("failed to recreate icon window: %v", err)
				return
			}
			iconMu.Lock()
			iconState.window = newW
			iconState.docked = false
			iconMu.Unlock()
			log.Printf("icon window recreated: %d", newW)
			time.Sleep(100 * time.Millisecond)
			sendDockRequestSocket(newW)
			sendDockRequestX11(conn, screen, newW)
		}
	case xproto.ReparentNotifyEvent:
		iconMu.Lock()
		w := iconState.window
		iconMu.Unlock()
		if w != 0 && e.Window == w {
			if e.Parent == screen.Root {
				log.Printf("icon window %d reparented back to root (undocked)", w)
				iconMu.Lock()
				iconState.docked = false
				iconMu.Unlock()
			} else {
				log.Printf("icon window %d reparented (docked into window %d)", w, e.Parent)
				iconMu.Lock()
				iconState.docked = true
				iconMu.Unlock()
			}
		}
	case xproto.SelectionClearEvent:
		log.Printf("selection clear: selection=%d, owner=%d", e.Selection, e.Owner)
		// Another tray took the selection. Release our ownership
		// and just send a dock request to the new owner.
		iconMu.Lock()
		w := iconState.window
		iconMu.Unlock()
		if w != 0 {
			sendDockRequestX11(conn, screen, w)
		}
	case xproto.ClientMessageEvent:
		// MANAGER messages announcing a new system tray are sent to
		// the root window via SendEvent. We selected StructureNotify
		// on root, so we receive them as ClientMessage events with
		// Window == screen.Root.
		handleClientMessage(e, conn, screen)
	}
}

func handleClientMessage(ev xproto.ClientMessageEvent, conn *xgb.Conn, screen *xproto.ScreenInfo) {
	data := ev.Data.Data32

	// Intern these once and cache for the process lifetime.
	managerAtomOnce.Do(func() {
		reply, err := xproto.InternAtom(conn, false, uint16(len(atomManager)), atomManager).Reply()
		if err != nil {
			log.Printf("handleClientMessage: failed to intern MANAGER: %v", err)
			return
		}
		cachedManagerAtom = reply.Atom

		trayName := fmt.Sprintf(systemTraySelectionFmt, 0)
		reply2, err2 := xproto.InternAtom(conn, false, uint16(len(trayName)), trayName).Reply()
		if err2 != nil {
			log.Printf("handleClientMessage: failed to intern tray selection: %v", err2)
			return
		}
		cachedTrayAtom = reply2.Atom
		log.Printf("handleClientMessage: cached atoms - MANAGER=%d, tray=%d", cachedManagerAtom, cachedTrayAtom)
	})

	log.Printf("handleClientMessage: window=%d type=%d expected_mgr=%d expected_tray=%d data[0]=%d data[1]=%d data[2]=%d",
		ev.Window, ev.Type, cachedManagerAtom, cachedTrayAtom, data[0], data[1], data[2])

	if cachedManagerAtom == 0 || cachedTrayAtom == 0 {
		return
	}

	if ev.Type != cachedManagerAtom {
		return
	}

	// data[0] = timestamp, data[1] = selection atom, data[2] = owner window
	if data[1] != uint32(cachedTrayAtom) {
		log.Printf("handleClientMessage: ignoring MANAGER for different selection (got %d, want %d)", data[1], cachedTrayAtom)
		return
	}

	newOwner := xproto.Window(data[2])
	log.Printf("MANAGER message for system tray detected, new owner=%d, releasing our selection", newOwner)

	// Release our selection ownership so the new tray can acquire it.
	_ = xproto.SetSelectionOwnerChecked(conn, 0, cachedTrayAtom, xproto.TimeCurrentTime).Check()
	conn.Sync()

	// If our current window was destroyed (e.g. bar crashed while we were
	// docked), recreate before sending the dock request.
	iconMu.Lock()
	w := iconState.window
	iconState.docked = false
	iconMu.Unlock()

	if w == 0 {
		var err error
		w, err = recreateIconWindow(conn, screen)
		if err != nil {
			log.Printf("failed to recreate icon window on MANAGER: %v", err)
			return
		}
		iconMu.Lock()
		iconState.window = w
		iconMu.Unlock()
		log.Printf("icon window recreated on MANAGER: %d", w)
		time.Sleep(100 * time.Millisecond)
	}

	// Send a dock request to the new owner.
	sendDockRequestX11(conn, screen, w)
}

func sendDockRequestSocket(iconWindow xproto.Window) {
	conn, err := net.DialUnix("unix", nil, &net.UnixAddr{
		Name: dockSocketPath,
		Net:  "unix",
	})
	if err != nil {
		log.Printf("socket dial failed (continuing without): %v", err)
		return
	}
	defer func() {
		_ = conn.Close()
	}()

	var buf [4]byte
	binary.BigEndian.PutUint32(buf[:], uint32(iconWindow))

	_, err = conn.Write(buf[:])
	if err != nil {
		log.Printf("socket write failed: %v", err)
		return
	}

	log.Printf("dock request sent via socket: window=%d", iconWindow)
}

func sendDockRequestX11(conn *xgb.Conn, screen *xproto.ScreenInfo, iconWindow xproto.Window) {
	trayAtomName := fmt.Sprintf(systemTraySelectionFmt, 0)
	trayAtom, err := xproto.InternAtom(conn, false, uint16(len(trayAtomName)), trayAtomName).Reply()
	if err != nil {
		log.Printf("intern tray atom: %v", err)
		return
	}

	currentOwner, err := xproto.GetSelectionOwner(conn, trayAtom.Atom).Reply()
	if err != nil {
		log.Printf("get selection owner: %v", err)
		return
	}

	if currentOwner.Owner == 0 {
		log.Printf("no system tray owner found")
		return
	}

	log.Printf("sending dock request via X11 to: %d", currentOwner.Owner)

	opcodeAtom, err := xproto.InternAtom(conn, false, uint16(len(atomNetSystemTrayOpcode)), atomNetSystemTrayOpcode).Reply()
	if err != nil {
		log.Printf("intern opcode atom: %v", err)
		return
	}

	log.Printf("tray_icon: opcodeAtom value = %d", opcodeAtom.Atom)

	data := []uint32{0, opcodeRequestDock, uint32(iconWindow), 0, 0}

	ev := xproto.ClientMessageEvent{
		Format: 32,
		Window: currentOwner.Owner,
		Type:   opcodeAtom.Atom,
	}
	ev.Data = xproto.ClientMessageDataUnionData32New(data)

	xproto.SendEvent(conn, false, currentOwner.Owner, xproto.EventMaskStructureNotify, string(ev.Bytes()))
	conn.Sync()

	log.Printf("X11 dock request sent")
}

// recreateIconWindow creates a new icon window and maps it.
// Screen.Root is the initial parent; the tray host will reparent it.
func recreateIconWindow(conn *xgb.Conn, screen *xproto.ScreenInfo) (xproto.Window, error) {
	newWindow, err := xproto.NewWindowId(conn)
	if err != nil {
		return 0, fmt.Errorf("failed to allocate window ID: %w", err)
	}

	size := uint16(24)
	err = xproto.CreateWindowChecked(
		conn,
		screen.RootDepth,
		newWindow,
		screen.Root,
		0, 0,
		size, size,
		1,
		xproto.WindowClassInputOutput,
		screen.RootVisual,
		xproto.CwBackPixel | xproto.CwEventMask,
		[]uint32{0x224466, xproto.EventMaskExposure | xproto.EventMaskButtonPress | xproto.EventMaskStructureNotify},
	).Check()
	if err != nil {
		return 0, fmt.Errorf("failed to create window: %w", err)
	}

	if err := xproto.MapWindowChecked(conn, newWindow).Check(); err != nil {
		xproto.DestroyWindow(conn, newWindow)
		return 0, fmt.Errorf("failed to map window: %w", err)
	}

	return newWindow, nil
}

func acquireSystemTray(conn *xgb.Conn, screen *xproto.ScreenInfo, window xproto.Window) error {
	trayAtomName := fmt.Sprintf(systemTraySelectionFmt, 0)
	trayAtom, err := xproto.InternAtom(conn, false, uint16(len(trayAtomName)), trayAtomName).Reply()
	if err != nil {
		return fmt.Errorf("failed to intern tray atom: %w", err)
	}

	managerAtom, err := xproto.InternAtom(conn, false, uint16(len(atomManager)), atomManager).Reply()
	if err != nil {
		return fmt.Errorf("failed to intern manager atom: %w", err)
	}

	currentOwner, err := xproto.GetSelectionOwner(conn, trayAtom.Atom).Reply()
	if err != nil {
		return fmt.Errorf("failed to get selection owner: %w", err)
	}

	if currentOwner.Owner != 0 && currentOwner.Owner != window {
		return fmt.Errorf("selection already owned by window %d", currentOwner.Owner)
	}

	err = xproto.SetSelectionOwnerChecked(conn, window, trayAtom.Atom, xproto.TimeCurrentTime).Check()
	if err != nil {
		return fmt.Errorf("failed to set selection owner: %w", err)
	}

	data := []uint32{
		uint32(xproto.TimeCurrentTime),
		uint32(trayAtom.Atom),
		uint32(window),
		0, 0,
	}

	ev := xproto.ClientMessageEvent{
		Format: 32,
		Window: screen.Root,
		Type:   managerAtom.Atom,
	}
	ev.Data = xproto.ClientMessageDataUnionData32New(data)

	xproto.SendEvent(conn, false, screen.Root, xproto.EventMaskStructureNotify, string(ev.Bytes()))
	conn.Sync()

	log.Printf("acquired system tray selection: %d", window)
	return nil
}
