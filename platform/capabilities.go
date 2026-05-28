// Package platform defines capability profiles and platform metadata.
// Platform-specific behavior is injected through adapters.
package platform

import "toolkit/core"

// Profile describes the full capability set of a platform target.
type Profile struct {
	// Name identifies the platform (e.g. "desktop", "mobile", "web").
	Name string

	// Version is the platform version string.
	Version string

	// Capabilities enumerates supported hardware and input features.
	// Uses core.Capabilities as the canonical representation.
	Capabilities core.Capabilities
}

// Desktop returns a Profile for a standard desktop environment.
func Desktop() Profile {
	return Profile{
		Name:    "desktop",
		Version: "1.0",
		Capabilities: core.Capabilities{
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
		Capabilities: core.Capabilities{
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
		Capabilities: core.Capabilities{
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
