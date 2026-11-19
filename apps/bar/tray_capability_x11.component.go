//go:build !wayland || x11

package bar

func supportsXEmbedTray() bool { return true }
