package framework

// LaunchOpts configures framework.Launch. Zero values trigger sensible defaults:
// dimensions from app.DefaultSize(), mode "x11", 60 FPS.
type LaunchOpts struct {
	// Width overrides the app's default width expression (e.g. "640px", "100%").
	Width string

	// Height overrides the app's default height expression (e.g. "480px", "32px").
	Height string

	// FPS is the target frames per second. 0 means default (60).
	FPS int

	// Mode selects the runtime execution mode: "x11" or "headless".
	// Empty defaults to "x11".
	Mode string

	// Snapshot names the output PNG file for single-frame capture.
	// When empty, no snapshot is taken and the render loop starts.
	Snapshot string

	// Diagnostics enables per-frame JSON Lines diagnostics on stdout.
	Diagnostics bool

	// AssetDir is the base directory for relative image paths.
	// Relative paths passed to ui.Image (e.g. "icon.svg") are resolved
	// against this directory. Absolute paths pass through unchanged.
	// Empty means no resolution (paths used as-is).
	AssetDir string

	// TrayService provides the system tray host for the bar traybar component.
	// When nil, no system tray is available. The framework calls Start/Stop
	// on the tray service during launch/shutdown.
	TrayService interface {
		Start(windowID uintptr) error
		Stop() error
	}
}
