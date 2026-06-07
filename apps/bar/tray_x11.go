//go:build !nox11

package main

import (
	trayx11 "toolkit/adapter/x11/tray"
)

// newX11TrayService creates the X11 system tray host.
// Icon size 16px, spacing 0px, bar height 36px (matches bar DefaultSize).
func newX11TrayService() *trayx11.Host {
	return trayx11.NewHost(16, 0, 36)
}
