// Package mobile defines capability structs for mobile-device rendering.
//
// Mobile capabilities augment the core Capabilities with device form factors,
// gesture support, haptics, and screen density tiers.
package mobile

// FormFactor describes the physical form of a mobile device.
type FormFactor int

const (
	// FormPhone indicates a handset form factor.
	FormPhone FormFactor = iota
	// FormTablet indicates a tablet form factor.
	FormTablet
	// FormFoldable indicates a foldable device form factor.
	FormFoldable
)

// GestureSupport describes what gesture types are available.
type GestureSupport struct {
	// Tap indicates single-finger tap detection.
	Tap bool
	// LongPress indicates long-press / hold gesture detection.
	LongPress bool
	// Swipe indicates swipe gesture detection (any direction).
	Swipe bool
	// Pinch indicates two-finger pinch zoom gesture detection.
	Pinch bool
	// Rotate indicates two-finger rotation gesture detection.
	Rotate bool
}

// HapticEngine describes the haptic feedback capability of the device.
type HapticEngine int

const (
	// HapticNone indicates no haptic feedback support.
	HapticNone HapticEngine = iota
	// HapticBasic indicates basic on/off vibration.
	HapticBasic
	// HapticAdvanced indicates continuous / patterned haptic feedback.
	HapticAdvanced
)

// Profile describes the capability set of a mobile device.
type Profile struct {
	// Name identifies the device profile (e.g. "phone", "tablet", "foldable").
	Name string

	// Form is the physical form factor.
	Form FormFactor

	// DisplayDPI is the approximate dots-per-inch of the display.
	DisplayDPI int

	// Gestures describes what gesture types are supported.
	Gestures GestureSupport

	// Haptic describes the haptic feedback capability.
	Haptic HapticEngine

	// Keyboard indicates whether a physical or software keyboard is available.
	Keyboard bool

	// Clipboard indicates clipboard access.
	Clipboard bool
}

// Default returns a baseline mobile profile for a modern phone.
// Assumes a 400+ DPI display with full gesture support and basic haptics.
func Default() Profile {
	return Profile{
		Name:       "default",
		Form:       FormPhone,
		DisplayDPI: 400,
		Gestures: GestureSupport{
			Tap:       true,
			LongPress: true,
			Swipe:     true,
			Pinch:     true,
			Rotate:    true,
		},
		Haptic:   HapticBasic,
		Keyboard: true,
	}
}
