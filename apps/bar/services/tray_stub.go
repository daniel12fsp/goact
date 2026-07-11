//go:build nox11

package services

import appservices "toolkit/apps/bar/app/services"

// NewSysTray returns nil when no X11 support is available; the bar renders the
// "No Tray" state.
func NewSysTray() appservices.TrayService {
	return nil
}
