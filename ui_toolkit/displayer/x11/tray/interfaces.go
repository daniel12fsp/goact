package x11

import (
	"context"

	displayer "ui_toolkit/displayer"
)

// Host manages the X11 system tray.
type Host interface {
	GetIcons() []displayer.TrayIcon
	GetIconCount() int
	IsOwning() bool
	ProcessEvents(ctx context.Context) error
	Close() error
	SetXOffset(offset int)
	SetSpacing(spacing int)
}
