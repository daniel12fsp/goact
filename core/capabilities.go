package core

// Capabilities describes what a platform or target supports.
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
