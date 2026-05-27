package core

// Driver is the platform adapter interface.
// Implementations bridge the toolkit to a specific platform
// (e.g. GLFW, Ebitengine, browser DOM).
type Driver interface {
	// Init initialises the platform and returns the root target.
	Init() (Target, error)

	// Poll polls platform events and dispatches them into the tree.
	Poll() error

	// Present flushes pending rendering to the display.
	Present() error

	// Size returns the current backing surface dimensions in physical pixels.
	Size() (width, height int)

	// Close tears down the platform and releases resources.
	Close() error
}
