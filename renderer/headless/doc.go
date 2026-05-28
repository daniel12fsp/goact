// Package headless provides a deterministic, pure-Go MVP rasterizer that
// renders layout.DrawOps (rectangles, borders, clips, bitmap text, images)
// into RGBA framebuffers (adapter.PixelBuffer, imported as adapter).
//
// No GPU, display server, windowing system, or network is required. The
// rasterizer consumes resolved styles from styles.Registry, glyph bitmaps
// from font.Provider, and pixel data from core.PixelImageProvider.
//
// Architecture
//
//   - Rasterizer holds style and font dependencies (injected).
//   - Rasterize() processes draw ops in order, maintaining a clip stack
//     for DrawOpClip/DrawOpClipPop.
//   - Fill/sample operations clip against the current clip rect.
//   - Text is rasterized via font glyph bitmaps at the correct fg color.
//   - Images are sampled via PixelImageProvider and drawn scaled.
//
// Performance target: under 1–2 ms per frame for typical UIs.
package headless
