// Package main provides a tray icon test utility.
package main

import (
	"context"
	"encoding/binary"
	"flag"
	"fmt"
	"log"
	"math"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

type trayCtx struct {
	mu    sync.Mutex
	state iconStateData
}

type iconStateData struct {
	window xproto.Window
	docked bool
}

func (c *trayCtx) getWindow() xproto.Window {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state.window
}

func (c *trayCtx) getState() iconStateData {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state
}

func (c *trayCtx) setWindow(w xproto.Window) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.state.window = w
	c.state.docked = false
}

func (c *trayCtx) clearWindow() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.state.window = 0
	c.state.docked = false
}

func (c *trayCtx) setDocked(d bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.state.docked = d
}

type atomCache struct {
	once        sync.Once
	managerAtom xproto.Atom
	trayAtom    xproto.Atom
}

func (a *atomCache) ensure(conn *xgb.Conn) {
	a.once.Do(func() {
		reply, err := xproto.InternAtom(conn, false, safeLen16(atomManager), atomManager).Reply()
		if err != nil {
			log.Printf("handleClientMessage: failed to intern MANAGER: %v", err)
			return
		}
		a.managerAtom = reply.Atom

		trayName := fmt.Sprintf(systemTraySelectionFmt, 0)
		reply2, err2 := xproto.InternAtom(conn, false, safeLen16(trayName), trayName).Reply()
		if err2 != nil {
			log.Printf("handleClientMessage: failed to intern tray selection: %v", err2)
			return
		}
		a.trayAtom = reply2.Atom
		log.Printf("handleClientMessage: cached atoms - MANAGER=%d, tray=%d", a.managerAtom, a.trayAtom)
	})
}

type runConfig struct {
	display string
	debug   bool
}

const (
	atomManager             = "MANAGER"
	atomNetSystemTrayOpcode = "_NET_SYSTEM_TRAY_OPCODE"
	systemTraySelectionFmt  = "_NET_SYSTEM_TRAY_S%d"
	dockSocketPath          = "/tmp/my_bar_tray_dock.sock"
)

const opcodeRequestDock = 0

// safeLen16 converts a string length to uint16, clamping at max value.
func safeLen16(s string) uint16 {
	n := uint(len(s))
	if n > math.MaxUint16 {
		return math.MaxUint16
	}
	return uint16(n)
}

func main() {
	flagDisplay := flag.String("display", "", "X11 display (default: $DISPLAY)")
	flagDebug := flag.Bool("debug", false, "Enable debug logs")
	flag.Parse()

	display := *flagDisplay
	if display == "" {
		display = os.Getenv("DISPLAY")
		if display == "" {
			display = ":0"
		}
	}

	cfg := runConfig{display: display, debug: *flagDebug}

	log.Printf("connecting to display: %s", cfg.display)

	if err := runTrayIcon(cfg); err != nil {
		log.Fatalf("tray icon error: %v", err)
	}
}

func runTrayIcon(cfg runConfig) error {
	conn, err := xgb.NewConnDisplay(cfg.display)
	if err != nil {
		return fmt.Errorf("failed to connect to X11 display %s: %w", cfg.display, err)
	}
	defer conn.Close()

	setup := xproto.Setup(conn)
	if len(setup.Roots) == 0 {
		return fmt.Errorf("no screens available")
	}
	screen := &setup.Roots[0]

	tc := &trayCtx{}

	iconWindow, err := createIconWindow(conn, screen, tc)
	if err != nil {
		return err
	}

	time.Sleep(500 * time.Millisecond)

	setupSystemTray(conn, screen, iconWindow)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Printf("shutting down")
		cancel()
	}()

	go startReDockTicker(ctx, conn, screen, tc)

	return waitForTrayEvents(ctx, cfg, conn, screen, tc)
}

func createIconWindow(conn *xgb.Conn, screen *xproto.ScreenInfo, tc *trayCtx) (xproto.Window, error) {
	iconWindow, err := xproto.NewWindowId(conn)
	if err != nil {
		return 0, fmt.Errorf("failed to create window: %w", err)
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
		return 0, fmt.Errorf("failed to create window: %w", err)
	}

	tc.setWindow(iconWindow)

	err = xproto.MapWindowChecked(conn, iconWindow).Check()
	if err != nil {
		return 0, fmt.Errorf("failed to map window: %w", err)
	}

	log.Printf("icon window created: %d", iconWindow)
	return iconWindow, nil
}

func setupSystemTray(conn *xgb.Conn, screen *xproto.ScreenInfo, iconWindow xproto.Window) {
	trayAtomName := fmt.Sprintf(systemTraySelectionFmt, 0)
	trayAtom, err := xproto.InternAtom(conn, false, safeLen16(trayAtomName), trayAtomName).Reply()
	if err != nil {
		log.Printf("failed to intern tray atom: %v", err)
		return
	}

	currentOwner, err := xproto.GetSelectionOwner(conn, trayAtom.Atom).Reply()
	if err != nil {
		log.Printf("failed to get selection owner: %v", err)
		return
	}

	if currentOwner.Owner == 0 {
		if err := acquireSystemTray(conn, screen, iconWindow); err != nil {
			log.Printf("failed to acquire system tray: %v", err)
		}
	} else {
		log.Printf("system tray already owned by window %d", currentOwner.Owner)
	}

	if err := xproto.ChangeWindowAttributesChecked(
		conn, screen.Root,
		xproto.CwEventMask,
		[]uint32{xproto.EventMaskStructureNotify},
	).Check(); err != nil {
		log.Printf("change window attributes: %v", err)
	}

	sendDockRequestSocket(iconWindow)

	time.Sleep(100 * time.Millisecond)
	sendDockRequestX11(conn, screen, iconWindow)
}

func startReDockTicker(ctx context.Context, conn *xgb.Conn, screen *xproto.ScreenInfo, tc *trayCtx) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			st := tc.getState()
			if st.window == 0 && !st.docked {
				continue
			}
			if st.window != 0 {
				sendDockRequestX11(conn, screen, st.window)
			}
		}
	}
}

func waitForTrayEvents(ctx context.Context, cfg runConfig, conn *xgb.Conn, screen *xproto.ScreenInfo, tc *trayCtx) error {
	atoms := &atomCache{}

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
			handleTrayEvent(ev, cfg, conn, screen, tc, atoms)
		}
	}()

	select {
	case <-ctx.Done():
		w := tc.getWindow()
		if w != 0 {
			xproto.DestroyWindow(conn, w)
		}
		return ctx.Err()
	case err := <-eventChan:
		return err
	}
}

func handleTrayEvent(ev xgb.Event, cfg runConfig, conn *xgb.Conn, screen *xproto.ScreenInfo, tc *trayCtx, atoms *atomCache) {
	if cfg.debug {
		log.Printf("event: %T %+v", ev, ev)
	}

	switch e := ev.(type) {
	case xproto.ExposeEvent:
		handleExpose(e, conn, screen, tc)
	case xproto.DestroyNotifyEvent:
		handleDestroyNotify(e, conn, screen, tc)
	case xproto.ReparentNotifyEvent:
		handleReparentNotify(e, screen, tc)
	case xproto.SelectionClearEvent:
		handleSelectionClear(e, conn, screen, tc)
	case xproto.ClientMessageEvent:
		handleClientMessage(e, conn, screen, tc, atoms)
	}
}

func handleExpose(e xproto.ExposeEvent, conn *xgb.Conn, screen *xproto.ScreenInfo, tc *trayCtx) {
	w := tc.getWindow()
	if w == 0 || e.Window != w || e.Count != 0 {
		return
	}
	log.Printf("window exposed")
	sendDockRequestSocket(w)
	sendDockRequestX11(conn, screen, w)
}

func handleDestroyNotify(e xproto.DestroyNotifyEvent, conn *xgb.Conn, screen *xproto.ScreenInfo, tc *trayCtx) {
	st := tc.getState()
	if e.Window != st.window {
		return
	}
	tc.clearWindow()

	if st.docked {
		log.Printf("icon window %d destroyed (was docked in bar that went away)", st.window)
	} else {
		log.Printf("icon window %d destroyed unexpectedly", st.window)
	}

	newW, err := recreateIconWindow(conn, screen)
	if err != nil {
		log.Printf("failed to recreate icon window: %v", err)
		return
	}
	tc.setWindow(newW)
	log.Printf("icon window recreated: %d", newW)
	time.Sleep(100 * time.Millisecond)
	sendDockRequestSocket(newW)
	sendDockRequestX11(conn, screen, newW)
}

func handleReparentNotify(e xproto.ReparentNotifyEvent, screen *xproto.ScreenInfo, tc *trayCtx) {
	w := tc.getWindow()
	if w == 0 || e.Window != w {
		return
	}
	if e.Parent == screen.Root {
		log.Printf("icon window %d reparented back to root (undocked)", w)
		tc.setDocked(false)
	} else {
		log.Printf("icon window %d reparented (docked into window %d)", w, e.Parent)
		tc.setDocked(true)
	}
}

func handleSelectionClear(e xproto.SelectionClearEvent, conn *xgb.Conn, screen *xproto.ScreenInfo, tc *trayCtx) {
	log.Printf("selection clear: selection=%d, owner=%d", e.Selection, e.Owner)
	w := tc.getWindow()
	if w != 0 {
		sendDockRequestX11(conn, screen, w)
	}
}

func handleClientMessage(ev xproto.ClientMessageEvent, conn *xgb.Conn, screen *xproto.ScreenInfo, tc *trayCtx, atoms *atomCache) {
	atoms.ensure(conn)

	data := ev.Data.Data32

	log.Printf("handleClientMessage: window=%d type=%d expected_mgr=%d expected_tray=%d data[0]=%d data[1]=%d data[2]=%d",
		ev.Window, ev.Type, atoms.managerAtom, atoms.trayAtom, data[0], data[1], data[2])

	if atoms.managerAtom == 0 || atoms.trayAtom == 0 {
		return
	}

	if ev.Type != atoms.managerAtom {
		return
	}

	// data[0] = timestamp, data[1] = selection atom, data[2] = owner window
	if data[1] != uint32(atoms.trayAtom) {
		log.Printf("handleClientMessage: ignoring MANAGER for different selection (got %d, want %d)", data[1], atoms.trayAtom)
		return
	}

	newOwner := xproto.Window(data[2])
	log.Printf("MANAGER message for system tray detected, new owner=%d, releasing our selection", newOwner)

	if err := xproto.SetSelectionOwnerChecked(conn, 0, atoms.trayAtom, xproto.TimeCurrentTime).Check(); err != nil {
		log.Printf("set selection owner (clear): %v", err)
	}
	conn.Sync()

	tc.setDocked(false)
	w := tc.getWindow()

	if w == 0 {
		var err error
		w, err = recreateIconWindow(conn, screen)
		if err != nil {
			log.Printf("failed to recreate icon window on MANAGER: %v", err)
			return
		}
		tc.setWindow(w)
		log.Printf("icon window recreated on MANAGER: %d", w)
		time.Sleep(100 * time.Millisecond)
	}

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
		if err := conn.Close(); err != nil {
			log.Printf("socket close: %v", err)
		}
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

func sendDockRequestX11(conn *xgb.Conn, _ *xproto.ScreenInfo, iconWindow xproto.Window) {
	trayAtomName := fmt.Sprintf(systemTraySelectionFmt, 0)
	trayAtom, err := xproto.InternAtom(conn, false, safeLen16(trayAtomName), trayAtomName).Reply()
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

	opcodeAtom, err := xproto.InternAtom(conn, false, safeLen16(atomNetSystemTrayOpcode), atomNetSystemTrayOpcode).Reply()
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
		xproto.CwBackPixel|xproto.CwEventMask,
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
	trayAtom, err := xproto.InternAtom(conn, false, safeLen16(trayAtomName), trayAtomName).Reply()
	if err != nil {
		return fmt.Errorf("failed to intern tray atom: %w", err)
	}

	managerAtom, err := xproto.InternAtom(conn, false, safeLen16(atomManager), atomManager).Reply()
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
