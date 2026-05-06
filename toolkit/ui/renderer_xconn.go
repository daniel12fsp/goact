package ui

import (
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// xWindowManager abstracts X11 window creation to allow mocking in tests.
type xWindowManager interface {
	NewWindowID() (xproto.Window, error)
	CreateWindow(depth byte, wid xproto.Window, parent xproto.Window,
		x, y int16, width, height uint16, borderWidth uint16,
		class uint16, visual xproto.Visualid, valueMask uint32,
		valueList []uint32) error
}

// realXWindowManager wraps a real *xgb.Conn.
type realXWindowManager struct {
	conn *xgb.Conn
}

func (r *realXWindowManager) NewWindowID() (xproto.Window, error) {
	wid, err := xproto.NewWindowId(r.conn)
	if err != nil {
		return 0, err
	}
	return wid, nil
}

func (r *realXWindowManager) CreateWindow(depth byte, wid xproto.Window, parent xproto.Window,
	x, y int16, width, height uint16, borderWidth uint16,
	class uint16, visual xproto.Visualid, valueMask uint32,
	valueList []uint32) error {
	return xproto.CreateWindowChecked(r.conn, depth, wid, parent,
		x, y, width, height, borderWidth,
		class, visual, valueMask, valueList).Check()
}
