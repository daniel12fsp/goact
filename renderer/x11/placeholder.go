// Package x11 — placeholder renderer for lifecycle smoke tests.
//
// PlaceholderColor defines the visible background colour used by the
// X11 placeholder renderer. The renderer fills the entire X11 window
// with this colour when rendering a placeholder frame.

package x11

// PlaceholderColor is the default RGBA fill colour for the X11
// placeholder renderer. A soft blue-grey provides contrast against
// common desktop backgrounds so the window is visibly non-empty.
//
// Development-only; real app-tree rendering (TASK-016) replaces
// the placeholder with scene content.
var PlaceholderColor = [4]uint8{0x2E, 0x3B, 0x4E, 0xFF} // RGBA

// PlaceholderName is a human-readable label carried in diagnostic
// output when the placeholder renderer is active.
const PlaceholderName = "x11-placeholder"
