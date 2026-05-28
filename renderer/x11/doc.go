// Package x11 provides a stub renderer for the X Window System (X11).
//
// This package is a placeholder that always returns ErrX11Unavailable.
// A real X11 renderer would manage OpenGL/Vulkan contexts via EGL or GLX,
// composite frames into native X11 windows, and synchronize with the
// display server's vertical blanking.
//
// Architecture
//
//   - The stub exists so code referencing an X11 renderer compiles
//     without the X11 development headers or runtime libraries.
//
//   - Callers should detect the unavailable error and fall back to the
//     headless renderer (toolkit/renderer/headless) or a different
//     platform backend.
//
// Use renderer/headless for offscreen deterministic rendering.
// Use testkit.Renderer for fake frame recording in tests.
package x11
