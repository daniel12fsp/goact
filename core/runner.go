package core

import (
	"fmt"
	"time"
)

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

// AppRunner is the concrete implementation of Runner.
// It validates config, manages lifecycle transitions, initialises
// driver and app, runs the frame loop, and coordinates shutdown.
type AppRunner struct{}

// NewAppRunner creates an AppRunner.
func NewAppRunner() *AppRunner {
	return &AppRunner{}
}

// appIdentity safely extracts the app identity, returning empty string when nil.
func appIdentity(app AppDefinition) AppIdentity {
	if app == nil {
		return ""
	}
	return app.Identity()
}

// Run validates config, orchestrates lifecycle, runs the frame loop,
// and returns the final result.
func (r *AppRunner) Run(cfg RuntimeConfig) RunnerResult {
	// 1. Validate config before any side effects.
	if err := cfg.Validate(); err != nil {
		return RunnerResult{
			App:   appIdentity(cfg.App),
			State: LifecycleFailed,
			Error: err,
		}
	}

	// 2. Create lifecycle state machine.
	lc := NewLifecycleStateMachine()

	// 3. Start (NotStarted -> Initializing).
	if _, err := lc.Transition(LifecycleStartRequested); err != nil {
		return RunnerResult{
			App:   appIdentity(cfg.App),
			State: lc.State(),
			Error: err,
		}
	}

	// 4. Resolve size expressions if not already done.
	widthPx, heightPx := cfg.LaunchConfig.Width.ResolvedPixels, cfg.LaunchConfig.Height.ResolvedPixels
	if widthPx <= 0 {
		widthPx = 800 // fallback default
	}
	if heightPx <= 0 {
		heightPx = 600
	}
	windowCfg := WindowConfig{
		Width:  widthPx,
		Height: heightPx,
	}
	if _, err := cfg.Driver.Init(windowCfg); err != nil {
		lc.Transition(LifecycleInitFailed)
		return RunnerResult{
			App:   cfg.App.Identity(),
			State: LifecycleFailed,
			Error: err,
		}
	}

	// 5. Initialize app.
	if err := cfg.App.Init(); err != nil {
		cfg.Driver.Close()
		lc.Transition(LifecycleInitFailed)
		return RunnerResult{
			App:   cfg.App.Identity(),
			State: LifecycleFailed,
			Error: err,
		}
	}

	// 6. Transition to Running.
	if _, err := lc.Transition(LifecycleInitSucceeded); err != nil {
		cfg.Driver.Close()
		cfg.App.Close()
		return RunnerResult{
			App:   cfg.App.Identity(),
			State: lc.State(),
			Error: err,
		}
	}

	// 7. Create Runtime and FrameLoop.
	targetFPS := cfg.TargetFPS
	if targetFPS <= 0 {
		targetFPS = 60
	}
	rt := NewRuntime(cfg.Clock, float64(targetFPS))
	fl := NewFrameLoop(cfg.Scheduler, rt, cfg.Driver)

	// 8. Wire onFrame callback for app updates.
	var closeSource CloseSource
	fl.OnFrame(func(now time.Time) {
		if lc.State() == LifecycleRunning {
			cfg.App.Update(0)
		}
	})

	// 9. Wire diagnostics hook when enabled.
	if cfg.DiagnosticsEnabled || cfg.LaunchConfig.DiagnosticsEnabled {
		fl.SetDiagnosticsHook(func(diag FrameDiagnostics) {
			_ = diag
		})
	}

	// 10. Run the frame loop (blocks until scheduler stops).
	runErr := fl.Run()

	// 11. Handle close/fatal lifecycle transition.
	if runErr != nil {
		lc.Transition(LifecycleFatalError)
	} else {
		lc.Transition(LifecycleCloseRequested)
	}
	closeSource = CloseSourceWindow

	// 12. Cleanup: driver then app.
	driverErr := cfg.Driver.Close()
	appErr := cfg.App.Close()

	if driverErr != nil || appErr != nil {
		lc.Transition(LifecycleCleanupFailed)
		return RunnerResult{
			App:         cfg.App.Identity(),
			State:       LifecycleFailed,
			CloseSource: closeSource,
			Error:       fmt.Errorf("cleanup: driver=%v, app=%v", driverErr, appErr),
		}
	}

	lc.Transition(LifecycleCleanupSucceeded)

	return RunnerResult{
		App:         cfg.App.Identity(),
		State:       LifecycleExited,
		CloseSource: closeSource,
	}
}
