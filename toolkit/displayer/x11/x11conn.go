// Package x11 provides an abstraction over the X11 connection for testability.
package x11

import (
	"fmt"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// Conn abstracts all X11 protocol operations needed by the backend and tray.
// This enables full unit testing without a live X11 display.
type Conn interface {
	// Connection lifecycle
	WaitForEvent() (xgb.Event, error)
	Sync()
	Close()

	// Setup info
	SetupInfo() *xproto.SetupInfo

	// Resource IDs
	NewWindowID() (xproto.Window, error)
	NewGcontextID() (xproto.Gcontext, error)
	NewFontID() (xproto.Font, error)
	NewCursorID() (xproto.Cursor, error)

	// Windows (checked)
	CreateWindowChecked(depth byte, wid, parent xproto.Window, x, y int16, w, h uint16, borderWidth uint16, class uint16, visual xproto.Visualid, valueMask uint32, valueList []uint32) error
	DestroyWindowChecked(window xproto.Window) error
	MapWindowChecked(window xproto.Window) error
	UnmapWindowChecked(window xproto.Window) error
	ConfigureWindowChecked(window xproto.Window, valueMask uint16, valueList []uint32) error

	// Windows (unchecked / fire-and-forget)
	ConfigureWindow(window xproto.Window, valueMask uint16, valueList []uint32)
	MapWindow(window xproto.Window)
	UnmapWindow(window xproto.Window)
	DestroyWindow(window xproto.Window)

	// Graphics
	CreateGCChecked(gc xproto.Gcontext, drawable xproto.Drawable, valueMask uint32, valueList []uint32) error
	FreeGC(gc xproto.Gcontext)
	PutImageChecked(format byte, drawable xproto.Drawable, gc xproto.Gcontext, w, h uint16, dstX, dstY int16, leftPad byte, depth byte, data []byte) error

	// Properties / Atoms
	ChangePropertyChecked(mode byte, window xproto.Window, property, typ xproto.Atom, format byte, dataLen uint32, data []byte) error
	InternAtom(onlyIfExists bool, name string) (xproto.Atom, error)

	// Input / Focus
	SetInputFocusChecked(revertTo byte, focus xproto.Window, time xproto.Timestamp) error
	GetInputFocusReply() (*xproto.GetInputFocusReply, error)
	GetKeyboardMappingReply(firstKeycode xproto.Keycode, count byte) (*xproto.GetKeyboardMappingReply, error)

	// Cursors
	OpenFontChecked(font xproto.Font, name string) error
	CloseFont(font xproto.Font)
	CreateGlyphCursorChecked(cid xproto.Cursor, sourceFont, maskFont xproto.Font, sourceChar, maskChar uint16, foreRed, foreGreen, foreBlue, backRed, backGreen, backBlue uint16) error
	FreeCursor(cursor xproto.Cursor)
	ChangeWindowAttributesChecked(window xproto.Window, valueMask uint32, valueList []uint32) error

	// Tray-specific
	SendEvent(propagate bool, dest xproto.Window, eventMask uint32, event string)
	GetSelectionOwnerReply(sel xproto.Atom) (*xproto.GetSelectionOwnerReply, error)
	SetSelectionOwnerChecked(owner xproto.Window, sel xproto.Atom, time xproto.Timestamp) error
	GetWindowAttributesReply(window xproto.Window) (*xproto.GetWindowAttributesReply, error)
	ReparentWindowChecked(window, parent xproto.Window, x, y int16) error
	ChangeSaveSetChecked(mode byte, window xproto.Window) error
}

func (r *realX11Conn) grabPopup(window xproto.Window) error {
	reply, err := xproto.GrabPointer(r.conn, false, window, xproto.EventMaskButtonPress, xproto.GrabModeAsync, xproto.GrabModeAsync, 0, 0, xproto.TimeCurrentTime).Reply()
	if err != nil {
		return fmt.Errorf("toolkit/displayer/x11: grab pointer: %w", err)
	}
	if reply.Status != xproto.GrabStatusSuccess {
		return fmt.Errorf("toolkit/displayer/x11: grab pointer status %d", reply.Status)
	}
	return nil
}

func (r *realX11Conn) releasePopup() error {
	if err := xproto.UngrabPointerChecked(r.conn, xproto.TimeCurrentTime).Check(); err != nil {
		return fmt.Errorf("toolkit/displayer/x11: release pointer: %w", err)
	}
	return nil
}

// x11conn is an unexported alias for internal use in this package.
type x11conn = Conn

// realX11Conn adapts *xgb.Conn to the Conn interface.
type realX11Conn struct {
	conn *xgb.Conn
}

// NewRealX11Conn creates a real X11 connection adapter wrapping a raw *xgb.Conn.
func NewRealX11Conn(conn *xgb.Conn) Conn {
	return &realX11Conn{conn: conn}
}

func newRealX11Conn(conn *xgb.Conn) *realX11Conn {
	return &realX11Conn{conn: conn}
}

// Connection
func (r *realX11Conn) WaitForEvent() (xgb.Event, error) { return r.conn.WaitForEvent() }
func (r *realX11Conn) Sync()                            { r.conn.Sync() }
func (r *realX11Conn) Close()                           { r.conn.Close() }

// Setup
func (r *realX11Conn) SetupInfo() *xproto.SetupInfo { return xproto.Setup(r.conn) }

// Resource IDs
func (r *realX11Conn) NewWindowID() (xproto.Window, error)     { return xproto.NewWindowId(r.conn) }
func (r *realX11Conn) NewGcontextID() (xproto.Gcontext, error) { return xproto.NewGcontextId(r.conn) }
func (r *realX11Conn) NewFontID() (xproto.Font, error)         { return xproto.NewFontId(r.conn) }
func (r *realX11Conn) NewCursorID() (xproto.Cursor, error)     { return xproto.NewCursorId(r.conn) }

// Windows (checked)
func (r *realX11Conn) CreateWindowChecked(depth byte, wid, parent xproto.Window, x, y int16, w, h uint16, bw uint16, class uint16, visual xproto.Visualid, mask uint32, list []uint32) error {
	return xproto.CreateWindowChecked(r.conn, depth, wid, parent, x, y, w, h, bw, class, visual, mask, list).Check()
}
func (r *realX11Conn) DestroyWindowChecked(window xproto.Window) error {
	return xproto.DestroyWindowChecked(r.conn, window).Check()
}
func (r *realX11Conn) MapWindowChecked(window xproto.Window) error {
	return xproto.MapWindowChecked(r.conn, window).Check()
}
func (r *realX11Conn) UnmapWindowChecked(window xproto.Window) error {
	return xproto.UnmapWindowChecked(r.conn, window).Check()
}
func (r *realX11Conn) ConfigureWindowChecked(window xproto.Window, mask uint16, list []uint32) error {
	return xproto.ConfigureWindowChecked(r.conn, window, mask, list).Check()
}

// Windows (unchecked)
func (r *realX11Conn) ConfigureWindow(window xproto.Window, mask uint16, list []uint32) {
	xproto.ConfigureWindow(r.conn, window, mask, list)
}
func (r *realX11Conn) MapWindow(window xproto.Window) {
	xproto.MapWindow(r.conn, window)
}
func (r *realX11Conn) UnmapWindow(window xproto.Window) {
	xproto.UnmapWindow(r.conn, window)
}
func (r *realX11Conn) DestroyWindow(window xproto.Window) {
	xproto.DestroyWindow(r.conn, window)
}

// Graphics
func (r *realX11Conn) CreateGCChecked(gc xproto.Gcontext, drawable xproto.Drawable, mask uint32, list []uint32) error {
	return xproto.CreateGCChecked(r.conn, gc, drawable, mask, list).Check()
}
func (r *realX11Conn) FreeGC(gc xproto.Gcontext) {
	xproto.FreeGC(r.conn, gc)
}
func (r *realX11Conn) PutImageChecked(format byte, drawable xproto.Drawable, gc xproto.Gcontext, w, h uint16, dstX, dstY int16, leftPad byte, depth byte, data []byte) error {
	return xproto.PutImageChecked(r.conn, format, drawable, gc, w, h, dstX, dstY, leftPad, depth, data).Check()
}

// Properties
func (r *realX11Conn) ChangePropertyChecked(mode byte, window xproto.Window, property, typ xproto.Atom, format byte, dataLen uint32, data []byte) error {
	return xproto.ChangePropertyChecked(r.conn, mode, window, property, typ, format, dataLen, data).Check()
}
func (r *realX11Conn) InternAtom(onlyIfExists bool, name string) (xproto.Atom, error) {
	reply, err := xproto.InternAtom(r.conn, onlyIfExists, safeLenToUint16(len(name)), name).Reply()
	if err != nil {
		return 0, err
	}
	return reply.Atom, nil
}

// Input/Focus
func (r *realX11Conn) SetInputFocusChecked(revertTo byte, focus xproto.Window, time xproto.Timestamp) error {
	return xproto.SetInputFocusChecked(r.conn, revertTo, focus, time).Check()
}
func (r *realX11Conn) GetInputFocusReply() (*xproto.GetInputFocusReply, error) {
	return xproto.GetInputFocus(r.conn).Reply()
}
func (r *realX11Conn) GetKeyboardMappingReply(firstKeycode xproto.Keycode, count byte) (*xproto.GetKeyboardMappingReply, error) {
	return xproto.GetKeyboardMapping(r.conn, firstKeycode, count).Reply()
}

// Cursors
func (r *realX11Conn) OpenFontChecked(font xproto.Font, name string) error {
	return xproto.OpenFontChecked(r.conn, font, safeLenToUint16(len(name)), name).Check()
}
func (r *realX11Conn) CloseFont(font xproto.Font) {
	xproto.CloseFont(r.conn, font)
}
func (r *realX11Conn) CreateGlyphCursorChecked(cid xproto.Cursor, srcFont, maskFont xproto.Font, srcChar, maskChar uint16, fr, fg, fb, br, bg, bb uint16) error {
	return xproto.CreateGlyphCursorChecked(r.conn, cid, srcFont, maskFont, srcChar, maskChar, fr, fg, fb, br, bg, bb).Check()
}
func (r *realX11Conn) FreeCursor(cursor xproto.Cursor) {
	xproto.FreeCursor(r.conn, cursor)
}
func (r *realX11Conn) ChangeWindowAttributesChecked(window xproto.Window, mask uint32, list []uint32) error {
	return xproto.ChangeWindowAttributesChecked(r.conn, window, mask, list).Check()
}

// Tray
func (r *realX11Conn) SendEvent(propagate bool, dest xproto.Window, eventMask uint32, event string) {
	xproto.SendEvent(r.conn, propagate, dest, eventMask, event)
}
func (r *realX11Conn) GetSelectionOwnerReply(sel xproto.Atom) (*xproto.GetSelectionOwnerReply, error) {
	return xproto.GetSelectionOwner(r.conn, sel).Reply()
}
func (r *realX11Conn) SetSelectionOwnerChecked(owner xproto.Window, sel xproto.Atom, time xproto.Timestamp) error {
	return xproto.SetSelectionOwnerChecked(r.conn, owner, sel, time).Check()
}
func (r *realX11Conn) GetWindowAttributesReply(window xproto.Window) (*xproto.GetWindowAttributesReply, error) {
	return xproto.GetWindowAttributes(r.conn, window).Reply()
}
func (r *realX11Conn) ReparentWindowChecked(window, parent xproto.Window, x, y int16) error {
	return xproto.ReparentWindowChecked(r.conn, window, parent, x, y).Check()
}
func (r *realX11Conn) ChangeSaveSetChecked(mode byte, window xproto.Window) error {
	return xproto.ChangeSaveSetChecked(r.conn, mode, window).Check()
}
