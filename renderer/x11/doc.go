// Package x11 provides X11 platform integration for the UI toolkit.
//
// The X11 driver (adapter/x11) handles window creation, event polling,
// and frame buffer presentation. The renderer/x11 package previously
// held an X11-specific rasterizer and renderer, but those have been
// consolidated into the single headless rasterizer path used by both
// headless and X11 modes.
//
// Use renderer/headless for rasterization in all modes.
// Use adapter/x11 for X11 platform integration.
package x11
