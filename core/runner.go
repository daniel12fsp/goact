package core

// RunnerResult describes how a Run completed.
type RunnerResult struct {
	// Identity of the app that ran.
	App AppIdentity

	// State is the lifecycle state when Run returned.
	State LifecycleState

	// CloseSource describes how shutdown was triggered, if applicable.
	CloseSource CloseSource

	// Error is non-nil when the runtime failed.
	Error error
}

// Runner launches an app with an injected configuration and manages
// its full lifecycle: init, run, and shutdown.
type Runner interface {
	// Run launches the app with the given configuration and blocks
	// until the runtime exits (normally or with an error).
	// Validate the RuntimeConfig before any side effects occur.
	// Returns a RunnerResult describing how execution finished.
	Run(cfg RuntimeConfig) RunnerResult
}
