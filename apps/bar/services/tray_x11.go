//go:build !nox11

package services

import (
	trayx11 "toolkit/adapter/x11/tray"
	appservices "toolkit/apps/bar/app/services"
)

// NewSysTray creates the X11 system tray host and returns it as the bar's tray
// state service. The same object also implements the app TrayHost lifecycle
// (Start/Stop), which main obtains via a type assertion. Returns nil when X11
// is unavailable (nox11 build).
//
// Icon size 16px, spacing 0px, bar height 36px (matches bar DefaultSize).
func NewSysTray() appservices.TrayService {
	return trayx11.NewHost(16, 0, 36)
}
