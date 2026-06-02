// Package headless provides a pure-Go driver with no external display dependencies.
//
// It implements core.Driver using in-memory pixel buffers with double
// buffering, configurable DPI, cursor recording, and an in-memory clipboard.
// The headless driver is suitable for offscreen rendering, testing, and
// server-side or CI environments where no GPU, display server, or windowing
// system (X11, Wayland, EGL) is available.
//
// # Lifecycle
//
// The driver follows the core.Driver lifecycle: Init, Poll (event draining),
// Present (buffer swap), Size, Close. All lifecycle methods are safe for
// concurrent access via internal mutex locking.
//
// Architecture
//
//   - Double buffering: front (displayed) and back (rendering) pixel buffers.
//     Each Present() call swaps the buffers and records a frame.
//
//   - DPI: configurable horizontal and vertical DPI, defaulting to 96.
//
//   - Cursor recording: tracks the current cursor shape and position, with
//     an optional history of changes.
//
//   - In-memory clipboard: stores clipboard data as a map keyed by MIME type.
//
//   - Snapshot: captures the entire driver state (buffers, cursor, clipboard,
//     DPI, diagnostics) for deterministic test assertions.
//
//   - Event polling: Poll() drains queued events and serves as a deterministic
//     lifecycle step, matching the platform driver contract. Events are injected
//     via QueueEvent or the headlessTarget HandleEvent.
//
//   - Capabilities: Capabilities() returns the declared feature set. Optional
//     capabilities that are not supported return explicit ErrUnsupported errors
//     rather than panicking or silently succeeding.
//
// The headless driver does not require any platform-specific packages,
// GPU drivers, or windowing APIs. All rendering is performed into offscreen
// pixel buffers that can be read back for pixel-level assertions.
//
// Supported capabilities: HighDPI, Touch, Pointer, Keyboard, Clipboard.
// Unsupported capabilities: HardwareAccelerated, Accessibility.
//
// Missing required dependencies are reported before any side effects occur
// (see Init).
package headless
