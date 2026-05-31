package core

import "toolkit/cursor"

// Driver is the platform adapter interface.
// Implementations bridge the toolkit to a specific platform
// (e.g. GLFW, Ebitengine, browser DOM).
type Driver interface {
	// Init initialises the platform with the given window config
	// and returns the root target.
	Init(config WindowConfig) (Target, error)

	// Poll drains queued platform events and returns them for routing
	// through the global event pipeline.
	Poll() ([]Event, error)

	// Present flushes pending rendering to the display.
	Present() error

	// Size returns the current backing surface dimensions in physical pixels.
	Size() (width, height int)

	// Close tears down the platform and releases resources.
	Close() error

	// SetCursor changes the platform cursor shape.
	SetCursor(shape cursor.Shape) error

	// Clipboard returns the platform clipboard adapter.
	Clipboard() Clipboard

	// CreateImage uploads pixel data to the GPU and returns an ImageRef.
	CreateImage(data ImageData) (ImageRef, error)

	// Diagnostics returns cumulative frame performance metrics.
	Diagnostics() Metrics

	// Chan returns a read-only channel of asynchronous platform events.
	// Platforms that support async event delivery (e.g. X11 clipboard
	// SelectionNotify) deliver events through this channel. When nil,
	// FrameLoop skips async event draining on each tick.
	Chan() <-chan Event
}
