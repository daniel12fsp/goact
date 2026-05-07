// Package main provides a tray icon test utility.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math"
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

func (a *atomCache) ensure(x11 X11Ops) {
	a.once.Do(func() {
		var err error
		a.managerAtom, err = x11.InternAtom(atomManager)
		if err != nil {
			log.Printf("handleClientMessage: failed to intern MANAGER: %v", err)
			return
		}

		trayName := fmt.Sprintf(systemTraySelectionFmt, 0)
		a.trayAtom, err = x11.InternAtom(trayName)
		if err != nil {
			log.Printf("handleClientMessage: failed to intern tray selection: %v", err)
			return
		}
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
	dockSocketPath          = "/tmp/ui_toolkit_tray_dock.sock"
)

// dockSocketPathVar is the runtime path used for dock socket connections.
// Exported as a var so tests can override it.
var dockSocketPathVar = dockSocketPath

const opcodeRequestDock = 0

// safeLen16 converts a string length to uint16, clamping at max value.
func safeLen16(s string) uint16 {
	n := uint(len(s))
	if n > math.MaxUint16 {
		return math.MaxUint16
	}
	return uint16(n)
}

// osExit is os.Exit; exported as a var so tests can override it.
var osExit = os.Exit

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
		log.Printf("tray icon error: %v", err)
		osExit(1)
	}
}

var newX11DisplayConn = xgb.NewConnDisplay

// newX11FromConn creates an X11Ops from an xgb connection.
// Exported as a var so tests can inject mock X11 implementations.
var newX11FromConn = func(conn *xgb.Conn) X11Ops { return newRealX11(conn) }

func runTrayIcon(cfg runConfig) error {
	conn, err := newX11DisplayConn(cfg.display)
	if err != nil {
		return fmt.Errorf("failed to connect to X11 display %s: %w", cfg.display, err)
	}

	x11 := newX11FromConn(conn)
	setup := x11.Setup()
	if len(setup.Roots) == 0 {
		conn.Close()
		return fmt.Errorf("no screens available")
	}

	env := &TrayEnv{
		X11:    x11,
		Dock:   newRealDockSender(),
		Screen: &setup.Roots[0],
	}

	defer conn.Close()
	return runTrayIconWithEnv(cfg, env)
}

// runTrayIconWithEnv is the injectable core of runTrayIcon.
func runTrayIconWithEnv(cfg runConfig, env *TrayEnv) error {
	tc := &trayCtx{}

	iconWindow, err := createIconWindow(env, tc)
	if err != nil {
		return err
	}

	time.Sleep(500 * time.Millisecond)

	setupSystemTray(env, iconWindow)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Printf("shutting down")
		cancel()
	}()

	go startReDockTicker(ctx, env, tc)

	return waitForTrayEvents(ctx, cfg, env, tc)
}

func createIconWindow(env *TrayEnv, tc *trayCtx) (xproto.Window, error) {
	iconWindow, err := env.X11.NewWindowID()
	if err != nil {
		return 0, fmt.Errorf("failed to create window: %w", err)
	}

	size := uint16(24)
	err = env.X11.CreateWindow(
		env.Screen.RootDepth,
		iconWindow,
		env.Screen.Root,
		0, 0,
		size, size,
		1,
		xproto.WindowClassInputOutput,
		env.Screen.RootVisual,
		xproto.CwBackPixel|xproto.CwEventMask,
		[]uint32{0x224466, xproto.EventMaskExposure | xproto.EventMaskButtonPress | xproto.EventMaskStructureNotify},
	)
	if err != nil {
		return 0, fmt.Errorf("failed to create window: %w", err)
	}

	tc.setWindow(iconWindow)

	err = env.X11.MapWindow(iconWindow)
	if err != nil {
		return 0, fmt.Errorf("failed to map window: %w", err)
	}

	log.Printf("icon window created: %d", iconWindow)
	return iconWindow, nil
}

func setupSystemTray(env *TrayEnv, iconWindow xproto.Window) {
	trayAtomName := fmt.Sprintf(systemTraySelectionFmt, 0)
	trayAtom, err := env.X11.InternAtom(trayAtomName)
	if err != nil {
		log.Printf("failed to intern tray atom: %v", err)
		return
	}

	currentOwner, err := env.X11.GetSelectionOwner(trayAtom)
	if err != nil {
		log.Printf("failed to get selection owner: %v", err)
		return
	}

	if currentOwner == 0 {
		log.Printf("no system tray owner yet; waiting for tray manager and sending dock requests")
	} else {
		log.Printf("system tray already owned by window %d", currentOwner)
	}

	if err := env.X11.ChangeWindowAttributes(
		env.Screen.Root,
		xproto.CwEventMask,
		[]uint32{xproto.EventMaskStructureNotify},
	); err != nil {
		log.Printf("change window attributes: %v", err)
	}

	if err := env.Dock.SendDock(iconWindow); err != nil {
		log.Printf("socket dock failed (continuing without): %v", err)
	}

	time.Sleep(100 * time.Millisecond)
	sendDockRequestX11(env, iconWindow)
}

func startReDockTicker(ctx context.Context, env *TrayEnv, tc *trayCtx) {
	ticker := time.NewTicker(env.reDockInterval())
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
			if st.window != 0 && !windowExists(env.X11, st.window) {
				log.Printf("tracked tray window %d is gone; recreating", st.window)
				newW, err := recreateIconWindow(env)
				if err != nil {
					log.Printf("failed to recreate icon window in ticker: %v", err)
					continue
				}
				tc.setWindow(newW)
				st.window = newW
				st.docked = false
				log.Printf("icon window recreated in ticker: %d", newW)
			}
			if st.window != 0 {
				sendDockRequestX11(env, st.window)
			}
		}
	}
}

func windowExists(x11 X11Ops, w xproto.Window) bool {
	if w == 0 {
		return false
	}
	exists, err := x11.GetGeometry(xproto.Drawable(w))
	return err == nil && exists
}

func waitForTrayEvents(ctx context.Context, cfg runConfig, env *TrayEnv, tc *trayCtx) error {
	atoms := &atomCache{}

	eventChan := make(chan error, 1)
	go func() {
		for {
			ev, err := env.X11.WaitForEvent()
			if err != nil {
				eventChan <- err
				return
			}
			if ev == nil {
				continue
			}
			handleTrayEvent(ev, cfg, env, tc, atoms)
		}
	}()

	select {
	case <-ctx.Done():
		w := tc.getWindow()
		if w != 0 {
			env.X11.DestroyWindow(w)
		}
		return ctx.Err()
	case err := <-eventChan:
		return err
	}
}

func handleTrayEvent(ev xgb.Event, cfg runConfig, env *TrayEnv, tc *trayCtx, atoms *atomCache) {
	if cfg.debug {
		log.Printf("event: %T %+v", ev, ev)
	}

	switch e := ev.(type) {
	case xproto.ExposeEvent:
		handleExpose(e, env, tc)
	case xproto.DestroyNotifyEvent:
		handleDestroyNotify(e, env, tc)
	case xproto.ReparentNotifyEvent:
		handleReparentNotify(e, env.Screen, tc)
	case xproto.SelectionClearEvent:
		handleSelectionClear(e, env, tc)
	case xproto.ClientMessageEvent:
		handleClientMessage(e, env, tc, atoms)
	}
}

func handleExpose(e xproto.ExposeEvent, env *TrayEnv, tc *trayCtx) {
	w := tc.getWindow()
	if w == 0 || e.Window != w || e.Count != 0 {
		return
	}
	log.Printf("window exposed")
	if err := env.Dock.SendDock(w); err != nil {
		log.Printf("socket dock failed: %v", err)
	}
	sendDockRequestX11(env, w)
}

func handleDestroyNotify(e xproto.DestroyNotifyEvent, env *TrayEnv, tc *trayCtx) {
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

	newW, err := recreateIconWindow(env)
	if err != nil {
		log.Printf("failed to recreate icon window: %v", err)
		return
	}
	tc.setWindow(newW)
	log.Printf("icon window recreated: %d", newW)
	time.Sleep(100 * time.Millisecond)
	if err := env.Dock.SendDock(newW); err != nil {
		log.Printf("socket dock failed: %v", err)
	}
	sendDockRequestX11(env, newW)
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

func handleSelectionClear(e xproto.SelectionClearEvent, env *TrayEnv, tc *trayCtx) {
	log.Printf("selection clear: selection=%d, owner=%d", e.Selection, e.Owner)
	w := tc.getWindow()
	if w != 0 {
		sendDockRequestX11(env, w)
	}
}

func handleClientMessage(ev xproto.ClientMessageEvent, env *TrayEnv, tc *trayCtx, atoms *atomCache) {
	atoms.ensure(env.X11)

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

	if err := env.X11.SetSelectionOwner(0, atoms.trayAtom, xproto.TimeCurrentTime); err != nil {
		log.Printf("set selection owner (clear): %v", err)
	}
	env.X11.Sync()

	tc.setDocked(false)
	w := tc.getWindow()

	if w == 0 {
		var err error
		w, err = recreateIconWindow(env)
		if err != nil {
			log.Printf("failed to recreate icon window on MANAGER: %v", err)
			return
		}
		tc.setWindow(w)
		log.Printf("icon window recreated on MANAGER: %d", w)
		time.Sleep(100 * time.Millisecond)
	}

	sendDockRequestX11(env, w)
}

func sendDockRequestX11(env *TrayEnv, iconWindow xproto.Window) {
	trayAtomName := fmt.Sprintf(systemTraySelectionFmt, 0)
	trayAtom, err := env.X11.InternAtom(trayAtomName)
	if err != nil {
		log.Printf("intern tray atom: %v", err)
		return
	}

	currentOwner, err := env.X11.GetSelectionOwner(trayAtom)
	if err != nil {
		log.Printf("get selection owner: %v", err)
		return
	}

	if currentOwner == 0 {
		log.Printf("no system tray owner found")
		return
	}

	log.Printf("sending dock request via X11 to: %d", currentOwner)

	opcodeAtom, err := env.X11.InternAtom(atomNetSystemTrayOpcode)
	if err != nil {
		log.Printf("intern opcode atom: %v", err)
		return
	}

	log.Printf("tray_icon: opcodeAtom value = %d", opcodeAtom)

	data := []uint32{0, opcodeRequestDock, uint32(iconWindow), 0, 0}

	ev := xproto.ClientMessageEvent{
		Format: 32,
		Window: currentOwner,
		Type:   opcodeAtom,
	}
	ev.Data = xproto.ClientMessageDataUnionData32New(data)

	env.X11.SendEvent(false, currentOwner, xproto.EventMaskStructureNotify, string(ev.Bytes()))
	env.X11.Sync()

	log.Printf("X11 dock request sent")
}

func recreateIconWindow(env *TrayEnv) (xproto.Window, error) {
	newWindow, err := env.X11.NewWindowID()
	if err != nil {
		return 0, fmt.Errorf("failed to allocate window ID: %w", err)
	}

	size := uint16(24)
	err = env.X11.CreateWindow(
		env.Screen.RootDepth,
		newWindow,
		env.Screen.Root,
		0, 0,
		size, size,
		1,
		xproto.WindowClassInputOutput,
		env.Screen.RootVisual,
		xproto.CwBackPixel|xproto.CwEventMask,
		[]uint32{0x224466, xproto.EventMaskExposure | xproto.EventMaskButtonPress | xproto.EventMaskStructureNotify},
	)
	if err != nil {
		return 0, fmt.Errorf("failed to create window: %w", err)
	}

	if err := env.X11.MapWindow(newWindow); err != nil {
		env.X11.DestroyWindow(newWindow)
		return 0, fmt.Errorf("failed to map window: %w", err)
	}

	return newWindow, nil
}
