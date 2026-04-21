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

const (
	atomManager             = "MANAGER"
	atomNetSystemTrayOpcode = "_NET_SYSTEM_TRAY_OPCODE"
	systemTraySelectionFmt  = "_NET_SYSTEM_TRAY_S%d"
	dockSocketPath          = "/tmp/my_bar_tray_dock.sock"
)

const (
	opcodeRequestDock = 0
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
		[]uint32{0x224466, xproto.EventMaskExposure | xproto.EventMaskButtonPress},
	).Check()
	if err != nil {
		return fmt.Errorf("failed to create window: %w", err)
	}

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

	if currentOwner.Owner == 0 {
		err = acquireSystemTray(conn, screen, iconWindow)
		if err != nil {
			log.Printf("failed to acquire system tray: %v", err)
		}
	} else {
		log.Printf("system tray already owned by window %d", currentOwner.Owner)
	}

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
			handleTrayEvent(ev, conn, screen, iconWindow)
		}
	}()

	select {
	case <-ctx.Done():
		xproto.DestroyWindow(conn, iconWindow)
		return ctx.Err()
	case err := <-eventChan:
		return err
	}
}

func handleTrayEvent(ev xgb.Event, conn *xgb.Conn, screen *xproto.ScreenInfo, iconWindow xproto.Window) {
	if *flagDebug {
		log.Printf("event: %T", ev)
	}

	switch e := ev.(type) {
	case xproto.ExposeEvent:
		if e.Window == iconWindow && e.Count == 0 {
			log.Printf("window exposed")
			sendDockRequestSocket(iconWindow)
			sendDockRequestX11(conn, screen, iconWindow)
		}
	case xproto.ClientMessageEvent:
		if *flagDebug {
			log.Printf("client message: window=%d, type=%d", e.Window, e.Type)
		}
	}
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
