//go:build integration

package integration

import (
	"context"
	"sync"
	"testing"
	"time"

	baricons "bar/icons"
	"demo"
	"toolkit/automation"
	dsl "toolkit/dsl"
	uicomponent "toolkit/ui/components"
	"ui_toolkit_root/apps/apputil"
)

func TestDemo_KeyPress_BubblesToWindowAndCloses(t *testing.T) {
	apputil.EnsureBackendsRegistered()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var mu sync.Mutex
	closed := false
	onClose := func() {
		mu.Lock()
		closed = true
		mu.Unlock()
	}

	runtime := demo.NewRuntime(onClose)
	if err := runtime.Start(ctx); err != nil {
		t.Fatalf("demo.Start: %v", err)
	}
	defer runtime.Stop()

	rt, err := apputil.NewFrameworkRuntime(runtime, baricons.NewImageProvider(), apputil.RuntimeConfig{BackendTarget: "x11"})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	if err := rt.RenderFrame(ctx); err != nil {
		t.Fatalf("RenderFrame: %v", err)
	}
	runtime.RegisterComponents(rt)
	if err := rt.RenderFrame(ctx); err != nil {
		t.Fatalf("RenderFrame (after RegisterComponents): %v", err)
	}

	// Press Escape — even with no component focused, the window's onKeyPress fires.
	if err := rt.HandleKey(dsl.KeySymEscape); err != nil {
		t.Fatalf("HandleKey: %v", err)
	}

	mu.Lock()
	if !closed {
		t.Fatal("expected onClose to be called after Escape on unfocused window")
	}
	mu.Unlock()
}

func TestDemo_KeyPress_BubblesThroughFocusedComponent(t *testing.T) {
	apputil.EnsureBackendsRegistered()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var mu sync.Mutex
	closed := false
	onClose := func() {
		mu.Lock()
		closed = true
		mu.Unlock()
	}

	runtime := demo.NewRuntime(onClose)
	if err := runtime.Start(ctx); err != nil {
		t.Fatalf("demo.Start: %v", err)
	}
	defer runtime.Stop()

	rt, err := apputil.NewFrameworkRuntime(runtime, baricons.NewImageProvider(), apputil.RuntimeConfig{BackendTarget: "x11"})
	if err != nil {
		t.Fatalf("NewFrameworkRuntime: %v", err)
	}
	defer rt.Close()

	if err := rt.RenderFrame(ctx); err != nil {
		t.Fatalf("RenderFrame: %v", err)
	}
	runtime.RegisterComponents(rt)
	if err := rt.RenderFrame(ctx); err != nil {
		t.Fatalf("RenderFrame (after RegisterComponents): %v", err)
	}

	// Focus the input, then press Escape — input blurs itself, then event bubbles
	// to the window's onKeyPress and closes.
	exec := automation.NewExecutor(rt, rt, rt)
	steps := []automation.Step{
		{Action: automation.ActionClick, ComponentID: "demo-city-input"},
		{Assert: automation.AssertFocusedEquals, ComponentID: "demo-city-input"},
		{Action: automation.ActionKeyPress, Value: uint32(uicomponent.KeySymEscape)},
	}

	if err := exec.Execute(ctx, steps); err != nil {
		t.Fatalf("automation.Execute: %v", err)
	}

	mu.Lock()
	if !closed {
		t.Fatal("expected onClose to be called after Escape with focused input")
	}
	mu.Unlock()
}
