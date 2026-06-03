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
	if err := cfg.Validate(); err != nil {
		return RunnerResult{App: appIdentity(cfg.App), State: LifecycleFailed, Error: err}
	}

	lc := NewLifecycleStateMachine()

	if _, err := lc.Transition(LifecycleStartRequested); err != nil {
		return RunnerResult{App: appIdentity(cfg.App), State: lc.State(), Error: err}
	}

	if err := r.initDriverAndApp(cfg, lc); err != nil {
		return RunnerResult{App: cfg.App.Identity(), State: LifecycleFailed, Error: err}
	}

	if _, err := lc.Transition(LifecycleInitSucceeded); err != nil {
		return RunnerResult{App: cfg.App.Identity(), State: lc.State(), Error: err}
	}

	closeSource, runErr := r.runLoop(cfg, lc)

	return r.finalize(cfg, lc, closeSource, runErr)
}

func (r *AppRunner) initDriverAndApp(cfg RuntimeConfig, lc *LifecycleStateMachine) error {
	widthPx, heightPx := cfg.LaunchConfig.Width.ResolvedPixels, cfg.LaunchConfig.Height.ResolvedPixels
	if widthPx <= 0 {
		widthPx = 800
	}
	if heightPx <= 0 {
		heightPx = 600
	}
	if _, err := cfg.Driver.Init(WindowConfig{Width: widthPx, Height: heightPx}); err != nil {
		if _, tre := lc.Transition(LifecycleInitFailed); tre != nil {
			err = fmt.Errorf("init failed: %w; transition error: %w", err, tre)
		}
		return err
	}
	if err := cfg.App.Init(); err != nil {
		if cerr := cfg.Driver.Close(); cerr != nil {
			err = fmt.Errorf("init failed: %w; driver close: %w", err, cerr)
		}
		if _, tre := lc.Transition(LifecycleInitFailed); tre != nil {
			err = fmt.Errorf("init failed: %w; transition error: %w", err, tre)
		}
		return err
	}
	return nil
}

func (r *AppRunner) runLoop(cfg RuntimeConfig, lc *LifecycleStateMachine) (CloseSource, error) {
	targetFPS := cfg.TargetFPS
	if targetFPS <= 0 {
		targetFPS = 60
	}
	rt := NewRuntime(cfg.Clock, float64(targetFPS))
	fl := NewFrameLoop(cfg.Scheduler, rt, cfg.Driver)

	fl.OnFrame(func(now time.Time) {
		if lc.State() == LifecycleRunning {
			cfg.App.Update(0)
		}
	})

	if cfg.DiagnosticsEnabled || cfg.LaunchConfig.DiagnosticsEnabled {
		fl.SetDiagnosticsHook(func(diag FrameDiagnostics) { _ = diag })
	}

	runErr := fl.Run()
	var cs CloseSource
	if runErr != nil {
		if _, terr := lc.Transition(LifecycleFatalError); terr != nil {
			runErr = fmt.Errorf("%w; transition error: %w", runErr, terr)
		}
	} else {
		if _, terr := lc.Transition(LifecycleCloseRequested); terr != nil {
			runErr = terr
		}
	}
	cs = CloseSourceWindow
	return cs, runErr
}

func (r *AppRunner) finalize(cfg RuntimeConfig, lc *LifecycleStateMachine, closeSource CloseSource, runErr error) RunnerResult {
	driverErr := cfg.Driver.Close()
	appErr := cfg.App.Close()

	if runErr != nil {
		driverErr = fmt.Errorf("run error: %w; driver close: %w", runErr, driverErr)
	}
	if driverErr != nil || appErr != nil {
		if _, err := lc.Transition(LifecycleCleanupFailed); err != nil {
			return RunnerResult{
				App: cfg.App.Identity(), State: LifecycleFailed, CloseSource: closeSource,
				Error: fmt.Errorf("cleanup: driver=%w, app=%w; transition error: %w", driverErr, appErr, err),
			}
		}
		return RunnerResult{
			App: cfg.App.Identity(), State: LifecycleFailed, CloseSource: closeSource,
			Error: fmt.Errorf("cleanup: driver=%w, app=%w", driverErr, appErr),
		}
	}

	if _, err := lc.Transition(LifecycleCleanupSucceeded); err != nil {
		return RunnerResult{
			App: cfg.App.Identity(), State: LifecycleFailed, CloseSource: closeSource,
			Error: fmt.Errorf("cleanup ok but transition failed: %w", err),
		}
	}

	return RunnerResult{App: cfg.App.Identity(), State: LifecycleExited, CloseSource: closeSource}
}
