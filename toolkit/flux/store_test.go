package flux

import (
	"sync"
	"testing"

	"toolkit/ui/components"
)

// ---------------------------------------------------------------------------
// Existing tests preserved (some extended for coverage)
// ---------------------------------------------------------------------------

func TestStoreDispatchIncrementsVersion(t *testing.T) {
	store := NewStore(State{}, nil)

	store.Dispatch(Action{Type: "test"})
	state := store.GetState()
	if state.Version != 1 {
		t.Fatalf("version = %d, want 1", state.Version)
	}
	if state.LastAction.Type != "test" {
		t.Fatalf("last action type = %q", state.LastAction.Type)
	}
}

func TestStoreSubscribe(t *testing.T) {
	store := NewStore(State{}, nil)
	called := 0
	unsub := store.Subscribe(func(State) {
		called++
	})

	store.Dispatch(Action{Type: "a"})
	unsub()
	store.Dispatch(Action{Type: "b"})

	if called != 1 {
		t.Fatalf("listener called %d times, want 1", called)
	}
}

func TestSubscribeSelectorOnlyOnChange(t *testing.T) {
	store := NewStore(State{}, WithVersioning(func(prev State, action Action) State {
		next := prev
		if next.Data == nil {
			next.Data = map[string]any{}
		}
		if action.Type == "set" {
			next.Data["value"] = action.Payload
		}
		return next
	}))

	called := 0
	last := any(nil)
	unsub := store.SubscribeSelector(
		func(s StateSnapshot) any { return s.Data["value"] },
		nil,
		func(selected any, _ StateSnapshot) {
			called++
			last = selected
		},
	)
	defer unsub()

	store.Dispatch(Action{Type: "noop"})
	store.Dispatch(Action{Type: "set", Payload: "a"})
	store.Dispatch(Action{Type: "set", Payload: "a"})
	store.Dispatch(Action{Type: "set", Payload: "b"})

	if called != 2 {
		t.Fatalf("selector listener called %d times, want 2", called)
	}
	if last != "b" {
		t.Fatalf("last = %v, want b", last)
	}
}

func TestDispatchBatchNotifiesOnce(t *testing.T) {
	store := NewStore(State{}, nil)
	called := 0
	store.Subscribe(func(StateSnapshot) { called++ })

	store.DispatchBatch(Action{Type: "a"}, Action{Type: "b"}, Action{Type: "c"})

	if called != 1 {
		t.Fatalf("listener called %d times, want 1", called)
	}
	if got := store.GetState().Version; got != 3 {
		t.Fatalf("version = %d, want 3", got)
	}
}

func TestGetStateReturnsSnapshot(t *testing.T) {
	store := NewStore(State{}, nil)
	store.Dispatch(Action{Type: "x"})

	s := store.GetState()
	s.Data["mutated"] = true

	again := store.GetState()
	if _, ok := again.Data["mutated"]; ok {
		t.Fatalf("store state was mutated through snapshot")
	}
}

func TestChainReducers(t *testing.T) {
	r1 := func(prev State, _ Action) State {
		next := prev
		next.Data["a"] = 1
		return next
	}
	r2 := func(prev State, _ Action) State {
		next := prev
		next.Data["b"] = 2
		return next
	}

	store := NewStore(State{}, WithVersioning(Chain(r1, r2)))
	store.Dispatch(Action{Type: "x"})
	state := store.GetState()
	if state.Data["a"] != 1 || state.Data["b"] != 2 {
		t.Fatalf("unexpected data: %#v", state.Data)
	}
}

// ---------------------------------------------------------------------------
// component_actions.go coverage: trivial constructors (0% → covered)
// ---------------------------------------------------------------------------

func TestComponentSetStateAction(t *testing.T) {
	patch := components.ComponentStatePatch{Value: "hello"}
	act := ComponentSetStateAction("comp1", patch)
	if act.Type != ActionComponentSetState {
		t.Fatalf("type = %q, want %q", act.Type, ActionComponentSetState)
	}
	pl, ok := act.Payload.(ComponentStateActionPayload)
	if !ok {
		t.Fatalf("payload not ComponentStateActionPayload: %T", act.Payload)
	}
	if pl.ComponentID != "comp1" {
		t.Fatalf("component ID = %q, want comp1", pl.ComponentID)
	}
	if pl.Patch.Value != "hello" {
		t.Fatalf("patch value = %v, want hello", pl.Patch.Value)
	}
}

func TestDropdownSetStateAction(t *testing.T) {
	act := DropdownSetStateAction("dd1", components.ComponentStatePatch{Value: "x"})
	if act.Type != ActionDropdownSetState {
		t.Fatalf("type = %q, want %q", act.Type, ActionDropdownSetState)
	}
	pl, ok := act.Payload.(ComponentStateActionPayload)
	if !ok {
		t.Fatalf("payload not ComponentStateActionPayload: %T", act.Payload)
	}
	if pl.ComponentID != "dd1" {
		t.Fatalf("component ID = %q, want dd1", pl.ComponentID)
	}
}

func TestSearchTowerSetStateAction(t *testing.T) {
	act := SearchTowerSetStateAction("st1", components.ComponentStatePatch{Value: "y"})
	if act.Type != ActionSearchTowerSetState {
		t.Fatalf("type = %q, want %q", act.Type, ActionSearchTowerSetState)
	}
	pl, ok := act.Payload.(ComponentStateActionPayload)
	if !ok {
		t.Fatalf("payload not ComponentStateActionPayload: %T", act.Payload)
	}
	if pl.ComponentID != "st1" {
		t.Fatalf("component ID = %q, want st1", pl.ComponentID)
	}
}

// ---------------------------------------------------------------------------
// component_reducers.go: ComponentStateReducer uncovered branches
// ---------------------------------------------------------------------------

// Covers: payload not ComponentStateActionPayload (type assertion fails)
func TestComponentStateReducer_NonMatchingPayload(t *testing.T) {
	store := NewStore(State{Data: map[string]any{"existing": true}},
		WithVersioning(Chain(ComponentStateReducer)))

	// Dispatch an action whose payload is not a ComponentStateActionPayload
	store.Dispatch(Action{Type: ActionComponentSetState, Payload: "not_a_payload"})
	s := store.GetState()
	if s.Data["existing"] != true {
		t.Fatalf("existing data was mutated: %v", s.Data["existing"])
	}
	// components key should not be set
	if _, ok := s.Data["components"]; ok {
		t.Fatalf("components should not have been added for non-matching payload")
	}
}

// Covers: payload.ComponentID == "" (empty component ID)
func TestComponentStateReducer_EmptyComponentID(t *testing.T) {
	store := NewStore(State{},
		WithVersioning(Chain(ComponentStateReducer)))

	store.Dispatch(Action{
		Type: ActionComponentSetState,
		Payload: ComponentStateActionPayload{
			ComponentID: "",
			Patch:       components.ComponentStatePatch{Value: "ignored"},
		},
	})
	s := store.GetState()
	if _, ok := s.Data["components"]; ok {
		t.Fatalf("components should not be added for empty ComponentID")
	}
}

// ---------------------------------------------------------------------------
// getComponentStateMap uncovered branches (exercised through ComponentStateReducer)
// ---------------------------------------------------------------------------

// Covers: s.Data["components"] missing
func TestComponentStateReducer_NoComponentsMap(t *testing.T) {
	store := NewStore(State{Data: map[string]any{"other": 1}},
		WithVersioning(Chain(ComponentStateReducer)))

	store.Dispatch(InputSetStateAction("inp.id", components.ComponentStatePatch{Value: "first"}))
	s := store.GetState()
	compMap, ok := s.Data["components"].(map[string]components.ComponentState)
	if !ok {
		t.Fatalf("components map not created")
	}
	if compMap["inp.id"].Value != "first" {
		t.Fatalf("component state not set: %#v", compMap)
	}
}

// Covers: s.Data["components"] has wrong type (not map[string]components.ComponentState)
func TestComponentStateReducer_WrongComponentsType(t *testing.T) {
	store := NewStore(State{Data: map[string]any{"components": "not_a_map"}},
		WithVersioning(Chain(ComponentStateReducer)))

	store.Dispatch(InputSetStateAction("inp.id", components.ComponentStatePatch{Value: "fresh"}))
	s := store.GetState()
	compMap, ok := s.Data["components"].(map[string]components.ComponentState)
	if !ok {
		t.Fatalf("components map not created/replaced after wrong type")
	}
	if compMap["inp.id"].Value != "fresh" {
		t.Fatalf("component state not set: %#v", compMap)
	}
}

// Covers: s.Data["components"] is nil map of correct type
func TestComponentStateReducer_NilComponentsMap(t *testing.T) {
	store := NewStore(State{Data: map[string]any{
		"components": (map[string]components.ComponentState)(nil),
	}}, WithVersioning(Chain(ComponentStateReducer)))

	store.Dispatch(InputSetStateAction("inp.id", components.ComponentStatePatch{Value: "from_nil"}))
	s := store.GetState()
	compMap, ok := s.Data["components"].(map[string]components.ComponentState)
	if !ok {
		t.Fatalf("components map not created from nil")
	}
	if compMap["inp.id"].Value != "from_nil" {
		t.Fatalf("component state not set from nil: %#v", compMap)
	}
}

// ---------------------------------------------------------------------------
// FocusReducer (0% → fully covered)
// ---------------------------------------------------------------------------

func TestFocusReducer_Set(t *testing.T) {
	store := NewStore(State{}, WithVersioning(Chain(FocusReducer)))

	store.Dispatch(Action{Type: ActionFocusSet, Payload: "input.search"})
	s := store.GetState()
	if s.Data["focused"] != "input.search" {
		t.Fatalf("focused = %v, want input.search", s.Data["focused"])
	}
}

func TestFocusReducer_SetNonStringPayload(t *testing.T) {
	store := NewStore(State{}, WithVersioning(Chain(FocusReducer)))

	// Set focused to a valid value first
	store.Dispatch(Action{Type: ActionFocusSet, Payload: "before"})

	// Dispatch with non-string payload — should NOT overwrite
	store.Dispatch(Action{Type: ActionFocusSet, Payload: 42})
	s := store.GetState()
	if s.Data["focused"] != "before" {
		t.Fatalf("focused = %v, want before (non-string payload ignored)", s.Data["focused"])
	}
}

func TestFocusReducer_Clear(t *testing.T) {
	store := NewStore(State{}, WithVersioning(Chain(FocusReducer)))

	store.Dispatch(Action{Type: ActionFocusSet, Payload: "search"})
	store.Dispatch(Action{Type: ActionFocusClear})
	s := store.GetState()
	if s.Data["focused"] != "" {
		t.Fatalf("focused = %v, want empty after clear", s.Data["focused"])
	}
}

func TestFocusReducer_UnknownAction(t *testing.T) {
	store := NewStore(State{}, WithVersioning(Chain(FocusReducer)))

	store.Dispatch(Action{Type: ActionFocusSet, Payload: "before"})

	// Unknown action type: focused should remain unchanged
	store.Dispatch(Action{Type: "some_other_action", Payload: "ignored"})
	s := store.GetState()
	if s.Data["focused"] != "before" {
		t.Fatalf("focused = %v, want before (unchanged by unknown action)", s.Data["focused"])
	}
}

func TestFocusReducer_NilDataInit(t *testing.T) {
	// Directly test FocusReducer with nil Data to cover the nil-data guard
	prev := State{Data: nil}
	next := FocusReducer(prev, Action{Type: ActionFocusSet, Payload: "foo"})
	if next.Data == nil {
		t.Fatalf("Data should have been initialized")
	}
	if next.Data["focused"] != "foo" {
		t.Fatalf("focused = %v, want foo", next.Data["focused"])
	}
}

// ---------------------------------------------------------------------------
// reducer.go: Chain with nil reducer, WithVersioning with nil base
// ---------------------------------------------------------------------------

func TestChainNilReducer(t *testing.T) {
	var called bool
	r1 := func(prev State, _ Action) State {
		called = true
		next := prev
		next.Data["r1"] = true
		return next
	}

	// Insert a nil reducer in the chain — should be skipped
	chained := Chain(r1, nil, r1)
	state := chained(State{Data: map[string]any{}}, Action{Type: "test"})
	if !called {
		t.Fatalf("r1 should have been called")
	}
	// Data should reflect r1 being called (and nil skipped)
	if state.Data["r1"] != true {
		t.Fatalf("expected r1=true: %#v", state.Data)
	}
}

func TestWithVersioningNilBase(t *testing.T) {
	store := NewStore(State{}, WithVersioning(nil))
	store.Dispatch(Action{Type: "test"})
	s := store.GetState()
	if s.Version != 1 {
		t.Fatalf("version = %d, want 1 (nil base should still version)", s.Version)
	}
	if s.LastAction.Type != "test" {
		t.Fatalf("last action type = %q, want test", s.LastAction.Type)
	}
}

func TestWithVersioningNilDataInit(t *testing.T) {
	// Test WithVersioning when the base reducer returns a state with nil Data
	reducer := WithVersioning(func(prev State, _ Action) State {
		// Return a state with nil Data to exercise the nil-guard in WithVersioning
		return State{Data: nil}
	})
	next := reducer(State{Data: nil}, Action{Type: "test"})
	if next.Data == nil {
		t.Fatalf("WithVersioning should initialize nil Data")
	}
	if next.Version != 1 {
		t.Fatalf("version should be 1, got %d", next.Version)
	}
}

// ---------------------------------------------------------------------------
// store.go: DispatchBatch empty, Subscribe nil, SubscribeSelector nil
// ---------------------------------------------------------------------------

func TestDispatchBatchEmpty(t *testing.T) {
	store := NewStore(State{}, nil)
	store.DispatchBatch() // no actions — should not panic
	s := store.GetState()
	if s.Version != 0 {
		t.Fatalf("version should remain 0 for empty batch")
	}
}

func TestSubscribeNilListener(t *testing.T) {
	store := NewStore(State{}, nil)
	unsub := store.Subscribe(nil)
	// Should return a no-op function
	unsub() // should not panic
	// Dispatch should not crash
	store.Dispatch(Action{Type: "test"})
}

func TestSubscribeSelectorNilArgs(t *testing.T) {
	store := NewStore(State{}, nil)

	// nil selector + nil listener
	unsub1 := store.SubscribeSelector(nil, nil, nil)
	unsub1()

	// valid selector + nil listener
	unsub2 := store.SubscribeSelector(func(StateSnapshot) any { return nil }, nil, nil)
	unsub2()

	// nil selector + valid listener
	called := false
	unsub3 := store.SubscribeSelector(nil, nil, func(any, StateSnapshot) { called = true })
	unsub3()

	store.Dispatch(Action{Type: "test"})
	if called {
		t.Fatalf("listener for nil selector should not be called")
	}
}

func TestSubscribeSelectorCustomEq(t *testing.T) {
	store := NewStore(State{}, WithVersioning(func(prev State, action Action) State {
		next := prev
		next.Data["value"] = action.Payload
		return next
	}))

	called := 0
	// Use a custom eq that says everything is equal (should suppress calls)
	store.SubscribeSelector(
		func(s StateSnapshot) any { return s.Data["value"] },
		func(prev, next any) bool { return true }, // always equal
		func(selected any, _ StateSnapshot) {
			called++
		},
	)

	store.Dispatch(Action{Type: "set", Payload: "a"})
	store.Dispatch(Action{Type: "set", Payload: "b"})
	if called != 0 {
		t.Fatalf("selector listener called %d times with always-equal eq, want 0", called)
	}
}

// ---------------------------------------------------------------------------
// collectSelectorCallbacksLocked: defensive nil-sub guard
// (we inject a nil subscription via direct map access since test is in package flux)
// ---------------------------------------------------------------------------

func TestCollectSelectorCallbacksLocked_NilSub(t *testing.T) {
	store := NewStore(State{}, WithVersioning(func(prev State, action Action) State {
		next := prev
		next.Data["v"] = action.Payload
		return next
	}))

	// First subscribe normally so the selectorListeners map has entries
	sel := func(s StateSnapshot) any { return s.Data["v"] }
	var called int
	unsub := store.SubscribeSelector(sel, nil, func(selected any, _ StateSnapshot) {
		called++
	})
	defer unsub()

	// Now inject a nil subscription via direct map access
	store.mu.Lock()
	var nilEntryID int
	for range store.selectorListeners {
		// Add a nil entry at a new id
		nilEntryID = store.nextID
		store.nextID++
		store.selectorListeners[nilEntryID] = nil
		break
	}
	store.mu.Unlock()

	store.Dispatch(Action{Type: "set", Payload: "val"})
	// Should not panic; valid listener should still have been called
	if called == 0 {
		t.Fatalf("valid selector listener should have been called")
	}

	// Clean up.
	store.mu.Lock()
	delete(store.selectorListeners, nilEntryID)
	store.mu.Unlock()
}

// Covers: sub.selector == nil || sub.listener == nil
func TestCollectSelectorCallbacksLocked_NilSelectorInSub(t *testing.T) {
	store := NewStore(State{}, WithVersioning(func(prev State, action Action) State {
		next := prev
		next.Data["v"] = action.Payload
		return next
	}))

	var called int
	unsub := store.SubscribeSelector(
		func(s StateSnapshot) any { return s.Data["v"] },
		nil,
		func(selected any, _ StateSnapshot) { called++ },
	)
	defer unsub()

	// Corrupt the subscription: set selector to nil
	store.mu.Lock()
	for _, sub := range store.selectorListeners {
		sub.selector = nil
		break
	}
	store.mu.Unlock()

	store.Dispatch(Action{Type: "set", Payload: "val"})
	// Should not panic, but the corrupted sub should not have been called either
	// The valid subscribe in the first block of this function ensures we survive dispatch.
}

// ---------------------------------------------------------------------------
// cloneMap: nil src and nested map[string]any branches
// ---------------------------------------------------------------------------

// Covers cloneMap nil src: NewStore with nil Data already hits cloneMap(nil).
// Extra explicit test using a store lifecycle that reproduces nil map clone.

func TestCloneStateNilData(t *testing.T) {
	// cloneState is called internally. NewStore with nil Data covers cloneMap(nil).
	store := NewStore(State{Data: nil}, nil)
	s := store.GetState()
	if s.Data == nil {
		t.Fatalf("stored Data should never be nil (initialised)")
	}
}

// Covers cloneMap's nested map[string]any branch
func TestCloneMapNestedMap(t *testing.T) {
	reducer := WithVersioning(func(prev State, action Action) State {
		next := prev
		if action.Type == "nested" {
			next.Data["nested"] = map[string]any{"inner": "value", "num": 42}
		}
		return next
	})
	store := NewStore(State{}, reducer)
	store.Dispatch(Action{Type: "nested"})

	s := store.GetState()
	nested, ok := s.Data["nested"].(map[string]any)
	if !ok {
		t.Fatalf("expected nested map in Data")
	}
	if nested["inner"] != "value" || nested["num"] != 42 {
		t.Fatalf("unexpected nested data: %#v", nested)
	}

	// Mutate the snapshot; original should be unaffected (cloneMap was deep enough)
	nested["inner"] = "mutated"
	s2 := store.GetState()
	nested2, ok2 := s2.Data["nested"].(map[string]any)
	if !ok2 {
		t.Fatalf("expected nested map in s2 Data")
	}
	if nested2["inner"] != "value" {
		t.Fatalf("cloneMap did not deep-copy nested map")
	}
}

// ---------------------------------------------------------------------------
// Additional coverage: DispatchBatch with selector listeners verifies
// callbacks fire only on changed selections.
// ---------------------------------------------------------------------------

func TestDispatchBatch_SelectorListeners(t *testing.T) {
	store := NewStore(State{}, WithVersioning(func(prev State, action Action) State {
		next := prev
		next.Data["count"] = action.Payload
		return next
	}))

	callCount := 0
	store.SubscribeSelector(
		func(s StateSnapshot) any { return s.Data["count"] },
		nil,
		func(selected any, _ StateSnapshot) { callCount++ },
	)

	// Batch dispatch: two actions, final count = 2
	store.DispatchBatch(
		Action{Type: "set", Payload: 1},
		Action{Type: "set", Payload: 2},
	)
	if callCount != 1 {
		t.Fatalf("selector listener called %d times (want 1 per batch)", callCount)
	}
}

// ---------------------------------------------------------------------------
// orderedListeners and multiple subscribers (already well covered, edge cases)
// ---------------------------------------------------------------------------

func TestMultipleSubscribersOrdered(t *testing.T) {
	store := NewStore(State{}, nil)
	var order []int
	var mu sync.Mutex
	for i := 0; i < 5; i++ {
		store.Subscribe(func(StateSnapshot) {
			mu.Lock()
			order = append(order, i)
			mu.Unlock()
		})
	}
	store.Dispatch(Action{Type: "test"})

	mu.Lock()
	defer mu.Unlock()
	if len(order) != 5 {
		t.Fatalf("expected 5 calls, got %d", len(order))
	}
	for i := 0; i < 5; i++ {
		if order[i] != i {
			t.Fatalf("order[%d] = %d, want %d (subscribers should fire in insertion order)", i, order[i], i)
		}
	}
}

func TestSubscribeSelectorNoInitialEmission(t *testing.T) {
	store := NewStore(State{Data: map[string]any{"v": "initial"}},
		WithVersioning(func(prev State, action Action) State { return prev }))

	var called bool
	store.SubscribeSelector(
		func(s StateSnapshot) any { return s.Data["v"] },
		nil,
		func(selected any, _ StateSnapshot) { called = true },
	)
	// SubscribeSelector stores the initial selected value but does NOT call the listener.
	// On the next dispatch with unchanged selection, listener should not fire.
	store.Dispatch(Action{Type: "noop"})
	if called {
		t.Fatalf("listener should not fire when selection unchanged")
	}
}

// ---------------------------------------------------------------------------
// Direct reducer tests (without store wrapping)
// ---------------------------------------------------------------------------

func TestChainEmpty(t *testing.T) {
	r := Chain()
	prev := State{Data: map[string]any{"x": 1}}
	next := r(prev, Action{Type: "test"})
	if next.Data["x"] != 1 {
		t.Fatalf("empty chain should be identity")
	}
}

func TestDefaultReducer(t *testing.T) {
	r := DefaultReducer
	prev := State{Version: 5, Data: map[string]any{"a": 1}}
	next := r(prev, Action{Type: "t"})
	if next.Version != 6 {
		t.Fatalf("version = %d, want 6", next.Version)
	}
	if next.LastAction.Type != "t" {
		t.Fatalf("last action = %q, want t", next.LastAction.Type)
	}
}

func TestWithVersioning_IdentityNilBase(t *testing.T) {
	r := WithVersioning(nil)
	prev := State{Data: map[string]any{"k": "v"}}
	next := r(prev, Action{Type: "x"})
	if next.Version != prev.Version+1 {
		t.Fatalf("version = %d, want %d", next.Version, prev.Version+1)
	}
	if next.Data["k"] != "v" {
		t.Fatalf("identity nil base should preserve Data")
	}
}

// ---------------------------------------------------------------------------
// ComponentStateReducer with Extra on an existing state (branch: state.Extra == nil)
// ---------------------------------------------------------------------------

func TestComponentStateReducer_ExtraOnNilExtra(t *testing.T) {
	store := NewStore(State{}, WithVersioning(Chain(ComponentStateReducer)))

	// First set a component without Extra
	store.Dispatch(InputSetStateAction("inp.id", components.ComponentStatePatch{
		Value: "v",
	}))
	// Now patch Extra onto the existing state (which has nil Extra)
	store.Dispatch(InputSetStateAction("inp.id", components.ComponentStatePatch{
		Extra: map[string]any{"cursor": 0, "selection": "none"},
	}))

	s := store.GetState()
	compMap, ok := s.Data["components"].(map[string]components.ComponentState)
	if !ok {
		t.Fatalf("components map missing from extra test")
	}
	if compMap["inp.id"].Extra["cursor"] != 0 {
		t.Fatalf("Extra not applied: %#v", compMap["inp.id"].Extra)
	}
	if compMap["inp.id"].Value != "v" {
		t.Fatalf("original value should be preserved when only Extra is patched: %v", compMap["inp.id"].Value)
	}
}

// ---------------------------------------------------------------------------
// DeepEqual guard in SubscribeSelector (when eq is provided as nil)
// ---------------------------------------------------------------------------

func TestSubscribeSelectorNilEqUsesDeepEqual(t *testing.T) {
	store := NewStore(State{}, WithVersioning(func(prev State, action Action) State {
		next := prev
		next.Data["m"] = action.Payload
		return next
	}))

	called := 0
	store.SubscribeSelector(
		func(s StateSnapshot) any { return s.Data["m"] },
		nil, // nil eq → reflect.DeepEqual
		func(selected any, _ StateSnapshot) { called++ },
	)

	// Same map value, DeepEqual should detect equality and suppress
	store.Dispatch(Action{Type: "set", Payload: map[string]int{"a": 1}})
	store.Dispatch(Action{Type: "set", Payload: map[string]int{"a": 1}})
	if called != 1 {
		t.Fatalf("called %d times, want 1 (DeepEqual should suppress second identical map)", called)
	}
}

// ---------------------------------------------------------------------------
// FocusReducer: ActionFocusClear no payload (empty string already set)
// ---------------------------------------------------------------------------

func TestFocusReducer_ClearWhenAlreadyEmpty(t *testing.T) {
	store := NewStore(State{}, WithVersioning(Chain(FocusReducer)))
	store.Dispatch(Action{Type: ActionFocusClear})
	s := store.GetState()
	if s.Data["focused"] != "" {
		t.Fatalf("focused should be empty string: %v", s.Data["focused"])
	}
}

// ---------------------------------------------------------------------------
// Meta field on Action (verify it flows through store)
// ---------------------------------------------------------------------------

func TestActionMetaPersists(t *testing.T) {
	store := NewStore(State{}, nil)
	store.Dispatch(Action{Type: "m", Meta: map[string]any{"reqID": "abc"}})
	s := store.GetState()
	if s.LastAction.Meta["reqID"] != "abc" {
		t.Fatalf("meta reqID not persisted: %v", s.LastAction.Meta)
	}
}

// ---------------------------------------------------------------------------
// applyPatch: all fields nil (no-op patch)
// ---------------------------------------------------------------------------

func TestApplyPatchNoop(t *testing.T) {
	orig := components.ComponentState{ID: "x", Value: "orig", Focused: true, Disabled: false}
	patched := applyPatch(orig, components.ComponentStatePatch{}) // all nil
	if patched.Value != "orig" || !patched.Focused || patched.Disabled {
		t.Fatalf("noop patch should not mutate: %#v", patched)
	}
}

// ---------------------------------------------------------------------------
// applyPatch: Focused and Disabled pointer fields
// ---------------------------------------------------------------------------

func TestApplyPatchFocusedDisabled(t *testing.T) {
	orig := components.ComponentState{ID: "x", Value: "orig", Focused: false, Disabled: true}
	f := true
	d := false
	patched := applyPatch(orig, components.ComponentStatePatch{Focused: &f, Disabled: &d})
	if !patched.Focused {
		t.Fatalf("Focused should be true")
	}
	if patched.Disabled {
		t.Fatalf("Disabled should be false")
	}
}

// ---------------------------------------------------------------------------
// Direct nil-guard coverage: cloneMap(nil) and ComponentStateReducer nil Data
// (never hit through store flow because NewStore pre-initialises nil Data)
// ---------------------------------------------------------------------------

func TestCloneMapNil(t *testing.T) {
	result := cloneMap(nil)
	if result == nil {
		t.Fatalf("cloneMap(nil) should return empty map, not nil")
	}
	if len(result) != 0 {
		t.Fatalf("cloneMap(nil) should return empty map, got %d entries", len(result))
	}
}

func TestComponentStateReducerNilData(t *testing.T) {
	// Call ComponentStateReducer directly with a State that has nil Data
	next := ComponentStateReducer(State{Data: nil}, Action{
		Type:    ActionComponentSetState,
		Payload: ComponentStateActionPayload{ComponentID: "c1", Patch: components.ComponentStatePatch{Value: "v"}},
	})
	if next.Data == nil {
		t.Fatalf("ComponentStateReducer should initialise nil Data")
	}
	compMap, ok := next.Data["components"].(map[string]components.ComponentState)
	if !ok {
		t.Fatalf("components map missing in nil data test")
	}
	if compMap["c1"].Value != "v" {
		t.Fatalf("unexpected value: %v", compMap["c1"].Value)
	}
}


