//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	baricons "bar/icons"
	"demo"
	"toolkit/apputil"
	"toolkit/automation"
	uicomponent "toolkit/ui/components"
)

func TestDemo_SuggestInput_ArrowKeysNavigateAndSelect(t *testing.T) {
	apputil.EnsureBackendsRegistered()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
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

	if err := rt.RenderFrame(ctx); err != nil {
		t.Fatalf("RenderFrame: %v", err)
	}
	runtime.RegisterComponents(rt)
	if err := rt.RenderFrame(ctx); err != nil {
		t.Fatalf("RenderFrame (after RegisterComponents): %v", err)
	}

	exec := automation.NewExecutor(rt, rt, rt)

	// Click input, type "man", wait for render to settle.
	setup := []automation.Step{
		{Action: automation.ActionClick, ComponentID: "demo-city-input"},
		{Assert: automation.AssertFocusedEquals, ComponentID: "demo-city-input"},
		{Action: automation.ActionTypeText, ComponentID: "demo-city-input", Text: "man"},
		{Action: automation.ActionWait, TimeoutMS: 3000},
	}
	if err := exec.Execute(ctx, setup); err != nil {
		t.Fatalf("automation.Execute (setup): %v", err)
	}

	// Verify the city list component exists.
	state, ok := rt.GetState("demo-city-list")
	if !ok {
		t.Fatal("demo-city-list component not found in store")
	}
	if state.ID != "demo-city-list" {
		t.Errorf("unexpected component ID: %q", state.ID)
	}

	// --- Arrow-down: select index 0 → 1 ---
	if err := rt.HandleKey(uicomponent.KeySymArrowDown); err != nil {
		t.Fatalf("HandleKey ArrowDown: %v", err)
	}
	navSteps1 := []automation.Step{
		{Action: automation.ActionWait, TimeoutMS: 3000},
	}
	if err := exec.Execute(ctx, navSteps1); err != nil {
		t.Fatalf("wait after ArrowDown: %v", err)
	}
	state, ok = rt.GetState("demo-city-list")
	if !ok {
		t.Fatal("demo-city-list not found after ArrowDown")
	}
	if idx, _ := state.Extra["selectedIndex"].(int); idx != 1 {
		t.Errorf("after ArrowDown, expected selectedIndex=1, got %d (extra=%v)", idx, state.Extra)
	}

	// --- Arrow-down again: index 1 → 2 ---
	if err := rt.HandleKey(uicomponent.KeySymArrowDown); err != nil {
		t.Fatalf("HandleKey ArrowDown 2: %v", err)
	}
	navSteps2 := []automation.Step{
		{Action: automation.ActionWait, TimeoutMS: 3000},
	}
	if err := exec.Execute(ctx, navSteps2); err != nil {
		t.Fatalf("wait after ArrowDown 2: %v", err)
	}
	state, ok = rt.GetState("demo-city-list")
	if !ok {
		t.Fatal("demo-city-list not found after second ArrowDown")
	}
	if idx, _ := state.Extra["selectedIndex"].(int); idx != 2 {
		t.Errorf("after second ArrowDown, expected selectedIndex=2, got %d", idx)
	}

	// --- Arrow-up: index 2 → 1 ---
	if err := rt.HandleKey(uicomponent.KeySymArrowUp); err != nil {
		t.Fatalf("HandleKey ArrowUp: %v", err)
	}
	navSteps3 := []automation.Step{
		{Action: automation.ActionWait, TimeoutMS: 3000},
	}
	if err := exec.Execute(ctx, navSteps3); err != nil {
		t.Fatalf("wait after ArrowUp: %v", err)
	}
	state, ok = rt.GetState("demo-city-list")
	if !ok {
		t.Fatal("demo-city-list not found after ArrowUp")
	}
	if idx, _ := state.Extra["selectedIndex"].(int); idx != 1 {
		t.Errorf("after ArrowUp, expected selectedIndex=1, got %d", idx)
	}

	// --- Arrow-up again: index 1 → 0 ---
	if err := rt.HandleKey(uicomponent.KeySymArrowUp); err != nil {
		t.Fatalf("HandleKey ArrowUp 2: %v", err)
	}
	navSteps4 := []automation.Step{
		{Action: automation.ActionWait, TimeoutMS: 3000},
	}
	if err := exec.Execute(ctx, navSteps4); err != nil {
		t.Fatalf("wait after ArrowUp 2: %v", err)
	}
	state, ok = rt.GetState("demo-city-list")
	if !ok {
		t.Fatal("demo-city-list not found after second ArrowUp")
	}
	if idx, _ := state.Extra["selectedIndex"].(int); idx != 0 {
		t.Errorf("after second ArrowUp, expected selectedIndex=0, got %d", idx)
	}

	// --- Arrow-up wraps to last item ---
	if err := rt.HandleKey(uicomponent.KeySymArrowUp); err != nil {
		t.Fatalf("HandleKey ArrowUp (wrap): %v", err)
	}
	navSteps5 := []automation.Step{
		{Action: automation.ActionWait, TimeoutMS: 3000},
	}
	if err := exec.Execute(ctx, navSteps5); err != nil {
		t.Fatalf("wait after ArrowUp wrap: %v", err)
	}
	state, ok = rt.GetState("demo-city-list")
	if !ok {
		t.Fatal("demo-city-list not found after ArrowUp wrap")
	}
	idx, _ := state.Extra["selectedIndex"].(int)
	if idx < 1 {
		t.Errorf("after ArrowUp wrap, expected selectedIndex >= 1 (wrapped to last), got %d", idx)
	}
	t.Logf("wrapped index after arrow-up from 0: %d (total results in Extra=%v)", idx, state.Extra)
}

func TestDemo_SuggestInput_EnterSelectsHighlightedItem(t *testing.T) {
	apputil.EnsureBackendsRegistered()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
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

	if err := rt.RenderFrame(ctx); err != nil {
		t.Fatalf("RenderFrame: %v", err)
	}
	runtime.RegisterComponents(rt)
	if err := rt.RenderFrame(ctx); err != nil {
		t.Fatalf("RenderFrame (after RegisterComponents): %v", err)
	}

	exec := automation.NewExecutor(rt, rt, rt)

	// Focus input and type "man" to get filtered results.
	setup := []automation.Step{
		{Action: automation.ActionClick, ComponentID: "demo-city-input"},
		{Assert: automation.AssertFocusedEquals, ComponentID: "demo-city-input"},
		{Action: automation.ActionTypeText, ComponentID: "demo-city-input", Text: "man"},
		{Action: automation.ActionWait, TimeoutMS: 3000},
	}
	if err := exec.Execute(ctx, setup); err != nil {
		t.Fatalf("automation.Execute (setup): %v", err)
	}

	// Arrow-down to move selection to index 1.
	if err := rt.HandleKey(uicomponent.KeySymArrowDown); err != nil {
		t.Fatalf("HandleKey ArrowDown: %v", err)
	}
	navSteps := []automation.Step{
		{Action: automation.ActionWait, TimeoutMS: 3000},
	}
	if err := exec.Execute(ctx, navSteps); err != nil {
		t.Fatalf("wait after ArrowDown: %v", err)
	}

	state, ok := rt.GetState("demo-city-list")
	if !ok {
		t.Fatal("demo-city-list not found")
	}
	idx, _ := state.Extra["selectedIndex"].(int)
	t.Logf("selectedIndex after ArrowDown: %d", idx)

	// Press Enter to select the highlighted item.
	if err := rt.HandleKey(uicomponent.KeySymEnter); err != nil {
		t.Fatalf("HandleKey Enter: %v", err)
	}
	enterSteps := []automation.Step{
		{Action: automation.ActionWait, TimeoutMS: 3000},
	}
	if err := exec.Execute(ctx, enterSteps); err != nil {
		t.Fatalf("wait after Enter: %v", err)
	}

	// Verify no crash — state remains readable after selection.
	state, ok = rt.GetState("demo-city-list")
	if !ok {
		t.Fatal("demo-city-list not found after Enter")
	}
	t.Logf("state after Enter: id=%s value=%v extra=%v", state.ID, state.Value, state.Extra)
}
