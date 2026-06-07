//go:build !nox11

// Package tray implements the freedesktop.org system tray protocol
// (_NET_SYSTEM_TRAY) for X11. It provides a tray host that acquires the
// system tray selection, manages icon window docking/undocking, and
// extracts icon pixel data for rendering.
//
// The tray host opens its own X11 connection independent of the toolkit
// driver connection. This keeps the driver's event loop clean and avoids
// coupling the driver to tray-specific protocol details.
package tray
