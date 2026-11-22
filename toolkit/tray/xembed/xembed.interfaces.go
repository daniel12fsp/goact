// Package xembed adapts a native XEmbed host to the portable tray contract.
package xembed

import displayer "toolkit/displayer"

// NativeHost is implemented by the X11 tray host. The window owner must wire
// its X11 event dispatcher before Start publishes the tray selection.
type NativeHost interface {
	AcquireSelection() error
	GetIcons() []displayer.TrayIcon
	Close() error
	SetXOffset(int)
	SetSpacing(int)
}
