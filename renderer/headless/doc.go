// Package headless provides a deterministic, pure-Go MVP rasterizer that
// renders layout.DrawOps (rectangles, borders, clips, bitmap text, images)
// into RGBA framebuffers (adapter.PixelBuffer, imported as adapter).
//
// No GPU, display server, windowing system, or network is required. The
// rasterizer consumes resolved styles from styles.Registry, glyph bitmaps
// from font.Provider, and pixel data from core.PixelImageProvider.
//
// The package also provides PNG encoding and decoding for PixelBuffer
// (EncodePNG, DecodePNG, SavePNG, LoadPNG) and stable digest computation
// (Digest) for deterministic snapshot comparison.
//
// Architecture
//
//   - Rasterizer holds style and font dependencies (injected).
//   - Rasterize() processes draw ops in order, maintaining a clip stack
//     for DrawOpClip/DrawOpClipPop.
//   - Snapshot() is a convenience that creates a new PixelBuffer,
//     rasterizes ops into it, and returns it — suitable for PNG capture.
//   - Fill/sample operations clip against the current clip rect.
//   - Text is rasterized via font glyph bitmaps at the correct fg color.
//   - Images are sampled via PixelImageProvider and drawn scaled.
//   - EncodePNG / SavePNG produce PNG-format output from a PixelBuffer.
//   - Digest computes a SHA-256 hex digest of pixel data for stable
//     golden-file comparison.
//
// Performance target: under 1–2 ms per frame for typical UIs.
package headless
