//go:build nox11

package main

// newX11TrayService returns nil when no X11 support is available.
func newX11TrayService() interface {
	Start(windowID uintptr) error
	Stop() error
} {
	return nil
}
