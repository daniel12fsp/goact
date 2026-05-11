//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	baricons "bar/icons"
	"demo"
	"toolkit/automation"
	"ui_toolkit_root/apps/apputil"
)

func TestDemo_Automation_ClickFocusesInput(t *testing.T) {
	apputil.EnsureBackendsRegistered()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	runtime := demo.NewRuntime(func() {})
	if err := runtime.Start(ctx); err != nil {
		t.Fatalf("demo.Start: %v", err)
	}
	defer runtime.Stop()

	rt, err := apputil.NewFrameworkRuntime(runtime, baricons.NewImageProvider(), apputil.RuntimeConfig{BackendTarget: "x11"})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	// Ensure click regions exist for the current UI.
	if err := rt.RenderFrame(ctx); err != nil {
		t.Fatalf("RenderFrame: %v", err)
	}
	// Ensure state components (including demo-input) are registered.
	runtime.RegisterComponents(rt)
	if err := rt.RenderFrame(ctx); err != nil {
		t.Fatalf("RenderFrame (after RegisterComponents): %v", err)
	}

	exec := automation.NewExecutor(rt, rt, rt)
	steps := []automation.Step{
		{Action: automation.ActionClick, ComponentID: "demo-city-input"},
		{Assert: automation.AssertFocusedEquals, ComponentID: "demo-city-input"},
	}

	if err := exec.Execute(ctx, steps); err != nil {
		t.Fatalf("automation.Execute: %v", err)
	}
}

func TestDemo_Automation_ClickTypeAssertsValue(t *testing.T) {
	apputil.EnsureBackendsRegistered()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	runtime := demo.NewRuntime(func() {})
	if err := runtime.Start(ctx); err != nil {
		t.Fatalf("demo.Start: %v", err)
	}
	defer runtime.Stop()

	rt, err := apputil.NewFrameworkRuntime(runtime, baricons.NewImageProvider(), apputil.RuntimeConfig{BackendTarget: "x11"})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	// Ensure click regions exist for the current UI.
	if err := rt.RenderFrame(ctx); err != nil {
		t.Fatalf("RenderFrame: %v", err)
	}
	// Ensure state components (including demo-input) are registered.
	runtime.RegisterComponents(rt)
	if err := rt.RenderFrame(ctx); err != nil {
		t.Fatalf("RenderFrame (after RegisterComponents): %v", err)
	}

	exec := automation.NewExecutor(rt, rt, rt)
	steps := []automation.Step{
		{Action: automation.ActionClick, ComponentID: "demo-city-input"},
		{Assert: automation.AssertFocusedEquals, ComponentID: "demo-city-input"},
		{Action: automation.ActionTypeText, ComponentID: "demo-city-input", Text: "hi"},
		{Assert: automation.AssertComponentValueEquals, ComponentID: "demo-city-input", Value: "hi"},
	}

	if err := exec.Execute(ctx, steps); err != nil {
		t.Fatalf("automation.Execute: %v", err)
	}
}
