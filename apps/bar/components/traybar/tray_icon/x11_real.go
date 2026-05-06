// Package main provides a tray icon test utility.
package main

import (
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// realX11 wraps *xgb.Conn as an X11Ops implementation.
type realX11 struct {
	conn *xgb.Conn
}

// compile-time interface check
var _ X11Ops = (*realX11)(nil)

func newRealX11(conn *xgb.Conn) *realX11 {
	return &realX11{conn: conn}
}

func (r *realX11) NewWindowID() (xproto.Window, error) {
	return xproto.NewWindowId(r.conn)
}

func (r *realX11) CreateWindow(depth byte, wid xproto.Window, parent xproto.Window, x, y int16, width, height uint16, borderWidth uint16, class uint16, visual xproto.Visualid, valueMask uint32, valueList []uint32) error {
	return xproto.CreateWindowChecked(r.conn, depth, wid, parent, x, y, width, height, borderWidth, class, visual, valueMask, valueList).Check()
}

func (r *realX11) MapWindow(wid xproto.Window) error {
	return xproto.MapWindowChecked(r.conn, wid).Check()
}

func (r *realX11) DestroyWindow(wid xproto.Window) {
	xproto.DestroyWindow(r.conn, wid)
}

func (r *realX11) InternAtom(name string) (xproto.Atom, error) {
	reply, err := xproto.InternAtom(r.conn, false, safeLen16(name), name).Reply()
	if err != nil {
		return 0, err
	}
	return reply.Atom, nil
}

func (r *realX11) GetSelectionOwner(atom xproto.Atom) (xproto.Window, error) {
	reply, err := xproto.GetSelectionOwner(r.conn, atom).Reply()
	if err != nil {
		return 0, err
	}
	return reply.Owner, nil
}

func (r *realX11) SetSelectionOwner(owner xproto.Window, selection xproto.Atom, time xproto.Timestamp) error {
	return xproto.SetSelectionOwnerChecked(r.conn, owner, selection, time).Check()
}

func (r *realX11) ChangeWindowAttributes(wid xproto.Window, valueMask uint32, valueList []uint32) error {
	return xproto.ChangeWindowAttributesChecked(r.conn, wid, valueMask, valueList).Check()
}

func (r *realX11) SendEvent(propagate bool, dest xproto.Window, eventMask uint32, data string) {
	xproto.SendEvent(r.conn, propagate, dest, eventMask, data)
}

func (r *realX11) GetGeometry(drawable xproto.Drawable) (bool, error) {
	_, err := xproto.GetGeometry(r.conn, drawable).Reply()
	if err != nil {
		return false, err
	}
	return true, nil
}

func (r *realX11) WaitForEvent() (xgb.Event, error) {
	return r.conn.WaitForEvent()
}

func (r *realX11) Close() {
	r.conn.Close()
}

func (r *realX11) Sync() {
	r.conn.Sync()
}

func (r *realX11) Setup() *xproto.SetupInfo {
	return xproto.Setup(r.conn)
}
