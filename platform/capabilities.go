// Package platform defines capability profiles and platform metadata.
// Platform-specific behavior is injected through adapters.
package platform

// Profile describes the full capability set of a platform target.
type Profile struct {
	// Name identifies the platform (e.g. "desktop", "mobile", "web").
	Name string

	// Version is the platform version string.
	Version string

	// Capabilities enumerates supported hardware and input features.
	Capabilities Capabilities
}

// Capabilities describes what a platform supports.
type Capabilities struct {
	// HardwareAccelerated indicates GPU-accelerated rendering.
	HardwareAccelerated bool
	// HighDPI indicates support for retina / high-DPI displays.
	HighDPI bool
	// Touch indicates touch input support.
	Touch bool
	// Pointer indicates mouse/stylus input support.
	Pointer bool
	// Keyboard indicates keyboard input support.
	Keyboard bool
	// Clipboard indicates clipboard access.
	Clipboard bool
	// Accessibility indicates accessibility tree support.
	Accessibility bool
}

// Desktop returns a Profile for a standard desktop environment.
func Desktop() Profile {
	return Profile{
		Name:    "desktop",
		Version: "1.0",
		Capabilities: Capabilities{
			HardwareAccelerated: true,
			HighDPI:             true,
			Pointer:             true,
			Keyboard:            true,
			Clipboard:           true,
		},
	}
}

// Mobile returns a Profile for a mobile / touch-first environment.
func Mobile() Profile {
	return Profile{
		Name:    "mobile",
		Version: "1.0",
		Capabilities: Capabilities{
			HardwareAccelerated: true,
			HighDPI:             true,
			Touch:               true,
			Keyboard:            false,
		},
	}
}

// Web returns a Profile for a web browser target.
func Web() Profile {
	return Profile{
		Name:    "web",
		Version: "1.0",
		Capabilities: Capabilities{
			HardwareAccelerated: true,
			HighDPI:             true,
			Pointer:             true,
			Keyboard:            true,
			Touch:               true,
			Clipboard:           true,
			Accessibility:       true,
		},
	}
}
