//go:build wayland && !x11

package bar

// Native Wayland surfaces cannot host XEmbed tray windows.
func supportsXEmbedTray() bool { return false }
