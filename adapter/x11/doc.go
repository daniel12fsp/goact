// Package x11 provides an X11 platform driver using the pure-Go XGB
// (github.com/BurntSushi/xgb) backend.
//
// By default (no build tags), this package uses the real X11 driver which
// connects to the X display server, creates windows, polls input events,
// and manages the window lifecycle. Bar windows are placed at the
// bottom-left of the primary screen; sample windows are centred.
//
// Compile with -tags nox11 to select the stub driver, which implements
// core.Driver but returns ErrX11Unavailable for all operations. The stub
// enables compilation on platforms without X11 headers or when the XGB
// dependency is excluded.
//
// Architecture
//
//   - Real driver (driver.go, !nox11): connects via XGB, creates an X11
//     window, polls and normalises events, flushes presentation, and
//     handles WM_DELETE_WINDOW close normalisation.
//
//   - Stub driver (driver_stub.go, nox11): satisfies core.Driver at
//     compile time. Every method returns ErrX11Unavailable.
//
//   - Geometry (geometry.go): pure-computation screen positioning for
//     bar (bottom-left) and sample (centre). No X11 dependency.
//
//   - Events (events.go): normalise raw X11 events into core events
//     with deterministic testing via seam injection.
//
//   - Seams (driver_seams.go): injectable function pointers for config
//     normalisation, DPI, cursor mapping, and event normalisation.
//     Replace any seam in tests with fakes.
//
// Use adapter/headless for offscreen rendering and testkit.Driver for
// deterministic testing without any platform dependency.
package x11
