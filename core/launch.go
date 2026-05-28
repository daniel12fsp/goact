package core

// AppIdentity identifies a runnable application.
type AppIdentity string

const (
	AppBar    AppIdentity = "bar"
	AppSample AppIdentity = "sample"
)

// AppDefinition is the interface a reusable application implements.
// Apps live outside command directories and implement this contract
// so the shared runner can start, update, and close them.
type AppDefinition interface {
	// Identity returns the unique app identity.
	Identity() AppIdentity

	// Init initialises app state. Called once before the frame loop.
	// A nil error indicates successful initialisation.
	Init() error

	// HandleEvent delivers a platform or lifecycle event to the app.
	HandleEvent(event Event)

	// Update advances app state by the given delta time in seconds.
	// Called on every active frame tick.
	Update(delta float64)

	// Close releases app resources. Called during shutdown.
	Close() error
}

// LaunchMode selects the runtime execution mode.
type LaunchMode string

const (
	ModeX11     LaunchMode = "x11"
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
// --snapshot requires --headless; returns ErrInvalidConfig otherwise.
func (c LaunchConfig) ValidateSnapshot() error {
	if c.Snapshot && c.Mode != ModeHeadless {
		return ErrInvalidConfig("launch: --snapshot requires --headless")
	}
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

// RuntimeConfig aggregates all dependencies needed to launch an app.
type RuntimeConfig struct {
	// App is the application to run. Required, non-nil.
	App AppDefinition

	// LaunchConfig supplies explicit startup parameters.
	LaunchConfig LaunchConfig

	// Driver is the platform lifecycle and event source. Required.
	Driver Driver

	// Scheduler drives frame timing. Required, deterministic in tests.
	Scheduler Scheduler

	// Clock supplies time. Required, deterministic in tests.
	Clock Clock

	// TargetFPS overrides LaunchConfig.TargetFPS when set.
	TargetFPS int

	// DiagnosticsEnabled overrides LaunchConfig.DiagnosticsEnabled when set.
	DiagnosticsEnabled bool
}

// Validate checks that all required dependencies are present.
// Returns the first validation error encountered.
func (c RuntimeConfig) Validate() error {
	if c.App == nil {
		return ErrInvalidConfig("runtime: app is nil")
	}
	if c.Driver == nil {
		return ErrInvalidConfig("runtime: driver is nil")
	}
	if c.Scheduler == nil {
		return ErrInvalidConfig("runtime: scheduler is nil")
	}
	if c.Clock == nil {
		return ErrInvalidConfig("runtime: clock is nil")
	}
	if err := c.LaunchConfig.Validate(); err != nil {
		return err
	}
	return nil
}
