// Command traytest is a standalone tray icon client for testing bar restarts.
// It docks a solid-color icon with the system tray and re-docks when the
// tray owner changes (bar restart). Runs until killed.
package main

import (
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

func status(msg string, args ...interface{}) {
	fmt.Printf(msg+"\n", args...)
	if err := os.Stdout.Sync(); err != nil {
		fmt.Fprintf(os.Stderr, "sync status output: %v\n", err)
	}
}

const (
	traySelectionFormat = "_NET_SYSTEM_TRAY_S%d"
	trayOpcodeAtom      = "_NET_SYSTEM_TRAY_OPCODE"
	iconSize            = 24
	dockPollInterval    = 500 * time.Millisecond
)

func main() {
	conn, err := xgb.NewConnDisplay("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "X11 connect failed: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	setup := xproto.Setup(conn)
	if len(setup.Roots) == 0 {
		fmt.Fprintln(os.Stderr, "no screens")
		os.Exit(1)
	}
	screen := &setup.Roots[0]

	trayAtom, err := internAtom(conn, fmt.Sprintf(traySelectionFormat, 0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "intern tray atom: %v\n", err)
		os.Exit(1)
	}
	opcodeAtom, err := internAtom(conn, trayOpcodeAtom)
	if err != nil {
		fmt.Fprintf(os.Stderr, "intern opcode atom: %v\n", err)
		os.Exit(1)
	}

	iconWin, err := createIconWindow(conn, screen)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create icon window: %v\n", err)
		os.Exit(1)
	}
	status("icon_window=%d", iconWin)
	xproto.MapWindow(conn, iconWin)

	// Shared state: current icon window. Updated on DestroyNotify.
	var mu sync.Mutex
	currentWin := iconWin

	// Background goroutine: periodically verify we're docked, re-dock if not.
	go dockLoop(conn, trayAtom, opcodeAtom, &currentWin, &mu)

	// Signal handler — closes conn to unblock WaitForEvent.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		status("status=EXIT")
		conn.Close()
	}()

	runEventLoop(conn, screen, &currentWin, &mu)
}

func runEventLoop(conn *xgb.Conn, screen *xproto.ScreenInfo, currentWin *xproto.Window, mu *sync.Mutex) {
	for {
		ev, err := conn.WaitForEvent()
		if err != nil {
			fmt.Fprintf(os.Stderr, "event error: %v\n", err)
			return
		}
		if ev == nil {
			continue
		}
		switch e := ev.(type) {
		case xproto.DestroyNotifyEvent:
			// Bar died — icon window destroyed with the tray.
			status("status=LOST destroy_window=%d", e.Window)
			mu.Lock()
			win, err := createIconWindow(conn, screen)
			if err != nil {
				fmt.Fprintf(os.Stderr, "recreate window failed: %v\n", err)
				mu.Unlock()
				os.Exit(1)
			}
			xproto.MapWindow(conn, win)
			*currentWin = win
			mu.Unlock()
			status("icon_window=%d", win)
		case xproto.ConfigureRequestEvent:
			xproto.ConfigureWindow(conn, e.Window,
				xproto.ConfigWindowX|xproto.ConfigWindowY|xproto.ConfigWindowWidth|xproto.ConfigWindowHeight,
				[]uint32{uint32(e.X), uint32(e.Y), iconSize, iconSize})
		case xproto.ReparentNotifyEvent:
			status("event=REPARENT parent=%d", e.Parent)
		}
	}
}

// dockLoop polls the tray selection owner and sends a dock request whenever
// the owner changes or the current window is not docked. It handles bar
// restarts transparently.
func dockLoop(conn *xgb.Conn, trayAtom, opcodeAtom xproto.Atom, currentWin *xproto.Window, mu *sync.Mutex) {
	var lastOwner xproto.Window
	docked := false

	for {
		time.Sleep(dockPollInterval)

		mu.Lock()
		win := *currentWin
		mu.Unlock()

		owner, err := xproto.GetSelectionOwner(conn, trayAtom).Reply()
		if err != nil || owner.Owner == 0 {
			if docked {
				status("status=LOST owner=0")
			}
			docked = false
			lastOwner = 0
			continue
		}

		if !docked || owner.Owner != lastOwner {
			sendDockRequest(conn, owner.Owner, win, opcodeAtom)
			if !docked {
				status("status=DOCKED")
			} else {
				status("status=REDOCKED owner=%d", owner.Owner)
			}
			docked = true
			lastOwner = owner.Owner
		}
	}
}

func internAtom(conn *xgb.Conn, name string) (xproto.Atom, error) {
	reply, err := xproto.InternAtom(conn, false, uint16(len(name)), name).Reply()
	if err != nil {
		return 0, err
	}
	return reply.Atom, nil
}

func createIconWindow(conn *xgb.Conn, screen *xproto.ScreenInfo) (xproto.Window, error) {
	wid, err := xproto.NewWindowId(conn)
	if err != nil {
		return 0, err
	}
	bgColor := uint32(0x00cc44ff) // green
	err = xproto.CreateWindowChecked(
		conn, screen.RootDepth, wid, screen.Root,
		0, 0, iconSize, iconSize, 0,
		xproto.WindowClassInputOutput, screen.RootVisual,
		xproto.CwBackPixel|xproto.CwEventMask,
		[]uint32{bgColor, xproto.EventMaskStructureNotify},
	).Check()
	if err != nil {
		return 0, fmt.Errorf("create window: %w", err)
	}
	return wid, nil
}

func sendDockRequest(conn *xgb.Conn, owner, iconWin xproto.Window, opcodeAtom xproto.Atom) {
	data := xproto.ClientMessageDataUnionData32New([]uint32{
		uint32(xproto.TimeCurrentTime),
		0, // SYSTEM_TRAY_REQUEST_DOCK
		uint32(iconWin),
		0, 0,
	})
	ev := xproto.ClientMessageEvent{
		Format: 32,
		Window: iconWin,
		Type:   opcodeAtom,
		Data:   data,
	}
	xproto.SendEvent(conn, false, owner, xproto.EventMaskNoEvent, string(ev.Bytes()))
	conn.Sync()
}
