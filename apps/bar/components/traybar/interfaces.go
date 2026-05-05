package traybar

import (
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"

	x11tray "ui_toolkit/displayer/x11/tray"
)

// trayHostAccessor extends the tray Host with selection acquisition.
type trayHostAccessor interface {
	x11tray.Host
	AcquireSelection() error
}

// x11WindowConn abstracts the X11 connection for tray windows.
type x11WindowConn interface {
	X11Window() xproto.Window
	X11Conn() *xgb.Conn
}

type X11EventRegistrar interface {
	RegisterTrayEventHandler(func(xgb.Event) bool)
}
