//go:build wayland && !x11

package bar

// Native Wayland uses StatusNotifierItem instead of embedding X11 windows.
func supportsTray() bool { return true }

// SNI snapshots can be rendered by every bar without competing for XEmbed ownership.
func trayMonitorVisibility() string { return "all" }
