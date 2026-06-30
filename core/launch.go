package core

import (
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/ui"
)

// AppDefinition is the interface a reusable application implements.
// Apps are signal-driven: the framework calls Render when any tracked
// signal changes. Goroutines owned by the app push updates to signals.
//
// AppDefinition also implements Target for identity tracking.
//
// Optional: implement WindowPlacer to control window positioning.
// Bar apps should return PlaceBarBottomLeft to dock at screen bottom.
type AppDefinition interface {
	// NodeIdentity returns the stable instance key for event routing.
	NodeIdentity() string

	// DefaultSize returns the app's preferred width and height expressions.
	// e.g. ("640px", "480px") or ("100%", "32px"). Used when LaunchOpts
	// does not override dimensions.
	DefaultSize() (width, height string)

	// Render returns the current UI node tree for the given viewport.
	// Called inside a signal.Tracker.Track scope — any signal.Get()
	// calls inside Render automatically register dependencies.
	Render(viewport flex.Rect) *ui.Node

	// Close releases app resources. Called during shutdown.
	Close() error
}

// LaunchMode selects the runtime execution mode.
type LaunchMode string

const (
	ModeX11      LaunchMode = "x11"
	ModeHeadless LaunchMode = "headless"
)

// LaunchConfig supplies explicit startup parameters near main().
// Width and height MUST be resolvable before driver initialisation.
type LaunchConfig struct {
	// Width and Height are size expressions that resolve to positive pixels.
	Width  SizeExpr
	Height SizeExpr

	// TargetFPS is the frame cadence target. Zero means default (60).
	TargetFPS int

	// Mode selects the runtime execution mode. Defaults to ModeX11.
	Mode LaunchMode

	// Snapshot requests deterministic headless snapshot output.
	Snapshot bool

	// DiagnosticsEnabled enables frame metrics and diagnostics output.
	DiagnosticsEnabled bool
}

// ValidateSnapshot validates snapshot mode preconditions.
// --snapshot is valid in both headless and X11 modes.
func (c LaunchConfig) ValidateSnapshot() error {
	return nil
}

// Validate checks that required fields are present and valid.
// Returns ErrInvalidConfig when width or height is missing or invalid.
func (c LaunchConfig) Validate() error {
	if !c.Width.Valid() {
		return ErrInvalidConfig("launch: width is missing or invalid")
	}
	if !c.Height.Valid() {
		return ErrInvalidConfig("launch: height is missing or invalid")
	}
	return nil
}

// WindowPlacer is an optional interface apps implement to control
// window positioning. Bar apps return PlaceBarBottomLeft to dock
// at the screen bottom. The default placement (when not implemented)
// centres the window on screen.
type WindowPlacer interface {
	WindowPlacement() WindowPlacement
}

// WindowOutsideClickCloser is an optional interface apps implement to request
// close on actual outside mouse clicks without closing on generic focus loss.
type WindowOutsideClickCloser interface {
	CloseOnOutsideClick() bool
}

// SurfaceOutsideClickCloser is an optional interface multi-surface apps
// implement to request close on actual outside mouse clicks for a single
// surface window.
type SurfaceOutsideClickCloser interface {
	SurfaceCloseOnOutsideClick(id string) bool
}

// AppPostInit is an optional interface apps implement to receive the
// window ID after driver initialisation. Use it for lifecycle hooks that
// depend on a valid window (e.g. embedding a system tray).
type AppPostInit interface {
	OnDriverReady(windowID uintptr)
}

// LaunchContext is the resolved, process-free runtime configuration supplied
// to apps that need to react to launch options.
type LaunchContext struct {
	Diagnostics bool
	Mode        LaunchMode
	Snapshot    bool
	FPS         int
}

// LaunchConfigurer is an optional interface apps implement to react to the
// resolved launch configuration before driver startup.
type LaunchConfigurer interface {
	ConfigureLaunch(LaunchContext) error
}

// AppCloseRequester is an optional interface apps implement to receive the
// runtime's request-close callback. Calling it enters the same shutdown path as
// window/signal shutdown.
type AppCloseRequester interface {
	SetRequestClose(func())
}

// WindowConfigCustomizer is an optional interface apps implement to customize
// the WindowConfig before driver initialisation. Use it to set monitor geometry
// for per-display window positioning in non-MultiSurface apps.
type WindowConfigCustomizer interface {
	CustomizeWindowConfig(cfg *WindowConfig)
}

// MultiSurfaceApp is an optional interface for apps that render across multiple
// independent windows (e.g. a status bar on each monitor). When implemented,
// the framework creates and manages one window per surface ID.
//
// SurfaceIDs returns the current set of active surface identifiers. IDs that
// appear across frames are kept; IDs that disappear trigger window destruction.
type MultiSurfaceApp interface {
	AppDefinition

	// SurfaceIDs returns the current set of active surface identifiers.
	SurfaceIDs() []string

	// RenderSurface returns the UI node tree for a single surface.
	// Called inside a signal.Tracker.Track scope.
	RenderSurface(id string, viewport flex.Rect) *ui.Node

	// SurfacePlacement returns the window placement for a surface.
	SurfacePlacement(id string) WindowPlacement

	// SurfaceSize returns the preferred size expressions for a surface.
	SurfaceSize(id string) (width, height string)

	// SurfaceGeometry returns the monitor's position and dimensions in pixels.
	// Used to position the window on the correct monitor.
	SurfaceGeometry(id string) (x, y, w, h int)
}

// WindowPlacement tells the driver where to position the window.
type WindowPlacement int

const (
	// PlaceCentered positions the window centred on screen (default).
	PlaceCentered WindowPlacement = iota
	// PlaceBarBottomLeft docks the window at the bottom-left edge.
	PlaceBarBottomLeft
	// PlaceFloatingCentered positions the window centred on screen as an undecorated
	// floating popup with ARGB visual for compositor transparency.
	PlaceFloatingCentered
	// PlaceFloatingBottomRight positions the window at the bottom-right of the
	// monitor, just above the bar area, as an undecorated floating popup.
	PlaceFloatingBottomRight
)

// RunConfig supplies optional parameters to core.Run.
type RunConfig struct {
	// FPS is the target frames per second. Zero means default (60).
	FPS int

	// Snapshot requests a single-frame render and PNG save, then exit.
	Snapshot bool

	// SnapshotOutput names the output PNG file. Defaults to "snapshot.png".
	SnapshotOutput string

	// Diagnostics enables per-frame JSON Lines diagnostics on stdout.
	Diagnostics bool

	// Clock supplies time. When nil, a real system clock is used.
	// Set to a testkit clock for deterministic tests.
	Clock Clock

	// ImageLoader loads pixel data for ui.Image elements.
	// When nil, images render without pixel data.
	ImageLoader func(src string) (pixels []byte, width, height int, err error)

	// Measurer provides intrinsic text measurements and glyph advances.
	// When nil, text nodes use rune-count fallback sizing.
	Measurer layout.Measurer
}
