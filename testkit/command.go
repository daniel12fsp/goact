package testkit

import (
	"errors"
	"fmt"
	"time"

	"toolkit/core"
)

// CommandHarness provides primitives for testing command entry points
// that use the shared runner and runtime. It creates deterministic
// components and exposes methods to run through lifecycle phases.
type CommandHarness struct {
	Harness *Harness
	App     core.AppDefinition

	// LastResult is set after RunWithConfig completes.
	LastResult core.RunnerResult
}

// NewCommandHarness creates a CommandHarness with deterministic
// components for the given app and surface dimensions.
func NewCommandHarness(app core.AppDefinition, width, height int) *CommandHarness {
	return &CommandHarness{
		Harness: NewHarness(width, height),
		App:     app,
	}
}

// NewCommandHarnessWithFPS creates a CommandHarness with a custom FPS.
func NewCommandHarnessWithFPS(app core.AppDefinition, width, height int, fps float64) *CommandHarness {
	return &CommandHarness{
		Harness: NewHarnessWithFPS(width, height, fps),
		App:     app,
	}
}

// RunWithConfig runs the given RuntimeConfig through the runner.
// Blocks until the runner exits (simulated by scheduler Stop).
// Returns the RunnerResult and stores it in LastResult.
//
// This is intended for testing command-level wiring through the
// shared runner with deterministic components.
func (ch *CommandHarness) RunWithConfig(cfg core.RuntimeConfig) core.RunnerResult {
	cfg.App = ch.App
	cfg.Driver = ch.Harness.Driver
	cfg.Scheduler = ch.Harness.Scheduler
	cfg.Clock = ch.Harness.Clock

	// Validate config before running.
	if err := cfg.Validate(); err != nil {
		result := core.RunnerResult{
			App:   ch.App.Identity(),
			State: core.LifecycleFailed,
			Error: err,
		}
		ch.LastResult = result
		return result
	}

	// Run the runner in a goroutine so we can stop it from outside.
	resultCh := make(chan core.RunnerResult, 1)
	go func() {
		result := runConfig(cfg)
		resultCh <- result
	}()

	// Signal the scheduler to stop after a short delay so the app
	// has time to initialize. In real usage the runner's lifecycle
	// (close source) triggers the stop; here we simulate it.
	// We give the goroutine 50ms to start and then stop the scheduler.
	time.Sleep(10 * time.Millisecond)
	ch.Harness.Scheduler.Stop()

	// Wait for the runner to finish or timeout.
	select {
	case result := <-resultCh:
		ch.LastResult = result
		return result
	case <-time.After(5 * time.Second):
		result := <-resultCh
		ch.LastResult = result
		return result
	}
}

// Tick is a convenience method that advances the harness clock and
// triggers scheduler callbacks.
func (ch *CommandHarness) Tick(d time.Duration) {
	ch.Harness.Tick(d)
}

// Snapshot builds a RuntimeSnapshot from current harness state.
func (ch *CommandHarness) Snapshot() core.RuntimeSnapshot {
	return ch.Harness.BuildSnapshot()
}

// runConfig runs a RuntimeConfig through a basic runner loop.
// This is a lightweight deterministic runner used for testing.
func runConfig(cfg core.RuntimeConfig) core.RunnerResult {
	app := cfg.App

	if err := app.Init(); err != nil {
		return core.RunnerResult{
			App:   app.Identity(),
			State: core.LifecycleFailed,
			Error: fmt.Errorf("app init: %w", err),
		}
	}

	// Run the scheduler (blocks until Stop).
	if err := cfg.Scheduler.Run(); err != nil {
		if cerr := app.Close(); cerr != nil {
			err = fmt.Errorf("scheduler: %w; close: %w", err, cerr)
		}
		return core.RunnerResult{
			App:   app.Identity(),
			State: core.LifecycleFailed,
			Error: fmt.Errorf("scheduler: %w", err),
		}
	}

	if err := app.Close(); err != nil {
		return core.RunnerResult{
			App:         app.Identity(),
			State:       core.LifecycleExited,
			CloseSource: core.CloseSourceApp,
			Error:       fmt.Errorf("app close: %w", err),
		}
	}

	return core.RunnerResult{
		App:         app.Identity(),
		State:       core.LifecycleExited,
		CloseSource: core.CloseSourceApp,
	}
}

// ErrUnsupported is returned by testkit components when a requested
// optional capability is not supported by the fake implementation.
var ErrUnsupported = fmt.Errorf("testkit: unsupported capability")

// IsUnsupported reports whether err indicates an unsupported capability.
func IsUnsupported(err error) bool {
	return errors.Is(err, ErrUnsupported)
}
