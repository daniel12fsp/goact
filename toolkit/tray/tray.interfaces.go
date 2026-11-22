// Package tray defines the display-server-independent system tray contract.
package tray

import (
	"context"
	"image"
)

// Item is a snapshot of an icon. ID is opaque to consumers.
// Image must not be modified after publication; nil permits a text fallback.
type Item struct {
	ID    string
	Title string
	Image image.Image
}

// Host owns a tray transport. XEmbed implementations may render icons natively,
// while StatusNotifier implementations provide images for the UI to compose.
// Start and Close must be paired, including when Start returns an error.
type Host interface {
	Start(context.Context) error
	Items() []Item
	Activate(context.Context, string, int, int) error
	Close() error
}

// PositionedHost is an optional capability for transports with native child windows.
type PositionedHost interface {
	Host
	SetXOffset(int)
	SetSpacing(int)
}
