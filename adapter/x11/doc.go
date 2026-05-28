// Package x11 provides a stub driver for the X Window System (X11).
//
// This package implements core.Driver as a compile-time placeholder.
// Every method returns ErrX11Unavailable, indicating that the X11 platform
// backend is not available in this build.
//
// A real X11 driver would link against Xlib or xcb and manage native
// windows, display connections, input events, and GPU-accelerated
// rendering via EGL/GLX. This stub enables code that references the X11
// driver to compile and link cleanly on any platform, with explicit error
// handling when the real backend is absent.
//
// Architecture
//
//   - The stub satisfies core.Driver so callers can type-switch or
//     detect X11-specific behavior at runtime.
//
//   - All methods return ErrX11Unavailable. No display server, GPU, or
//     native window is required or created.
//
//   - Tests verify that every interface method produces the expected
//     unavailable error, ensuring consistent contract enforcement.
//
// Use adapter/headless for offscreen rendering and testkit.Driver for
// deterministic testing without any platform dependency.
package x11
