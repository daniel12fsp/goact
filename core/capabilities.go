package core

// Capabilities describes what a platform or target supports.
// This is the canonical representation used by platform.Profile and all
// adapter profiles. No duplicate Capabilities type should exist outside
// this package.
type Capabilities struct {
	// Hardware acceleration
	HardwareAccelerated bool
	// High-DPI / retina display support
	HighDPI bool
	// Touch input support
	Touch bool
	// Pointer (mouse/stylus) input support
	Pointer bool
	// Keyboard input support
	Keyboard bool
	// Clipboard access
	Clipboard bool
	// Accessibility tree
	Accessibility bool
}
