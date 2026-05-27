// Package web defines capability structs for browser-based rendering.
//
// Web capabilities augment the core Capabilities with browser-specific
// rendering context, input types, and feature flags.
package web

// RenderTarget describes the rendering surface in a browser.
type RenderTarget int

const (
	// TargetCanvas indicates a 2D canvas context.
	TargetCanvas RenderTarget = iota
	// TargetWebGL indicates a WebGL (1.0/2.0) context.
	TargetWebGL
	// TargetWebGPU indicates a WebGPU context.
	TargetWebGPU
	// TargetDOM indicates direct DOM manipulation (no canvas).
	TargetDOM
)

// Profile describes the capability set of a web browser target.
type Profile struct {
	// Name identifies the browser profile (e.g. "chromium", "firefox", "safari").
	Name string

	// Target is the primary rendering surface.
	Target RenderTarget

	// Touch indicates touch input support.
	Touch bool

	// Pointer indicates mouse/stylus input support.
	Pointer bool

	// Keyboard indicates keyboard input support.
	Keyboard bool

	// Clipboard indicates clipboard access via the Clipboard API.
	Clipboard bool

	// ServiceWorker indicates service worker / offline support.
	ServiceWorker bool

	// WebSocket indicates WebSocket connectivity.
	WebSocket bool

	// WASM indicates WebAssembly support.
	WASM bool
}

// Default returns a baseline web profile for a modern browser.
// Canvas rendering with all input types and standard web APIs.
func Default() Profile {
	return Profile{
		Name:          "default",
		Target:        TargetCanvas,
		Touch:         true,
		Pointer:       true,
		Keyboard:      true,
		Clipboard:     true,
		ServiceWorker: true,
		WebSocket:     true,
		WASM:          true,
	}
}

// Minimal returns a web profile for restricted environments (e.g., text-mode
// browsers, embedded web views with limited APIs).
func Minimal() Profile {
	return Profile{
		Name:     "minimal",
		Target:   TargetDOM,
		Touch:    true,
		Pointer:  true,
		Keyboard: true,
	}
}
