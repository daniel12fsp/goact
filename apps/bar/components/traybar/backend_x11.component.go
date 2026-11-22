//go:build !wayland || x11

package traybar

import "toolkit/tray"

func defaultBackend() tray.Host { return nil }
