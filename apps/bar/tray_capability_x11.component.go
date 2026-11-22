//go:build !wayland || x11

package bar

func supportsTray() bool { return true }

// XEmbed windows belong to one tray selection and one parent bar.
func trayMonitorVisibility() string { return "primary" }
