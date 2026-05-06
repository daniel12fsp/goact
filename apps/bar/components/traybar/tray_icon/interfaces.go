// Package main provides a tray icon test utility.
package main

import (
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// X11Ops abstracts X11 display operations needed by the tray icon.
type X11Ops interface {
	NewWindowID() (xproto.Window, error)
	CreateWindow(depth byte, wid xproto.Window, parent xproto.Window, x, y int16, width, height uint16, borderWidth uint16, class uint16, visual xproto.Visualid, valueMask uint32, valueList []uint32) error
	MapWindow(wid xproto.Window) error
	DestroyWindow(wid xproto.Window)
	InternAtom(name string) (xproto.Atom, error)
	GetSelectionOwner(atom xproto.Atom) (xproto.Window, error)
	SetSelectionOwner(owner xproto.Window, selection xproto.Atom, time xproto.Timestamp) error
	ChangeWindowAttributes(wid xproto.Window, valueMask uint32, valueList []uint32) error
	SendEvent(propagate bool, dest xproto.Window, eventMask uint32, data string)
	GetGeometry(drawable xproto.Drawable) (bool, error)
	WaitForEvent() (xgb.Event, error)
	Close()
	Sync()
	Setup() *xproto.SetupInfo
}

// DockSender abstracts the mechanism for sending dock requests.
type DockSender interface {
	SendDock(window xproto.Window) error
}

// TrayEnv bundles the dependencies needed for tray icon operations.
type TrayEnv struct {
	X11            X11Ops
	Dock           DockSender
	Screen         *xproto.ScreenInfo
	ReDockInterval time.Duration // interval for re-dock ticker (0 defaults to 2s)
}

func (e *TrayEnv) reDockInterval() time.Duration {
	if e.ReDockInterval > 0 {
		return e.ReDockInterval
	}
	return 2 * time.Second
}
