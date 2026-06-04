package core

import (
	"toolkit/flex"
	"toolkit/render"
)

// AppIdentity identifies a runnable application.
type AppIdentity string

const (
	AppBar    AppIdentity = "bar"
	AppSample AppIdentity = "sample"
)

// AppDefinition is the interface a reusable application implements.
// Apps are signal-driven: the framework calls Render when any tracked
// signal changes. Goroutines owned by the app push updates to signals.
//
// AppDefinition also implements Target so it can be used directly
// with the event pipeline.
type AppDefinition interface {
	Target

	// Identity returns the unique app identity.
	Identity() AppIdentity

	// Render returns the current render tree for the given viewport.
	// Called inside a signal.Tracker.Track scope — any signal.Get()
	// calls inside Render automatically register dependencies.
	Render(viewport flex.Rect) *render.RenderTree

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

// RunConfig supplies optional parameters to core.Run.
type RunConfig struct {
	// FPS is the target frames per second. Zero means default (60).
	FPS int

	// ImageProviders supplies pixel image sources for rasterisation.
	ImageProviders map[string]PixelImageProvider

	// Snapshot requests a single-frame render and PNG save, then exit.
	Snapshot bool

	// SnapshotOutput names the output PNG file. Defaults to "snapshot.png".
	SnapshotOutput string

	// Diagnostics enables per-frame JSON Lines diagnostics on stdout.
	Diagnostics bool

	// Clock supplies time. When nil, a real system clock is used.
	// Set to a testkit clock for deterministic tests.
	Clock Clock
}

// Starter is an optional interface apps implement when they need to
// start background goroutines after construction but before the
// render loop begins.
type Starter interface {
	Start() error
}
