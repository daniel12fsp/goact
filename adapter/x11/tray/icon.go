//go:build !nox11

package tray

import (
	"time"

	"github.com/BurntSushi/xgb/xproto"

	"toolkit/core"
)

// iconState represents the lifecycle state of a system tray icon.
type iconState int

const (
	iconStateDocking  iconState = iota
	iconStateEmbedded iconState = iota
	iconStateRemoved  iconState = iota
)

// trayIcon represents a single icon tracked by the tray host.
type trayIcon struct {
	window   xproto.Window
	name     string
	width    int
	height   int
	state    iconState
	priority int

	// pixels is the cached RGBA pixel data from the last successful capture.
	pixels []byte

	// pixelsAge is the monotonic time of the last successful pixel capture.
	// Zero means never captured.
	pixelsAge time.Time

	// pixelCaptureFailures suppresses repeated diagnostics while still allowing
	// later capture attempts to succeed when an icon becomes readable.
	pixelCaptureFailures int
}

// newTrayIcon creates a new trayIcon for the given X11 window.
func newTrayIcon(window xproto.Window, name string) *trayIcon {
	return &trayIcon{
		window:   window,
		name:     name,
		width:    DefaultIconSize,
		height:   DefaultIconSize,
		state:    iconStateDocking,
		priority: int(window),
	}
}

// setEmbedded marks the icon as successfully embedded.
func (i *trayIcon) setEmbedded() { i.state = iconStateEmbedded }

// isVisible returns true if the icon should be displayed.
func (i *trayIcon) isVisible() bool {
	return i.state == iconStateEmbedded || i.state == iconStateDocking
}

// pixelStaleAge is the maximum age of pixel data before a refresh is triggered.
const pixelStaleAge = 2 * time.Second

// needsPixelRefresh returns true when the pixel cache should be refreshed.
func (i *trayIcon) needsPixelRefresh(now time.Time) bool {
	return i.pixels == nil || now.Sub(i.pixelsAge) > pixelStaleAge
}

// toCore converts to the core.TrayIcon type.
func (i *trayIcon) toCore() core.TrayIcon {
	return core.TrayIcon{
		Name:   i.name,
		Width:  i.width,
		Height: i.height,
		Pixels: i.pixels,
	}
}

// iconList is a sortable list of tray icons ordered by priority.
type iconList []*trayIcon

func (il iconList) Len() int           { return len(il) }
func (il iconList) Less(i, j int) bool { return il[i].priority < il[j].priority }
func (il iconList) Swap(i, j int)      { il[i], il[j] = il[j], il[i] }

// findIndex returns the index of the icon with the given window, or -1.
func (il iconList) findIndex(window xproto.Window) int {
	for i, icon := range il {
		if icon.window == window {
			return i
		}
	}
	return -1
}

// remove removes the icon at the given index.
func (il *iconList) remove(idx int) {
	*il = append((*il)[:idx], (*il)[idx+1:]...)
}
