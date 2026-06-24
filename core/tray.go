// Package core defines the central contracts and types for the UI toolkit.
//
// This file holds the system tray (traybar) contract. Platform adapters
// implement TrayService to provide tray icon state to the bar application.
package core

// TrayIcon represents a single icon in the system tray area.
type TrayIcon struct {
	// Name is the icon's identifier (window title or app name).
	Name string
	// Width and Height are the icon's pixel dimensions.
	Width  int
	Height int
	// Pixels is raw RGBA pixel data. nil means the icon has no pixel data
	// (e.g. not yet rendered or extraction failed).
	Pixels []byte
}

// TrayState describes the current state of the system tray host.
type TrayState int

const (
	// TrayStateUnavailable means no system tray support is available
	// (e.g. no X11 connection, no _NET_SYSTEM_TRAY protocol).
	TrayStateUnavailable TrayState = iota

	// TrayStateBusy means the system tray selection is owned by another process.
	TrayStateBusy

	// TrayStateNoIcons means the tray host is active but no icons have docked.
	TrayStateNoIcons

	// TrayStateActive means the tray host is active and icons are available.
	TrayStateActive
)

// String returns a human-readable name for the tray state.
func (s TrayState) String() string {
	switch s {
	case TrayStateUnavailable:
		return "unavailable"
	case TrayStateBusy:
		return "busy"
	case TrayStateNoIcons:
		return "no_icons"
	case TrayStateActive:
		return "active"
	default:
		return "unknown"
	}
}

// TrayService is the contract for system tray host management.
// Platform adapters implement this to provide tray icon state.
type TrayService interface {
	// Start initializes the tray host. windowID is the platform-specific
	// identifier of the bar window that will host tray icons.
	// Returns an error if the tray host cannot be initialized.
	Start(windowID uintptr) error

	// Stop shuts down the tray host and releases resources.
	Stop() error

	// State returns the current tray host state.
	State() TrayState

	// Icons returns the current list of tray icons.
	// Must be safe to call concurrently from the render goroutine.
	Icons() []TrayIcon

	// Count returns the number of visible tray icons without extracting
	// pixel data. Must be safe to call concurrently.
	Count() int
}
