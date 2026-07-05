//go:build !nox11

package x11

import (
	"encoding/binary"
	"sync"
	"toolkit/ferror"

	xgb "github.com/BurntSushi/xgb"
	"github.com/BurntSushi/xgb/xproto"
)

// X11Window wraps an XGB display connection and an X11 window.
//
// It owns the lifecycle of the X11 connection: connect, create window,
// map, poll events, and disconnect.
type X11Window struct {
	mu sync.Mutex

	conn   *xgb.Conn
	screen *xproto.ScreenInfo
	window xproto.Window
	gc     xproto.Gcontext

	width  int
	height int
	title  string
	closed bool
}

// OpenX11Display connects to the X11 display server via XGB.
//
// displayName may be empty to use the DISPLAY environment variable.
// Returns the connection and primary screen info, or an error.
func OpenX11Display(displayName string) (*xgb.Conn, *xproto.ScreenInfo, error) {
	conn, err := xgb.NewConnDisplay(displayName)
	if err != nil {
		return nil, nil, ferror.ErrorfWith("x11", "OpenX11Display", err, "display=%q", displayName)
	}

	setup := xproto.Setup(conn)
	screen := setup.DefaultScreen(conn)
	if screen == nil {
		conn.Close()
		return nil, nil, ferror.ErrorfWith("x11", "OpenX11Display", nil, "no_default_screen display=%q", displayName)
	}

	return conn, screen, nil
}

// NewX11Window creates a new X11 window on the given display connection.
//
// The window is NOT mapped by default; call Map() to make it visible.
// The WM_DELETE_WINDOW protocol is set up so close events are received
// as ClientMessage events.
//
// When argb is true, the window gets BackPixmapNone for transparent
// background (useful for floating popups with compositor opacity).
// Otherwise, a solid background pixel is used.
//
// Call Destroy() to free the window. The connection is owned by the
// caller; call conn.Close() separately.
func NewX11Window(conn *xgb.Conn, screen *xproto.ScreenInfo, x, y, width, height int, title string, argb bool) (*X11Window, error) {
	if conn == nil {
		return nil, ferror.Errorf("x11", "NewX11Window", "nil_conn", nil)
	}
	if screen == nil {
		return nil, ferror.Errorf("x11", "NewX11Window", "nil_screen", nil)
	}
	if width <= 0 || height <= 0 {
		return nil, ferror.ErrorfWith("x11", "NewX11Window", nil, "w=%d h=%d", width, height)
	}

	win, err := xproto.NewWindowId(conn)
	if err != nil {
		return nil, ferror.Errorf("x11", "NewX11Window", "NewWindowId", err)
	}

	bgPixel := screen.BlackPixel
	// Try to match the bar background (#0F172A) so exposed areas
	// (e.g. behind tray icons) blend with the rendered content.
	if alloc, aerr := xproto.AllocColor(conn, screen.DefaultColormap,
		15*257, 23*257, 42*257).Reply(); aerr == nil {
		bgPixel = alloc.Pixel
	}

	var depth byte
	var visual xproto.Visualid
	// For compositor transparency we use _NET_WM_WINDOW_OPACITY
	// (set after creation). Keep the root depth/visual.
	depth = screen.RootDepth
	visual = screen.RootVisual
	cursorNone := xproto.CursorNone

	eventMask := uint32(
		xproto.EventMaskStructureNotify |
			xproto.EventMaskKeyPress |
			xproto.EventMaskKeyRelease |
			xproto.EventMaskButtonPress |
			xproto.EventMaskButtonRelease |
			xproto.EventMaskPointerMotion |
			xproto.EventMaskEnterWindow |
			xproto.EventMaskLeaveWindow |
			xproto.EventMaskFocusChange |
			xproto.EventMaskExposure,
	)

	var mask uint32
	var values []uint32
	if argb {
		// Transparent background via BackPixmapNone (no ARGB visual needed).
		mask = uint32(xproto.CwBackPixmap | xproto.CwEventMask | xproto.CwCursor)
		values = []uint32{0, eventMask, uint32(cursorNone)}
	} else {
		mask = uint32(xproto.CwBackPixel | xproto.CwEventMask | xproto.CwCursor)
		values = []uint32{bgPixel, eventMask, uint32(cursorNone)}
	}

	err = xproto.CreateWindowChecked(
		conn,
		depth,
		win,
		screen.Root,
		int16(x), int16(y),
		uint16(width), uint16(height),
		0, // border width
		xproto.WindowClassInputOutput,
		visual,
		mask,
		values,
	).Check()
	if err != nil {
		return nil, ferror.Errorf("x11", "NewX11Window", "CreateWindow", err)
	}

	// Graphics context for drawing.
	gc, err := xproto.NewGcontextId(conn)
	if err != nil {
		xproto.DestroyWindow(conn, win)
		return nil, ferror.Errorf("x11", "NewX11Window", "NewGcontextId", err)
	}
	err = xproto.CreateGCChecked(conn, gc, xproto.Drawable(win), 0, nil).Check()
	if err != nil {
		xproto.DestroyWindow(conn, win)
		return nil, ferror.Errorf("x11", "NewX11Window", "CreateGC", err)
	}

	w := &X11Window{
		conn:   conn,
		screen: screen,
		window: win,
		gc:     gc,
		width:  width,
		height: height,
		title:  title,
	}

	// Set WM_NAME (title).
	if title != "" {
		w.SetTitle(title)
	}

	// Set WM_PROTOCOLS for WM_DELETE_WINDOW.
	w.SetCloseProtocol()

	return w, nil
}

// Window returns the X11 window ID.
func (w *X11Window) Window() xproto.Window {
	return w.window
}

// Conn returns the XGB connection.
func (w *X11Window) Conn() *xgb.Conn {
	return w.conn
}

// Screen returns the primary screen info.
func (w *X11Window) Screen() *xproto.ScreenInfo {
	return w.screen
}

// GC returns the window's graphics context.
func (w *X11Window) GC() xproto.Gcontext {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.gc
}

// Size returns the window dimensions.
func (w *X11Window) Size() (width, height int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.width, w.height
}

func (w *X11Window) setSize(width, height int) {
	if width <= 0 || height <= 0 {
		return
	}
	w.mu.Lock()
	w.width = width
	w.height = height
	w.mu.Unlock()
}

// SetTitle updates the window title (WM_NAME).
func (w *X11Window) SetTitle(title string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.title = title
	if err := xproto.ChangePropertyChecked(
		w.conn,
		xproto.PropModeReplace,
		w.window,
		xproto.AtomWmName,
		xproto.AtomString,
		8,
		uint32(len(title)),
		[]byte(title),
	).Check(); err != nil {
		// Title change property error is non-critical.
		_ = err
	}
}

// SetCloseProtocol sets the WM_DELETE_WINDOW protocol on the window.
//
// After this call, closing the window via the window manager sends a
// ClientMessage event with the WM_DELETE_WINDOW atom set in the data.
func (w *X11Window) SetCloseProtocol() {
	w.mu.Lock()
	defer w.mu.Unlock()

	wmProtoReply, err := xproto.InternAtom(w.conn, false, 12, "WM_PROTOCOLS").Reply()
	if err != nil || wmProtoReply == nil {
		return
	}
	delWinReply, err := xproto.InternAtom(w.conn, false, 16, "WM_DELETE_WINDOW").Reply()
	if err != nil || delWinReply == nil {
		return
	}

	wmProto := wmProtoReply.Atom
	delWin := delWinReply.Atom

	// 32-bit format: one uint32 value.
	// xgb expects the property data as a byte slice.
	propData := make([]byte, 4)
	binary.LittleEndian.PutUint32(propData, uint32(delWin))

	if err := xproto.ChangePropertyChecked(
		w.conn,
		xproto.PropModeReplace,
		w.window,
		wmProto,
		xproto.AtomAtom,
		32,
		1,
		propData,
	).Check(); err != nil {
		// WM_DELETE_WINDOW property error is non-critical.
		_ = err
	}
}

// SetFloating hints the WM to treat this window as an undecorated utility
// popup. Avoid _NET_WM_WINDOW_TYPE_SPLASH: several WMs re-center splash
// windows themselves, often against the full virtual desktop instead of the
// selected monitor. Must be called before Map for the WM to respect it.
func (w *X11Window) SetFloating() {
	w.setWindowType("_NET_WM_WINDOW_TYPE_UTILITY")
	w.setNoDecorations()
	w.setWindowState("_NET_WM_STATE_ABOVE")
}

// SetDockType sets _NET_WM_WINDOW_TYPE to _NET_WM_WINDOW_TYPE_DOCK.
//
// This tells the WM to treat this window as a dock/panel: no decorations,
// kept at its specified position, and not tiled. Must be called before
// Map for the WM to respect it.
func (w *X11Window) SetDockType() {
	w.setWindowType("_NET_WM_WINDOW_TYPE_DOCK")
}

// SetOverrideRedirect sets override-redirect on the window so the window
// manager never manages, decorates, or repositions it. Must be called before
// Map for the WM to treat the window as unmanaged from the start.
//
// Used for popups that must appear at an exact pixel position (e.g. the bar
// datepicker under tiling WMs like i3 that otherwise reposition floating
// windows and ignore the requested geometry).
func (w *X11Window) SetOverrideRedirect() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.closed {
		return ferror.Errorf("x11", "SetOverrideRedirect", "window_closed", nil)
	}
	return xproto.ChangeWindowAttributesChecked(
		w.conn,
		w.window,
		xproto.CwOverrideRedirect,
		[]uint32{1},
	).Check()
}

// TakeInputFocus records the current input-focus window and revert mode, then
// transfers keyboard focus to this window. Required for override-redirect
// popups (which the WM never focuses) so keyboard navigation works. The
// returned values are restored with RestoreInputFocus.
func (w *X11Window) TakeInputFocus() (prev xproto.Window, revertTo byte, err error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.closed {
		return 0, 0, ferror.Errorf("x11", "TakeInputFocus", "window_closed", nil)
	}
	rep, err := xproto.GetInputFocus(w.conn).Reply()
	if err != nil {
		return 0, 0, ferror.Errorf("x11", "TakeInputFocus", "get", err)
	}
	prev, revertTo = rep.Focus, rep.RevertTo
	if err := xproto.SetInputFocusChecked(
		w.conn,
		xproto.InputFocusPointerRoot,
		w.window,
		xproto.TimeCurrentTime,
	).Check(); err != nil {
		return 0, 0, ferror.Errorf("x11", "TakeInputFocus", "set", err)
	}
	return prev, revertTo, nil
}

// RestoreInputFocus returns keyboard focus to the window captured by
// TakeInputFocus. Must be called before Close, while the connection is live.
func (w *X11Window) RestoreInputFocus(prev xproto.Window, revertTo byte) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.closed {
		return nil
	}
	if err := xproto.SetInputFocusChecked(
		w.conn,
		revertTo,
		prev,
		xproto.TimeCurrentTime,
	).Check(); err != nil {
		return ferror.Errorf("x11", "RestoreInputFocus", "set", err)
	}
	return nil
}

func (w *X11Window) setWindowType(typeAtomName string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	netWMWindowType := internAtom(w.conn, "_NET_WM_WINDOW_TYPE")
	typeAtom := internAtom(w.conn, typeAtomName)
	if netWMWindowType == 0 || typeAtom == 0 {
		return
	}

	// Atom data: 32-bit, single atom value.
	propData := make([]byte, 4)
	binary.LittleEndian.PutUint32(propData, uint32(typeAtom))

	err := xproto.ChangePropertyChecked(
		w.conn,
		xproto.PropModeReplace,
		w.window,
		netWMWindowType,
		xproto.AtomAtom,
		32,
		1,
		propData,
	).Check()
	// Non-critical: WM may not support _NET_WM_WINDOW_TYPE.
	_ = err
}

func (w *X11Window) setWindowState(stateAtomName string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	netWMState := internAtom(w.conn, "_NET_WM_STATE")
	stateAtom := internAtom(w.conn, stateAtomName)
	if netWMState == 0 || stateAtom == 0 {
		return
	}

	propData := make([]byte, 4)
	binary.LittleEndian.PutUint32(propData, uint32(stateAtom))
	err := xproto.ChangePropertyChecked(
		w.conn,
		xproto.PropModeReplace,
		w.window,
		netWMState,
		xproto.AtomAtom,
		32,
		1,
		propData,
	).Check()
	// Non-critical: WM may not support _NET_WM_STATE.
	_ = err
}

func (w *X11Window) setNoDecorations() {
	w.mu.Lock()
	defer w.mu.Unlock()

	motifHints := internAtom(w.conn, "_MOTIF_WM_HINTS")
	if motifHints == 0 {
		return
	}

	// _MOTIF_WM_HINTS: flags, functions, decorations, input_mode, status.
	// flags=MWM_HINTS_DECORATIONS (1<<1), decorations=0 disables WM chrome
	// without asking the WM to reposition the window like splash/dialog types do.
	propData := make([]byte, 20)
	binary.LittleEndian.PutUint32(propData[0:4], 1<<1)
	binary.LittleEndian.PutUint32(propData[8:12], 0)
	err := xproto.ChangePropertyChecked(
		w.conn,
		xproto.PropModeReplace,
		w.window,
		motifHints,
		motifHints,
		32,
		5,
		propData,
	).Check()
	// Non-critical: WM may ignore Motif decoration hints.
	_ = err
}

func internAtom(conn *xgb.Conn, name string) xproto.Atom {
	reply, err := xproto.InternAtom(conn, false, uint16(len(name)), name).Reply()
	if err != nil || reply == nil {
		return 0
	}
	return reply.Atom
}

// SetStrutBottom sets _NET_WM_STRUT_PARTIAL to reserve screen space
// at the bottom for this dock window. The bottomStrut value is the
// height in pixels to reserve.
func (w *X11Window) SetStrutBottom(bottomStrut int32) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if bottomStrut <= 0 {
		return
	}

	netWMStrutPartial, err := xproto.InternAtom(w.conn, false, 21, "_NET_WM_STRUT_PARTIAL").Reply()
	if err != nil || netWMStrutPartial == nil {
		return
	}

	// _NET_WM_STRUT_PARTIAL: 12 uint32 values (48 bytes).
	// Indices 0-3: left, right, top, bottom strut sizes.
	// Indices 4-7: left_start_y, left_end_y, right_start_y, right_end_y.
	// Indices 8-11: top_start_x, top_end_x, bottom_start_x, bottom_end_x.
	propData := make([]byte, 48)
	binary.LittleEndian.PutUint32(propData[12:16], uint32(bottomStrut)) // bottom strut
	binary.LittleEndian.PutUint32(propData[40:44], 0)                   // bottom_start_x
	binary.LittleEndian.PutUint32(propData[44:48], uint32(w.width))     // bottom_end_x (full width)

	err = xproto.ChangePropertyChecked(
		w.conn,
		xproto.PropModeReplace,
		w.window,
		netWMStrutPartial.Atom,
		xproto.AtomCardinal,
		32,
		12,
		propData,
	).Check()
	// Non-critical: WM may not support struts.
	_ = err
}

// Map makes the window visible on screen.
func (w *X11Window) Map() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.closed {
		return ferror.Errorf("x11", "Map", "window_closed", nil)
	}
	return xproto.MapWindowChecked(w.conn, w.window).Check()
}

// Unmap hides the window without destroying it.
func (w *X11Window) Unmap() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return xproto.UnmapWindowChecked(w.conn, w.window).Check()
}

// IsClosed reports whether the window has been destroyed.
func (w *X11Window) IsClosed() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.closed
}

// Destroy destroys the X11 window and frees the graphics context.
// It does not close the XGB connection. Call Close() for full cleanup.
func (w *X11Window) Destroy() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.closed {
		return nil
	}
	w.closed = true

	err := xproto.DestroyWindowChecked(w.conn, w.window).Check()
	xproto.FreeGC(w.conn, w.gc)
	return err
}

// Close destroys the window and disconnects from the X11 display server.
// After Close, the window handle is no longer valid.
func (w *X11Window) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.conn == nil {
		return nil
	}

	if !w.closed {
		if err := xproto.DestroyWindowChecked(w.conn, w.window).Check(); err != nil {
			// Window already destroyed or connection error; non-critical.
			_ = err
		}
		xproto.FreeGC(w.conn, w.gc)
		w.closed = true
	}

	w.conn.Close()
	w.conn = nil
	return nil
}

// Sync sends a round-trip request to synchronise with the X server.
// This ensures all previous requests have been processed.
func (w *X11Window) Sync() error {
	_, err := xproto.GetInputFocus(w.conn).Reply()
	return err
}

// ---------------------------------------------------------------------------
// Atom helpers for close event detection
// ---------------------------------------------------------------------------

// AtomDeleteWindow is the X11 atom for WM_DELETE_WINDOW protocol.
// Initialised by InitCloseAtoms during driver initialisation.
var AtomDeleteWindow xproto.Atom

// InitCloseAtoms looks up the WM_DELETE_WINDOW atom and stores it in
// AtomDeleteWindow. Called once during driver initialisation.
func InitCloseAtoms(conn *xgb.Conn) error {
	delWinReply, err := xproto.InternAtom(conn, false, 16, "WM_DELETE_WINDOW").Reply()
	if err != nil {
		return ferror.Errorf("x11", "InitCloseAtoms", "InternAtom_WM_DELETE_WINDOW", err)
	}
	AtomDeleteWindow = delWinReply.Atom
	return nil
}

// GetPrimaryScreenGeometry returns the width and height of the primary
// screen's usable area.
//
// When the _NET_WORKAREA hint is available on the root window, the
// work area (excluding panels/docks) is returned. Otherwise, the full
// screen size from ScreenInfo is returned.
func GetPrimaryScreenGeometry(conn *xgb.Conn, screen *xproto.ScreenInfo) (width, height int, err error) {
	if conn == nil || screen == nil {
		return 0, 0, ferror.Errorf("x11", "GetPrimaryScreenGeometry", "nil_conn_or_screen", nil)
	}

	// Try _NET_WORKAREA from root window.
	netWA, err := xproto.InternAtom(conn, false, 13, "_NET_WORKAREA").Reply()
	if err == nil && netWA != nil {
		reply, err := xproto.GetProperty(conn, false, screen.Root,
			netWA.Atom, xproto.GetPropertyTypeAny, 0, 4).Reply()
		if err == nil && reply != nil && reply.Format == 32 && reply.BytesAfter == 0 && len(reply.Value) >= 16 {
			w := binary.LittleEndian.Uint32(reply.Value[8:12])
			h := binary.LittleEndian.Uint32(reply.Value[12:16])
			if w > 0 && h > 0 {
				return int(w), int(h), nil
			}
		}
	}

	// Fall back to full screen dimensions.
	return int(screen.WidthInPixels), int(screen.HeightInPixels), nil
}

// SetOpacity sets _NET_WM_WINDOW_OPACITY to control compositor transparency.
// opacity is a uint32 where 0xFFFFFFFF = fully opaque, 0 = fully transparent.
// Typical value for "some transparency": 0xE0000000 (~87% opaque).
// Must be called after Map for the compositor to apply it.
func (w *X11Window) SetOpacity(opacity uint32) {
	w.mu.Lock()
	defer w.mu.Unlock()

	netWMOpacity, err := xproto.InternAtom(w.conn, false, 20, "_NET_WM_WINDOW_OPACITY").Reply()
	if err != nil || netWMOpacity == nil {
		return
	}

	propData := make([]byte, 4)
	binary.LittleEndian.PutUint32(propData, opacity)

	err = xproto.ChangePropertyChecked(
		w.conn,
		xproto.PropModeReplace,
		w.window,
		netWMOpacity.Atom,
		xproto.AtomCardinal,
		32,
		1,
		propData,
	).Check()
	// Non-critical: compositor may not support opacity.
	_ = err
}
