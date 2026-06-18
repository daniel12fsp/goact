//go:build !nox11

// Command trayitemX11 is a standalone freedesktop system tray client
// that simulates an application with a tray icon.
//
// It connects to X11, creates a 16x16 icon window, docks into the
// current _NET_SYSTEM_TRAY_S0 host, and logs every X11 event received
// to stderr. When the tray host restarts, trayitemX11 automatically
// re-docks.
//
// Usage:
//
//	trayitemX11
//
// Press Ctrl+C to stop.
package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	xgb "github.com/BurntSushi/xgb"
	"github.com/BurntSushi/xgb/xproto"
)

// ---------------------------------------------------------------------------
// Protocol constants
// ---------------------------------------------------------------------------

const (
	traySelectionFormat = "_NET_SYSTEM_TRAY_S%d"
	screenNum           = 0

	opcodeRequestDock = 0

	xembedVersion     = 0
	xembedMappedFlag  = 1
	xembedEmbedded    = 0
	xembedActivate    = 1
	xembedDeactivate  = 2
	xembedFocusIn     = 3
	xembedFocusOut    = 4
	xembedFocusNext   = 5
	xembedFocusPrev   = 6
	xembedModalityOn  = 10
	xembedModalityOff = 11

	iconSize   = 16
	windowName = "trayitemX11"
)

var xembedOpcodeNames = map[uint32]string{
	0:  "EMBEDDED_NOTIFY",
	1:  "WINDOW_ACTIVATE",
	2:  "WINDOW_DEACTIVATE",
	3:  "FOCUS_IN",
	4:  "FOCUS_OUT",
	5:  "FOCUS_NEXT",
	6:  "FOCUS_PREV",
	10: "MODALITY_ON",
	11: "MODALITY_OFF",
}

// ---------------------------------------------------------------------------
// Named atoms
// ---------------------------------------------------------------------------

type atoms struct {
	tray       xproto.Atom
	opcode     xproto.Atom
	xembed     xproto.Atom
	xembedInfo xproto.Atom
	wmClass    xproto.Atom
}

func internAtoms(conn *xgb.Conn) (*atoms, error) {
	names := map[string]*xproto.Atom{}
	mapping := map[string]string{
		"_NET_SYSTEM_TRAY_OPCODE": "",
		"_XEMBED":                 "",
		"_XEMBED_INFO":            "",
		"WM_CLASS":                "",
		// Tray selection is dynamic: _NET_SYSTEM_TRAY_S0
	}
	for name := range mapping {
		reply, err := xproto.InternAtom(conn, false, uint16(len(name)), name).Reply()
		if err != nil {
			return nil, fmt.Errorf("InternAtom(%q): %w", name, err)
		}
		names[name] = &reply.Atom
	}

	trayName := fmt.Sprintf(traySelectionFormat, screenNum)
	trayReply, err := xproto.InternAtom(conn, false, uint16(len(trayName)), trayName).Reply()
	if err != nil {
		return nil, fmt.Errorf("InternAtom(%q): %w", trayName, err)
	}

	return &atoms{
		tray:       trayReply.Atom,
		opcode:     *names["_NET_SYSTEM_TRAY_OPCODE"],
		xembed:     *names["_XEMBED"],
		xembedInfo: *names["_XEMBED_INFO"],
		wmClass:    *names["WM_CLASS"],
	}, nil
}

// ---------------------------------------------------------------------------
// Icon window
// ---------------------------------------------------------------------------

func createIconWindow(conn *xgb.Conn, screen *xproto.ScreenInfo, a *atoms) (xproto.Window, error) {
	win, err := xproto.NewWindowId(conn)
	if err != nil {
		return 0, fmt.Errorf("NewWindowId: %w", err)
	}

	err = xproto.CreateWindowChecked(
		conn,
		screen.RootDepth,
		win,
		screen.Root,
		0, 0,
		iconSize, iconSize,
		0,
		xproto.WindowClassInputOutput,
		screen.RootVisual,
		xproto.CwEventMask,
		[]uint32{
			xproto.EventMaskStructureNotify |
				xproto.EventMaskPropertyChange |
				xproto.EventMaskExposure |
				xproto.EventMaskEnterWindow |
				xproto.EventMaskLeaveWindow |
				xproto.EventMaskButtonPress |
				xproto.EventMaskButtonRelease |
				xproto.EventMaskPointerMotion |
				xproto.EventMaskKeyPress |
				xproto.EventMaskKeyRelease |
				xproto.EventMaskFocusChange,
		},
	).Check()
	if err != nil {
		return 0, fmt.Errorf("CreateWindow: %w", err)
	}

	// Set _XEMBED_INFO: [version=0, flags=MAPPED]
	xembedData := make([]byte, 8)
	xgb.Put32(xembedData[0:], xembedVersion)
	xgb.Put32(xembedData[4:], xembedMappedFlag)
	err = xproto.ChangePropertyChecked(
		conn,
		xproto.PropModeReplace,
		win,
		a.xembedInfo,
		a.xembedInfo,
		32, 2, xembedData,
	).Check()
	if err != nil {
		xproto.DestroyWindow(conn, win)
		return 0, fmt.Errorf("ChangeProperty _XEMBED_INFO: %w", err)
	}

	// Set WM_CLASS
	classData := []byte(windowName)
	err = xproto.ChangePropertyChecked(
		conn,
		xproto.PropModeReplace,
		win,
		a.wmClass,
		xproto.AtomString,
		8, uint32(len(classData)), classData,
	).Check()
	if err != nil {
		xproto.DestroyWindow(conn, win)
		return 0, fmt.Errorf("ChangeProperty WM_CLASS: %w", err)
	}

	return win, nil
}

// ---------------------------------------------------------------------------
// Tray host interaction
// ---------------------------------------------------------------------------

func getTrayOwner(conn *xgb.Conn, trayAtom xproto.Atom) (xproto.Window, error) {
	reply, err := xproto.GetSelectionOwner(conn, trayAtom).Reply()
	if err != nil {
		return 0, fmt.Errorf("GetSelectionOwner: %w", err)
	}
	return reply.Owner, nil
}

func sendDockRequest(conn *xgb.Conn, owner xproto.Window, opcodeAtom xproto.Atom, icon xproto.Window) error {
	data := xproto.ClientMessageDataUnionData32New([]uint32{
		uint32(xproto.TimeCurrentTime),
		opcodeRequestDock,
		uint32(icon),
		0, 0,
	})
	ev := xproto.ClientMessageEvent{
		Format: 32,
		Window: owner,
		Type:   opcodeAtom,
		Data:   data,
	}
	return xproto.SendEventChecked(conn, false, owner, xproto.EventMaskNoEvent, string(ev.Bytes())).Check()
}

// ---------------------------------------------------------------------------
// Event type name (map-based, complexity O(1))
// ---------------------------------------------------------------------------

var eventTypeNames = map[string]string{
	"*xproto.ReparentNotifyEvent":   "ReparentNotify",
	"*xproto.ConfigureNotifyEvent":  "ConfigureNotify",
	"*xproto.ClientMessageEvent":    "ClientMessage",
	"*xproto.DestroyNotifyEvent":    "DestroyNotify",
	"*xproto.MapNotifyEvent":        "MapNotify",
	"*xproto.UnmapNotifyEvent":      "UnmapNotify",
	"*xproto.ExposeEvent":           "Expose",
	"*xproto.PropertyNotifyEvent":   "PropertyNotify",
	"*xproto.EnterNotifyEvent":      "EnterNotify",
	"*xproto.LeaveNotifyEvent":      "LeaveNotify",
	"*xproto.ButtonPressEvent":      "ButtonPress",
	"*xproto.ButtonReleaseEvent":    "ButtonRelease",
	"*xproto.MotionNotifyEvent":     "MotionNotify",
	"*xproto.KeyPressEvent":         "KeyPress",
	"*xproto.KeyReleaseEvent":       "KeyRelease",
	"*xproto.FocusInEvent":          "FocusIn",
	"*xproto.FocusOutEvent":         "FocusOut",
	"*xproto.SelectionClearEvent":   "SelectionClear",
	"*xproto.SelectionNotifyEvent":  "SelectionNotify",
	"*xproto.SelectionRequestEvent": "SelectionRequest",
	"*xproto.ColormapNotifyEvent":   "ColormapNotify",
	"*xproto.MappingNotifyEvent":    "MappingNotify",
	"*xproto.VisibilityNotifyEvent": "VisibilityNotify",
	"*xproto.CreateNotifyEvent":     "CreateNotify",
	"*xproto.GravityNotifyEvent":    "GravityNotify",
	"*xproto.CirculateNotifyEvent":  "CirculateNotify",
}

func eventTypeName(ev xgb.Event) string {
	key := fmt.Sprintf("%T", ev)
	if name, ok := eventTypeNames[key]; ok {
		return name
	}
	return fmt.Sprintf("Unknown(%T)", ev)
}

// ---------------------------------------------------------------------------
// Event logging (map-based dispatch, complexity O(1))
// ---------------------------------------------------------------------------

type eventLogger func(ev xgb.Event) string

var eventLoggers = map[string]eventLogger{
	"*xproto.ReparentNotifyEvent": func(ev xgb.Event) string {
		e, ok := ev.(xproto.ReparentNotifyEvent)
		if !ok {
			return ""
		}
		return fmt.Sprintf("event=ReparentNotify window=%d parent=%d x=%d y=%d override=%v",
			e.Window, e.Parent, e.X, e.Y, e.OverrideRedirect)
	},
	"*xproto.ConfigureNotifyEvent": func(ev xgb.Event) string {
		e, ok := ev.(xproto.ConfigureNotifyEvent)
		if !ok {
			return ""
		}
		return fmt.Sprintf("event=ConfigureNotify window=%d x=%d y=%d w=%d h=%d border=%d above=%d override=%v",
			e.Window, e.X, e.Y, e.Width, e.Height, e.BorderWidth, e.AboveSibling, e.OverrideRedirect)
	},
	"*xproto.ClientMessageEvent": func(ev xgb.Event) string {
		e, ok := ev.(xproto.ClientMessageEvent)
		if !ok {
			return ""
		}
		return fmt.Sprintf("event=ClientMessage window=%d format=%d type=%d data=[%d %d %d %d %d]",
			e.Window, e.Format, e.Type,
			e.Data.Data32[0], e.Data.Data32[1], e.Data.Data32[2], e.Data.Data32[3], e.Data.Data32[4])
	},
	"*xproto.DestroyNotifyEvent": func(ev xgb.Event) string {
		e, ok := ev.(xproto.DestroyNotifyEvent)
		if !ok {
			return ""
		}
		return fmt.Sprintf("event=DestroyNotify window=%d event_win=%d", e.Window, e.Window)
	},
	"*xproto.MapNotifyEvent": func(ev xgb.Event) string {
		e, ok := ev.(xproto.MapNotifyEvent)
		if !ok {
			return ""
		}
		return fmt.Sprintf("event=MapNotify window=%d override=%v", e.Window, e.OverrideRedirect)
	},
	"*xproto.UnmapNotifyEvent": func(ev xgb.Event) string {
		e, ok := ev.(xproto.UnmapNotifyEvent)
		if !ok {
			return ""
		}
		return fmt.Sprintf("event=UnmapNotify window=%d from_configure=%v", e.Window, e.FromConfigure)
	},
	"*xproto.ExposeEvent": func(ev xgb.Event) string {
		e, ok := ev.(xproto.ExposeEvent)
		if !ok {
			return ""
		}
		return fmt.Sprintf("event=Expose window=%d x=%d y=%d w=%d h=%d count=%d",
			e.Window, e.X, e.Y, e.Width, e.Height, e.Count)
	},
	"*xproto.PropertyNotifyEvent": func(ev xgb.Event) string {
		e, ok := ev.(xproto.PropertyNotifyEvent)
		if !ok {
			return ""
		}
		return fmt.Sprintf("event=PropertyNotify window=%d atom=%d state=%d time=%d",
			e.Window, e.Atom, e.State, e.Time)
	},
	"*xproto.EnterNotifyEvent": func(ev xgb.Event) string {
		e, ok := ev.(xproto.EnterNotifyEvent)
		if !ok {
			return ""
		}
		return fmt.Sprintf("event=EnterNotify window=%d child=%d root_x=%d root_y=%d event_x=%d event_y=%d mode=%d detail=%d",
			e.Event, e.Child, e.RootX, e.RootY, e.EventX, e.EventY, e.Mode, e.Detail)
	},
	"*xproto.LeaveNotifyEvent": func(ev xgb.Event) string {
		e, ok := ev.(xproto.LeaveNotifyEvent)
		if !ok {
			return ""
		}
		return fmt.Sprintf("event=LeaveNotify window=%d child=%d root_x=%d root_y=%d event_x=%d event_y=%d mode=%d detail=%d",
			e.Event, e.Child, e.RootX, e.RootY, e.EventX, e.EventY, e.Mode, e.Detail)
	},
	"*xproto.ButtonPressEvent": func(ev xgb.Event) string {
		e, ok := ev.(xproto.ButtonPressEvent)
		if !ok {
			return ""
		}
		return fmt.Sprintf("event=ButtonPress window=%d detail=%d root_x=%d root_y=%d event_x=%d event_y=%d",
			e.Event, e.Detail, e.RootX, e.RootY, e.EventX, e.EventY)
	},
	"*xproto.ButtonReleaseEvent": func(ev xgb.Event) string {
		e, ok := ev.(xproto.ButtonReleaseEvent)
		if !ok {
			return ""
		}
		return fmt.Sprintf("event=ButtonRelease window=%d detail=%d root_x=%d root_y=%d event_x=%d event_y=%d",
			e.Event, e.Detail, e.RootX, e.RootY, e.EventX, e.EventY)
	},
	"*xproto.MotionNotifyEvent": func(ev xgb.Event) string {
		e, ok := ev.(xproto.MotionNotifyEvent)
		if !ok {
			return ""
		}
		return fmt.Sprintf("event=MotionNotify window=%d root_x=%d root_y=%d event_x=%d event_y=%d",
			e.Event, e.RootX, e.RootY, e.EventX, e.EventY)
	},
	"*xproto.KeyPressEvent": func(ev xgb.Event) string {
		e, ok := ev.(xproto.KeyPressEvent)
		if !ok {
			return ""
		}
		return fmt.Sprintf("event=KeyPress window=%d detail=%d root_x=%d root_y=%d event_x=%d event_y=%d",
			e.Event, e.Detail, e.RootX, e.RootY, e.EventX, e.EventY)
	},
	"*xproto.KeyReleaseEvent": func(ev xgb.Event) string {
		e, ok := ev.(xproto.KeyReleaseEvent)
		if !ok {
			return ""
		}
		return fmt.Sprintf("event=KeyRelease window=%d detail=%d root_x=%d root_y=%d event_x=%d event_y=%d",
			e.Event, e.Detail, e.RootX, e.RootY, e.EventX, e.EventY)
	},
	"*xproto.FocusInEvent": func(ev xgb.Event) string {
		e, ok := ev.(xproto.FocusInEvent)
		if !ok {
			return ""
		}
		return fmt.Sprintf("event=FocusIn window=%d mode=%d detail=%d", e.Event, e.Mode, e.Detail)
	},
	"*xproto.FocusOutEvent": func(ev xgb.Event) string {
		e, ok := ev.(xproto.FocusOutEvent)
		if !ok {
			return ""
		}
		return fmt.Sprintf("event=FocusOut window=%d mode=%d detail=%d", e.Event, e.Mode, e.Detail)
	},
	"*xproto.SelectionClearEvent": func(ev xgb.Event) string {
		e, ok := ev.(xproto.SelectionClearEvent)
		if !ok {
			return ""
		}
		return fmt.Sprintf("event=SelectionClear window=%d selection=%d time=%d",
			e.Owner, e.Selection, e.Time)
	},
	"*xproto.SelectionNotifyEvent": func(ev xgb.Event) string {
		e, ok := ev.(xproto.SelectionNotifyEvent)
		if !ok {
			return ""
		}
		return fmt.Sprintf("event=SelectionNotify requestor=%d selection=%d target=%d property=%d time=%d",
			e.Requestor, e.Selection, e.Target, e.Property, e.Time)
	},
	"*xproto.SelectionRequestEvent": func(ev xgb.Event) string {
		e, ok := ev.(xproto.SelectionRequestEvent)
		if !ok {
			return ""
		}
		return fmt.Sprintf("event=SelectionRequest requestor=%d selection=%d target=%d property=%d time=%d",
			e.Requestor, e.Selection, e.Target, e.Property, e.Time)
	},
}

func logEvent(ev xgb.Event) {
	key := fmt.Sprintf("%T", ev)
	if logFn, ok := eventLoggers[key]; ok {
		log.Print(logFn(ev))
	} else {
		log.Printf("event=%s", eventTypeName(ev))
	}
}

// ---------------------------------------------------------------------------
// Main
// ---------------------------------------------------------------------------

func main() {
	log.SetPrefix("[trayitemX11] ")
	log.SetFlags(log.Ltime | log.Lmicroseconds)
	log.Printf("starting")

	conn, err := xgb.NewConnDisplay("")
	if err != nil {
		log.Fatalf("X11 connect: %v", err)
	}
	defer conn.Close()

	setup := xproto.Setup(conn)
	if len(setup.Roots) == 0 {
		log.Print("no X11 screens")
		return
	}
	screen := &setup.Roots[0]

	a, err := internAtoms(conn)
	if err != nil {
		log.Printf("intern atoms: %v", err)
		return
	}

	iconWin, embedded := createAndDock(conn, screen, a)
	if iconWin == 0 {
		log.Print("failed to create initial icon window")
		return
	}

	// Signal handling for clean shutdown.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Event loop reads from the X11 connection.
	evCh := make(chan xgb.Event, 64)
	errCh := make(chan error, 1)

	go func() {
		for {
			ev, err := conn.WaitForEvent()
			if err != nil {
				errCh <- err
				return
			}
			if ev != nil {
				evCh <- ev
			}
		}
	}()

	// Re-dock ticker: poll tray owner every 2s, re-dock if changed.
	reconciler := time.NewTicker(2 * time.Second)
	defer reconciler.Stop()

	state := &trayState{
		conn:     conn,
		screen:   screen,
		a:        a,
		iconWin:  iconWin,
		embedded: embedded,
	}

	for {
		select {
		case sig := <-sigCh:
			log.Printf("received signal=%s, shutting down", sig)
			xproto.DestroyWindow(conn, iconWin)
			conn.Sync()
			log.Printf("shutdown complete")
			return

		case err := <-errCh:
			log.Printf("X11 event loop error: %v", err)
			return

		case ev := <-evCh:
			handleEvent(ev, state)

		case <-reconciler.C:
			handleReconcilerTick(state)
		}
	}
}

type trayState struct {
	conn     *xgb.Conn
	screen   *xproto.ScreenInfo
	a        *atoms
	iconWin  xproto.Window
	embedded bool
}

func handleEvent(ev xgb.Event, s *trayState) {
	logEvent(ev)

	switch e := ev.(type) {
	case xproto.ExposeEvent:
		if e.Window == s.iconWin {
			paintIcon(s.conn, s.screen, s.iconWin)
		}
	case xproto.ConfigureNotifyEvent:
		if e.Window == s.iconWin {
			paintIcon(s.conn, s.screen, s.iconWin)
		}
	case xproto.ReparentNotifyEvent:
		if e.Window == s.iconWin {
			if e.Parent == s.screen.Root {
				log.Printf("detached from host (parent=root), will re-dock")
				owner := dock(s.conn, s.a, s.iconWin)
				s.embedded = (owner != 0)
			} else {
				log.Printf("reparented into host parent=%d", e.Parent)
				s.embedded = true
				paintIcon(s.conn, s.screen, s.iconWin)
			}
		}
	case xproto.ClientMessageEvent:
		if e.Type == s.a.xembed && e.Window == s.iconWin {
			opcode := e.Data.Data32[1]
			name, ok := xembedOpcodeNames[opcode]
			if !ok {
				name = fmt.Sprintf("UNKNOWN(%d)", opcode)
			}
			log.Printf("XEMBED: %s detail=%d data1=%d data2=%d",
				name, e.Data.Data32[2], e.Data.Data32[3], e.Data.Data32[4])
		}
	case xproto.DestroyNotifyEvent:
		if e.Window == s.iconWin {
			log.Printf("icon window destroyed (host restart), recreating and re-docking")
			s.iconWin, s.embedded = createAndDock(s.conn, s.screen, s.a)
			if s.iconWin == 0 {
				log.Printf("failed to recreate icon window, will retry on ticker")
			}
		}
	}
}

func handleReconcilerTick(s *trayState) {
	if s.embedded {
		return
	}
	if s.iconWin != 0 {
		owner := dock(s.conn, s.a, s.iconWin)
		s.embedded = (owner != 0)
	} else {
		s.iconWin, s.embedded = createAndDock(s.conn, s.screen, s.a)
	}
}

// createAndDock creates an icon window and docks it. Returns the window
// ID and whether the dock succeeded.
func createAndDock(conn *xgb.Conn, screen *xproto.ScreenInfo, a *atoms) (xproto.Window, bool) {
	iconWin, err := createIconWindow(conn, screen, a)
	if err != nil {
		log.Printf("createIconWindow: %v", err)
		return 0, false
	}
	log.Printf("icon window created id=%d", iconWin)
	paintIcon(conn, screen, iconWin)
	owner := dock(conn, a, iconWin)
	return iconWin, owner != 0
}

func paintIcon(conn *xgb.Conn, screen *xproto.ScreenInfo, win xproto.Window) {
	if conn == nil || screen == nil || win == 0 {
		return
	}

	gc, err := xproto.NewGcontextId(conn)
	if err != nil {
		log.Printf("paint icon NewGcontextId: %v", err)
		return
	}
	if err := xproto.CreateGCChecked(conn, gc, xproto.Drawable(win), xproto.GcForeground, []uint32{screen.WhitePixel}).Check(); err != nil {
		log.Printf("paint icon CreateGC: %v", err)
		return
	}
	defer func() {
		if err := xproto.FreeGCChecked(conn, gc).Check(); err != nil {
			log.Printf("paint icon FreeGC: %v", err)
		}
	}()

	if err := xproto.PolyFillRectangleChecked(conn, xproto.Drawable(win), gc, []xproto.Rectangle{{X: 0, Y: 0, Width: iconSize, Height: iconSize}}).Check(); err != nil {
		log.Printf("paint icon PolyFillRectangle: %v", err)
		return
	}
	conn.Sync()
}

// dock finds the tray host and sends a REQUEST_DOCK for iconWin.
// Returns the owner window (0 if no host available).
func dock(conn *xgb.Conn, a *atoms, iconWin xproto.Window) xproto.Window {
	owner, err := getTrayOwner(conn, a.tray)
	if err != nil {
		log.Printf("GetSelectionOwner error: %v", err)
		return 0
	}
	if owner == 0 {
		log.Printf("no tray host found (owner=0), waiting...")
		return 0
	}

	if err := sendDockRequest(conn, owner, a.opcode, iconWin); err != nil {
		log.Printf("REQUEST_DOCK error (owner=%d): %v", owner, err)
		return 0
	}
	conn.Sync()
	log.Printf("docked owner=%d", owner)
	return owner
}
