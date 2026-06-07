package core

import (
	"errors"
	"testing"

	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
)

// kindInputField mirrors dsl.KindInputField (render.Kind 201) to avoid
// importing dsl → image → core (import cycle in test).
const kindInputField render.Kind = 201

func TestPipelineClickActionDispatch(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("btn")

	// Set up a hit region for a button.
	region := layout.HitRegion{
		Rect:     flex.Rect{X: 0, Y: 0, Width: 100, Height: 40},
		Action:   "sample:increment",
		Z:        1,
		NodeKind: 200, // KindButton equivalent
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	// Process a click at (50, 20) — inside the button.
	events := []Event{{
		Type: EventClick,
		Data: PointerEventData{X: 50, Y: 20, Button: 1, Source: "test"},
	}}

	handled := p.Process(events, rec)
	if !handled {
		t.Error("expected click to be handled")
	}

	// The target should have received the click event.
	if len(rec.events) < 1 {
		t.Fatal("expected at least 1 event on recorder")
	}
	// The app-level event is dispatched as a string action.
	foundClick := false
	for _, e := range rec.events {
		if e.Type == EventClick {
			foundClick = true
			if s, ok := e.Data.(string); ok && s != "sample:increment" {
				t.Errorf("click data = %q, want %q", s, "sample:increment")
			}
			break
		}
	}
	if !foundClick {
		t.Error("no EventClick dispatched to app")
	}
}

func TestPipelineClickMiss(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("btn")

	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 40},
		Action: "sample:increment",
		Z:      1,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	// Click outside the hit region.
	events := []Event{{
		Type: EventClick,
		Data: PointerEventData{X: 200, Y: 200, Button: 1, Source: "test"},
	}}

	handled := p.Process(events, rec)
	if handled {
		t.Error("missed click should not be handled")
	}
}

func TestPipelineFocusOnClick(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()

	// Create a fake input binding.
	b := &fakeInputBinding{}
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: b,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	events := []Event{{
		Type: EventClick,
		Data: PointerEventData{X: 50, Y: 15, Button: 1, Source: "test"},
	}}

	p.Process(events, rec)

	// Click on input should set focus.
	focused := p.fm.Focused()
	if focused != rec {
		t.Errorf("Focused() = %v, want %v", focused, rec)
	}
}

func TestPipelineKeyToFocusedInput(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	b := &fakeInputBinding{}
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: b,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	// Focus the input first.
	p.fm.Focus(rec)

	// Send a keydown event.
	events := []Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Rune: 'a', Source: "test"},
	}}

	handled := p.Process(events, rec)
	if !handled {
		t.Error("keydown on focused input should be handled when binding reports changed")
	}
	if !b.applied {
		t.Error("binding.ApplyEvent was not called")
	}
}

func TestPipelineKeyIgnoredWithoutFocus(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("app")

	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 100},
		Action: "view",
		Z:      1,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	// No focused target.
	events := []Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Rune: 'x', Source: "test"},
	}}

	handled := p.Process(events, rec)
	if handled {
		t.Error("keydown without focus should not be handled")
	}
}

func TestPipelineEventChangeEmitted(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	b := &fakeInputBinding{}
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: b,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	p.fm.Focus(rec)

	events := []Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Rune: 'z', Source: "test"},
	}}

	p.Process(events, rec)

	// Check EventChange was dispatched to the focused target.
	foundChange := false
	for _, e := range rec.events {
		if e.Type == EventChange {
			foundChange = true
			break
		}
	}
	if !foundChange {
		t.Error("EventChange was not dispatched after input mutation")
	}
}

func TestPipelineBlurOnFocusChange(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	b := &fakeInputBinding{}
	rec1 := newRecorder("input1")
	rec2 := newRecorder("input2")

	region1 := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 100, Height: 30},
		Action:       "input1",
		Z:            1,
		InputBinding: b,
	}
	region2 := layout.HitRegion{
		Rect:         flex.Rect{X: 100, Y: 0, Width: 100, Height: 30},
		Action:       "input2",
		Z:            1,
		InputBinding: &fakeInputBinding{},
	}
	p.UpdateTree([]HitResult{
		{Target: rec1, Region: region1},
		{Target: rec2, Region: region2},
	})
	p.fm.Focus(rec1)

	// Clear events from initial focus.
	rec1.events = nil

	// Click on rec2 to transfer focus.
	events := []Event{{
		Type: EventClick,
		Data: PointerEventData{X: 150, Y: 15, Button: 1, Source: "test"},
	}}

	p.Process(events, rec2)

	// rec1 should get blur.
	foundBlur := false
	for _, e := range rec1.events {
		if e.Type == EventBlur {
			foundBlur = true
			break
		}
	}
	if !foundBlur {
		t.Error("rec1 did not receive blur when rec2 was focused")
	}

	// rec2 should be focused now.
	if p.fm.Focused() != rec2 {
		t.Errorf("Focused() = %v, want %v", p.fm.Focused(), rec2)
	}
}

func TestPipelineTreeUpdateHandlesDisappearance(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 30},
		Action: "input",
		Z:      1,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	p.fm.Focus(rec)

	// Clear focus event from initial focus.
	rec.events = nil

	// UpdateTree with empty regions (target disappears).
	p.UpdateTree(nil)

	// rec should get blur.
	if len(rec.events) < 1 || rec.events[0].Type != EventBlur {
		t.Error("target did not receive blur on disappearance")
	}
	if p.fm.Focused() != nil {
		t.Error("Focused() should be nil after disappearance")
	}
}

func TestPipelineUpdatesRegions(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 50},
		Action: "btn",
		Z:      1,
	}
	p.UpdateTree([]HitResult{{
		Target: newRecorder("btn"),
		Region: region,
	}})

	if len(p.regions) != 1 {
		t.Fatalf("expected 1 region, got %d", len(p.regions))
	}
	if p.regions[0].Region.Action != "btn" {
		t.Errorf("region Action = %q, want %q", p.regions[0].Region.Action, "btn")
	}
}

// -------------------------------------------------------------------------
// Modifier state tests
// -------------------------------------------------------------------------

func TestModifierPressSetsBitShift(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()

	// Press ShiftLeft.
	events := []Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: KeyShiftLeft, Source: "test"},
	}}
	// No focused target — still updates modifier state.
	p.Process(events, nil)

	mods := p.Modifiers()
	if !mods.shift {
		t.Error("shift should be true after ShiftLeft KeyDown")
	}
	if mods.ctrl || mods.alt || mods.meta {
		t.Error("only shift should be set")
	}
	if mods.Bits() != ShiftMask {
		t.Errorf("Bits() = %d, want %d", mods.Bits(), ShiftMask)
	}
}

func TestModifierReleaseClearsBitShift(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()

	// Press, then release.
	p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: KeyShiftLeft, Source: "test"},
	}}, nil)
	p.Process([]Event{{
		Type: EventKeyUp,
		Data: KeyEventData{Key: KeyShiftLeft, Source: "test"},
	}}, nil)

	mods := p.Modifiers()
	if mods.shift {
		t.Error("shift should be false after KeyUp")
	}
	if mods.Bits() != 0 {
		t.Errorf("Bits() = %d, want 0 after release", mods.Bits())
	}
}

func TestModifierReleaseForNotHeldNoop(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()

	// KeyUp for a key that was never pressed — no-op.
	p.Process([]Event{{
		Type: EventKeyUp,
		Data: KeyEventData{Key: KeyShiftLeft, Source: "test"},
	}}, nil)

	if p.Modifiers().Bits() != 0 {
		t.Error("Bits() should be 0 after release of never-pressed key")
	}
}

func TestModifierDuplicateKeydownNoChange(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()

	// Press CtrlLeft twice without release.
	kd := Event{Type: EventKeyDown, Data: KeyEventData{Key: KeyControlLeft, Source: "test"}}
	p.Process([]Event{kd}, nil)
	p.Process([]Event{kd}, nil)

	if p.Modifiers().Bits() != CtrlMask {
		t.Errorf("Bits() = %d, want %d after duplicate press", p.Modifiers().Bits(), CtrlMask)
	}
}

func TestModifierMultipleSimultaneous(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()

	// Press Shift, then Ctrl, then Alt, then Meta.
	p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Key: KeyShiftLeft, Source: "test"}}}, nil)
	p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Key: KeyControlRight, Source: "test"}}}, nil)
	p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Key: KeyAltLeft, Source: "test"}}}, nil)
	p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Key: KeyMetaRight, Source: "test"}}}, nil)

	mods := p.Modifiers()
	want := ShiftMask | CtrlMask | AltMask | MetaMask
	if mods.Bits() != want {
		t.Errorf("Bits() = %d, want %d (all modifiers)", mods.Bits(), want)
	}

	// Release Ctrl.
	p.Process([]Event{{Type: EventKeyUp, Data: KeyEventData{Key: KeyControlRight, Source: "test"}}}, nil)
	want = ShiftMask | AltMask | MetaMask
	if p.Modifiers().Bits() != want {
		t.Errorf("Bits() = %d, want %d after Ctrl release", p.Modifiers().Bits(), want)
	}

	// Release everything.
	p.Process([]Event{{Type: EventKeyUp, Data: KeyEventData{Key: KeyShiftLeft, Source: "test"}}}, nil)
	p.Process([]Event{{Type: EventKeyUp, Data: KeyEventData{Key: KeyAltLeft, Source: "test"}}}, nil)
	p.Process([]Event{{Type: EventKeyUp, Data: KeyEventData{Key: KeyMetaRight, Source: "test"}}}, nil)
	if p.Modifiers().Bits() != 0 {
		t.Errorf("Bits() = %d, want 0 after all released", p.Modifiers().Bits())
	}
}

func TestModifierNonModifierKeyCarriesState(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	b := &fakeInputBinding{}
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: b,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	p.fm.Focus(rec)

	// Press Shift, then press 'a' — should carry ShiftMask.
	p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: KeyShiftLeft, Source: "test"},
	}}, rec)

	// Now process 'a' KeyDown. Capture the event that binding receives.
	var receivedMods uint16
	b.applyFn = func(evt Event) bool {
		if kd, ok := evt.Data.(KeyEventData); ok {
			receivedMods = kd.Modifiers
		}
		return true
	}

	p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: "a", Rune: 'a', Source: "test"},
	}}, rec)

	if receivedMods != ShiftMask {
		t.Errorf("KeyEvent.Modifiers = %d, want %d (ShiftMask)", receivedMods, ShiftMask)
	}
}

func TestModifierRightKeyWorks(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()

	// Press right-side modifiers.
	p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Key: KeyShiftRight, Source: "test"}}}, nil)
	p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Key: KeyControlRight, Source: "test"}}}, nil)
	p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Key: KeyAltRight, Source: "test"}}}, nil)
	p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Key: KeyMetaRight, Source: "test"}}}, nil)

	want := ShiftMask | CtrlMask | AltMask | MetaMask
	if p.Modifiers().Bits() != want {
		t.Errorf("Bits() = %d, want %d (right-side mods)", p.Modifiers().Bits(), want)
	}

	// Release right shift only.
	p.Process([]Event{{Type: EventKeyUp, Data: KeyEventData{Key: KeyShiftRight, Source: "test"}}}, nil)
	want = CtrlMask | AltMask | MetaMask
	if p.Modifiers().Bits() != want {
		t.Errorf("Bits() = %d, want %d after right-shift release", p.Modifiers().Bits(), want)
	}
}

// -------------------------------------------------------------------------
// Tab navigation tests
// -------------------------------------------------------------------------

func TestPipelineTabForward(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	recA := newRecorder("a")
	recB := newRecorder("b")
	recC := newRecorder("c")

	regions := []HitResult{
		{Target: recA, Region: layout.HitRegion{Rect: flex.Rect{X: 0, Y: 0, Width: 50, Height: 30}, Action: "a", Z: 1, InputBinding: &fakeInputBinding{}, TabIndex: 0}},
		{Target: recB, Region: layout.HitRegion{Rect: flex.Rect{X: 50, Y: 0, Width: 50, Height: 30}, Action: "b", Z: 1, InputBinding: &fakeInputBinding{}, TabIndex: 1}},
		{Target: recC, Region: layout.HitRegion{Rect: flex.Rect{X: 100, Y: 0, Width: 50, Height: 30}, Action: "c", Z: 1, InputBinding: &fakeInputBinding{}, TabIndex: 2}},
	}
	p.UpdateTree(regions)

	// Focus B (TabIndex=1).
	p.fm.Focus(recB)

	// Press Tab.
	handled := p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: "Tab", Source: "test"},
	}}, recA)

	if !handled {
		t.Error("Tab should be handled")
	}
	if p.fm.Focused() != recC {
		t.Errorf("Focused() = %v, want recC (TabIndex=2)", p.fm.Focused())
	}
}

func TestPipelineTabBackward(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	recA := newRecorder("a")
	recB := newRecorder("b")
	recC := newRecorder("c")

	regions := []HitResult{
		{Target: recA, Region: layout.HitRegion{Rect: flex.Rect{X: 0, Y: 0, Width: 50, Height: 30}, Action: "a", Z: 1, InputBinding: &fakeInputBinding{}, TabIndex: 0}},
		{Target: recB, Region: layout.HitRegion{Rect: flex.Rect{X: 50, Y: 0, Width: 50, Height: 30}, Action: "b", Z: 1, InputBinding: &fakeInputBinding{}, TabIndex: 1}},
		{Target: recC, Region: layout.HitRegion{Rect: flex.Rect{X: 100, Y: 0, Width: 50, Height: 30}, Action: "c", Z: 1, InputBinding: &fakeInputBinding{}, TabIndex: 2}},
	}
	p.UpdateTree(regions)

	// Focus B (TabIndex=1).
	p.fm.Focus(recB)

	// Press Shift+Tab: press shift first, then Tab.
	p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: KeyShiftLeft, Source: "test"},
	}}, recA)

	handled := p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: "Tab", Source: "test"},
	}}, recA)

	if !handled {
		t.Error("Shift+Tab should be handled")
	}
	if p.fm.Focused() != recA {
		t.Errorf("Focused() = %v, want recA (TabIndex=0)", p.fm.Focused())
	}
}

func TestPipelineTabWrapForward(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	recA := newRecorder("a")
	recB := newRecorder("b")

	regions := []HitResult{
		{Target: recA, Region: layout.HitRegion{Rect: flex.Rect{X: 0, Y: 0, Width: 50, Height: 30}, Action: "a", Z: 1, InputBinding: &fakeInputBinding{}, TabIndex: 0}},
		{Target: recB, Region: layout.HitRegion{Rect: flex.Rect{X: 50, Y: 0, Width: 50, Height: 30}, Action: "b", Z: 1, InputBinding: &fakeInputBinding{}, TabIndex: 1}},
	}
	p.UpdateTree(regions)

	// Focus last (B, TabIndex=1).
	p.fm.Focus(recB)

	handled := p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: "Tab", Source: "test"},
	}}, recA)

	if !handled {
		t.Error("Tab wrap should be handled")
	}
	if p.fm.Focused() != recA {
		t.Errorf("Focused() = %v, want recA (wrap to first)", p.fm.Focused())
	}
}

func TestPipelineTabWrapBackward(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	recA := newRecorder("a")
	recB := newRecorder("b")

	regions := []HitResult{
		{Target: recA, Region: layout.HitRegion{Rect: flex.Rect{X: 0, Y: 0, Width: 50, Height: 30}, Action: "a", Z: 1, InputBinding: &fakeInputBinding{}, TabIndex: 0}},
		{Target: recB, Region: layout.HitRegion{Rect: flex.Rect{X: 50, Y: 0, Width: 50, Height: 30}, Action: "b", Z: 1, InputBinding: &fakeInputBinding{}, TabIndex: 1}},
	}
	p.UpdateTree(regions)

	// Focus first (A).
	p.fm.Focus(recA)

	// Press Shift, then Tab.
	p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: KeyShiftLeft, Source: "test"},
	}}, recA)

	handled := p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: "Tab", Source: "test"},
	}}, recA)

	if !handled {
		t.Error("Shift+Tab wrap should be handled")
	}
	if p.fm.Focused() != recB {
		t.Errorf("Focused() = %v, want recB (wrap to last)", p.fm.Focused())
	}
}

func TestPipelineTabNoInputFields(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("btn")

	// Region with no InputBinding.
	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 40},
		Action: "btn",
		Z:      1,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	handled := p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: "Tab", Source: "test"},
	}}, rec)

	if handled {
		t.Error("Tab with no input fields should not be handled")
	}
}

func TestPipelineTabSingleField(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: &fakeInputBinding{},
		TabIndex:     0,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	p.fm.Focus(rec)

	handled := p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: "Tab", Source: "test"},
	}}, rec)

	// Tab on single field: handled, but focus stays (no-op via FocusManager).
	if !handled {
		t.Error("Tab on single field should be handled")
	}
	if p.fm.Focused() != rec {
		t.Error("focus should remain on the single field")
	}
}

func TestPipelineTabAllSameIndex(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	recA := newRecorder("a")
	recB := newRecorder("b")
	recC := newRecorder("c")

	// All TabIndex=0 — order preserved by slice position.
	regions := []HitResult{
		{Target: recA, Region: layout.HitRegion{Rect: flex.Rect{X: 0, Y: 0, Width: 50, Height: 30}, Action: "a", Z: 1, InputBinding: &fakeInputBinding{}, TabIndex: 0}},
		{Target: recB, Region: layout.HitRegion{Rect: flex.Rect{X: 50, Y: 0, Width: 50, Height: 30}, Action: "b", Z: 1, InputBinding: &fakeInputBinding{}, TabIndex: 0}},
		{Target: recC, Region: layout.HitRegion{Rect: flex.Rect{X: 100, Y: 0, Width: 50, Height: 30}, Action: "c", Z: 1, InputBinding: &fakeInputBinding{}, TabIndex: 0}},
	}
	p.UpdateTree(regions)

	// Focus A (first in slice).
	p.fm.Focus(recA)

	handled := p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: "Tab", Source: "test"},
	}}, recA)

	if !handled {
		t.Error("Tab should be handled")
	}
	// Next in slice order is B.
	if p.fm.Focused() != recB {
		t.Errorf("Focused() = %v, want recB (next in slice)", p.fm.Focused())
	}
}

func TestPipelineTabFocusNotInList(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	recBtn := newRecorder("btn")
	recInput := newRecorder("input")

	// Button (no InputBinding) and input field.
	regions := []HitResult{
		{Target: recBtn, Region: layout.HitRegion{Rect: flex.Rect{X: 0, Y: 0, Width: 50, Height: 30}, Action: "btn", Z: 1}},
		{Target: recInput, Region: layout.HitRegion{Rect: flex.Rect{X: 50, Y: 0, Width: 50, Height: 30}, Action: "input", Z: 1, InputBinding: &fakeInputBinding{}, TabIndex: 0}},
	}
	p.UpdateTree(regions)

	// Focus the button (not input-capable).
	p.fm.Focus(recBtn)

	handled := p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: "Tab", Source: "test"},
	}}, recBtn)

	if !handled {
		t.Error("Tab should be handled when focus is on non-input target")
	}
	// Should focus the first input-capable field.
	if p.fm.Focused() != recInput {
		t.Errorf("Focused() = %v, want recInput", p.fm.Focused())
	}
}

func TestPipelineTabUnsetTabIndexLast(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	recA := newRecorder("a")
	recB := newRecorder("b")
	recC := newRecorder("c")

	// TabIndex=-1 (unset) sorted last regardless of slice order.
	regions := []HitResult{
		{Target: recA, Region: layout.HitRegion{Rect: flex.Rect{X: 0, Y: 0, Width: 50, Height: 30}, Action: "a", Z: 1, InputBinding: &fakeInputBinding{}, TabIndex: -1}},
		{Target: recB, Region: layout.HitRegion{Rect: flex.Rect{X: 50, Y: 0, Width: 50, Height: 30}, Action: "b", Z: 1, InputBinding: &fakeInputBinding{}, TabIndex: 1}},
		{Target: recC, Region: layout.HitRegion{Rect: flex.Rect{X: 100, Y: 0, Width: 50, Height: 30}, Action: "c", Z: 1, InputBinding: &fakeInputBinding{}, TabIndex: 0}},
	}
	p.UpdateTree(regions)

	// Expected order after sort: C (0), B (1), A (-1).
	p.fm.Focus(recC) // first in tab order

	// Tab: should move to B.
	handled := p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: "Tab", Source: "test"},
	}}, recA)

	if !handled {
		t.Error("Tab should be handled")
	}
	if p.fm.Focused() != recB {
		t.Errorf("Focused() = %v, want recB (TabIndex=1)", p.fm.Focused())
	}

	// Tab again: should move to A (unset, last).
	p.fm.Focus(recB)
	handled = p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: "Tab", Source: "test"},
	}}, recA)

	if !handled {
		t.Error("Tab should be handled")
	}
	if p.fm.Focused() != recA {
		t.Errorf("Focused() = %v, want recA (TabIndex=-1, last)", p.fm.Focused())
	}
}

func TestPipelineTabEmptyRegionsNoop(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("app")

	// No hit regions at all.
	p.UpdateTree(nil)

	handled := p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: "Tab", Source: "test"},
	}}, rec)

	if handled {
		t.Error("Tab with empty regions should not be handled")
	}
}

// -------------------------------------------------------------------------
// Shortcut matching tests
// -------------------------------------------------------------------------

func TestPipelineShortcutCtrlS(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	child := newRecorder("child")
	parent := newRecorder("parent")

	p.disp.SetParent(child, parent)

	// Parent has a Ctrl+S shortcut.
	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 100},
		Action:       "parent",
		EventActions: map[string]render.ActionID{"shortcut:s:2": "app:save"},
		Z:            1,
	}
	p.UpdateTree([]HitResult{{Target: parent, Region: region}})
	p.fm.Focus(child)

	// First press Ctrl to set modifier state, then press 's'.
	p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: KeyControlLeft, Source: "test"},
	}}, parent)

	// Clear recorder events so we only see shortcut dispatch.
	parent.events = nil
	child.events = nil

	handled := p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: "s", Source: "test"},
	}}, parent)

	if !handled {
		t.Error("Ctrl+S shortcut should be handled")
	}

	// Parent (which has the shortcut) should have received an EventClick with the action.
	foundAction := false
	for _, e := range parent.events {
		if e.Type == EventClick {
			if s, ok := e.Data.(string); ok && s == "app:save" {
				foundAction = true
				break
			}
		}
	}
	if !foundAction {
		t.Error("parent did not receive EventClick with 'app:save' action")
	}
}

func TestPipelineShortcutNoMatchWithoutModifier(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	b := &fakeInputBinding{}
	rec := newRecorder("input")

	// Parent has Ctrl+S shortcut, but we send plain 's'.
	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 100},
		Action:       "input",
		EventActions: map[string]render.ActionID{"shortcut:s:2": "app:save"},
		Z:            1,
		InputBinding: b,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	p.fm.Focus(rec)

	// Plain 's' — no Ctrl held.
	handled := p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Rune: 's', Key: "s", Source: "test"},
	}}, rec)

	// The shortcut should NOT match (different modifier mask).
	// ApplyEvent should still run, returning true (binding changed).
	if !handled {
		t.Error("plain 's' should still be handled via ApplyEvent")
	}
	if !b.applied {
		t.Error("ApplyEvent should have been called for plain 's'")
	}

	// No shortcut action should be dispatched.
	for _, e := range rec.events {
		if e.Type == EventClick {
			if s, ok := e.Data.(string); ok && s == "app:save" {
				t.Error("shortcut action should not be dispatched for plain 's'")
			}
		}
	}
}

func TestPipelineShortcutParentFiresForFocusedChild(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	child := newRecorder("child")
	parent := newRecorder("parent")

	p.disp.SetParent(child, parent)

	// Parent has shortcut, child does not.
	parentRegion := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 100},
		Action:       "parent",
		EventActions: map[string]render.ActionID{"shortcut:Enter:0": "app:submit"},
		Z:            1,
	}
	childRegion := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 200, Height: 50},
		Action: "child",
		Z:      2,
	}
	p.UpdateTree([]HitResult{
		{Target: parent, Region: parentRegion},
		{Target: child, Region: childRegion},
	})
	p.fm.Focus(child)

	handled := p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: "Enter", Source: "test"},
	}}, parent)

	if !handled {
		t.Error("parent shortcut should fire for focused child")
	}

	// Parent (matching target) should have received EventClick with the action.
	foundAction := false
	for _, e := range parent.events {
		if e.Type == EventClick {
			if s, ok := e.Data.(string); ok && s == "app:submit" {
				foundAction = true
				break
			}
		}
	}
	if !foundAction {
		t.Error("parent should receive EventClick with 'app:submit' from its shortcut")
	}
}

func TestPipelineShortcutFirstMatchWins(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	child := newRecorder("child")
	parent := newRecorder("parent")
	grandparent := newRecorder("grandparent")

	p.disp.SetParent(child, parent)
	p.disp.SetParent(parent, grandparent)

	// Both parent and grandparent have the same shortcut (Shift+Z).
	parentRegion := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 100},
		Action:       "parent",
		EventActions: map[string]render.ActionID{"shortcut:z:1": "parent:action"}, // ShiftMask=1
		Z:            1,
	}
	grandparentRegion := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 200},
		Action:       "grandparent",
		EventActions: map[string]render.ActionID{"shortcut:z:1": "gp:action"},
		Z:            0,
	}
	p.UpdateTree([]HitResult{
		{Target: grandparent, Region: grandparentRegion},
		{Target: parent, Region: parentRegion},
	})
	p.fm.Focus(child)

	// Press Shift to set modifier state.
	p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: KeyShiftLeft, Source: "test"},
	}}, grandparent)

	parent.events = nil
	grandparent.events = nil

	handled := p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: "z", Source: "test"},
	}}, grandparent)

	if !handled {
		t.Error("Shift+Z shortcut should be handled")
	}

	// First match in parent chain is parent (closer to focused child),
	// so the parent's action should fire, not grandparent's.
	foundParent := false
	foundGP := false
	for _, e := range parent.events {
		if e.Type == EventClick {
			if s, ok := e.Data.(string); ok && s == "parent:action" {
				foundParent = true
				break
			}
		}
	}
	for _, e := range grandparent.events {
		if e.Type == EventClick {
			if s, ok := e.Data.(string); ok && s == "gp:action" {
				foundGP = true
				break
			}
		}
	}
	if !foundParent {
		t.Error("parent:action should fire (first match, closest to child)")
	}
	if foundGP {
		t.Error("gp:action should NOT fire (parent should win as closer match)")
	}
}

func TestPipelineShortcutNoFocus(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	parent := newRecorder("parent")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 100},
		Action:       "parent",
		EventActions: map[string]render.ActionID{"shortcut:x:0": "app:action"},
		Z:            1,
	}
	p.UpdateTree([]HitResult{{Target: parent, Region: region}})
	// No focused target.

	handled := p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: "x", Source: "test"},
	}}, parent)

	if handled {
		t.Error("shortcut should not match when no target is focused")
	}
}

func TestPipelineShortcutModifierZeroMatchesPlainKey(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	child := newRecorder("child")
	parent := newRecorder("parent")

	p.disp.SetParent(child, parent)

	// Shortcut with modifiers=0 matches a plain keypress (no modifiers).
	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 100},
		Action:       "parent",
		EventActions: map[string]render.ActionID{"shortcut:Escape:0": "app:close"},
		Z:            1,
	}
	p.UpdateTree([]HitResult{{Target: parent, Region: region}})
	p.fm.Focus(child)

	handled := p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: "Escape", Source: "test"},
	}}, parent)

	if !handled {
		t.Error("modifiers=0 shortcut should match plain keypress")
	}

	// Confirm the action was dispatched to the matching target (parent).
	foundAction := false
	for _, e := range parent.events {
		if e.Type == EventClick {
			if s, ok := e.Data.(string); ok && s == "app:close" {
				foundAction = true
				break
			}
		}
	}
	if !foundAction {
		t.Error("parent should receive EventClick with 'app:close' from Escape shortcut")
	}
}

func TestPipelineShortcutCtrlShiftCombo(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	child := newRecorder("child")
	parent := newRecorder("parent")

	p.disp.SetParent(child, parent)

	// Ctrl+Shift+S shortcut: bitmask is CtrlMask|ShiftMask = 1|2 = 3.
	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 100},
		Action:       "parent",
		EventActions: map[string]render.ActionID{"shortcut:s:3": "app:save-as"},
		Z:            1,
	}
	p.UpdateTree([]HitResult{{Target: parent, Region: region}})
	p.fm.Focus(child)

	// Press Ctrl and Shift to set modifier state.
	p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: KeyControlLeft, Source: "test"},
	}}, parent)
	p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: KeyShiftLeft, Source: "test"},
	}}, parent)

	parent.events = nil
	child.events = nil

	handled := p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: "s", Source: "test"},
	}}, parent)

	if !handled {
		t.Error("Ctrl+Shift+S shortcut should be handled")
	}

	foundAction := false
	for _, e := range parent.events {
		if e.Type == EventClick {
			if s, ok := e.Data.(string); ok && s == "app:save-as" {
				foundAction = true
				break
			}
		}
	}
	if !foundAction {
		t.Error("parent should receive EventClick with 'app:save-as' action")
	}
}

func TestPipelineShortcutNoRegionInFrame(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	child := newRecorder("child")
	parent := newRecorder("parent")

	p.disp.SetParent(child, parent)
	p.fm.Focus(child)
	// No UpdateTree call — no regions.

	handled := p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: "x", Source: "test"},
	}}, parent)

	if handled {
		t.Error("shortcut should not match when no regions exist")
	}
}

func TestPipelineShortcutEmptyKey(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	child := newRecorder("child")
	parent := newRecorder("parent")

	p.disp.SetParent(child, parent)
	p.fm.Focus(child)

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 100},
		Action:       "parent",
		EventActions: map[string]render.ActionID{"shortcut:x:0": "app:action"},
		Z:            1,
	}
	p.UpdateTree([]HitResult{{Target: parent, Region: region}})

	// Event with empty Key and no Rune.
	handled := p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Source: "test"},
	}}, parent)

	if handled {
		t.Error("shortcut should not match with empty key")
	}
}

// fakeInputBinding implements core.InputBinding for testing.
type fakeInputBinding struct {
	applied bool
	changed bool
	applyFn func(Event) bool
}

func (f *fakeInputBinding) ApplyEvent(evt Event) bool {
	f.applied = true
	if f.applyFn != nil {
		return f.applyFn(evt)
	}
	f.changed = true
	return true
}

func (f *fakeInputBinding) Changed() bool                       { return f.changed }
func (f *fakeInputBinding) ResetChanged()                       { f.changed = false }
func (f *fakeInputBinding) PlaceCursor(int)                     {}
func (f *fakeInputBinding) SetCursorAndSelection(int, int, int) {}

var errFakeNotImpl = errors.New("fake: not implemented")

// fakeDriver records SetCursor calls for testing.
type fakeDriver struct {
	lastCursor  CursorShape
	cursorCalls int
}

func (d *fakeDriver) Init(config WindowConfig) (Target, error) { return nil, errFakeNotImpl }
func (d *fakeDriver) Poll() ([]Event, error)                   { return nil, nil }
func (d *fakeDriver) Present() error                           { return nil }
func (d *fakeDriver) Size() (int, int)                         { return 0, 0 }
func (d *fakeDriver) Close() error                             { return nil }
func (d *fakeDriver) SetCursor(shape CursorShape) error {
	d.lastCursor = shape
	d.cursorCalls++
	return nil
}
func (d *fakeDriver) Clipboard() Clipboard                         { return nil }
func (d *fakeDriver) CreateImage(data ImageData) (ImageRef, error) { return nil, errFakeNotImpl }
func (d *fakeDriver) Chan() <-chan Event                           { return nil }
func (d *fakeDriver) Diagnostics() Metrics                         { return Metrics{} }

func TestPipelineHoverEnter(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	drv := &fakeDriver{}
	p.SetDriver(drv)
	rec := newRecorder("btn")

	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 40},
		Action: "btn",
		Z:      1,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	events := []Event{{
		Type: EventPointer,
		Data: PointerEventData{X: 50, Y: 20, Source: "test"},
	}}
	p.Process(events, rec)

	// Verify EventPointerEnter was dispatched.
	foundEnter := false
	for _, e := range rec.events {
		if e.Type == EventPointerEnter {
			foundEnter = true
			break
		}
	}
	if !foundEnter {
		t.Error("no EventPointerEnter dispatched on hover enter")
	}

	// Verify SetCursor was called once.
	if drv.cursorCalls != 1 {
		t.Errorf("SetCursor calls = %d, want 1", drv.cursorCalls)
	}
	if drv.lastCursor != CursorArrow {
		t.Errorf("SetCursor shape = %v, want %v", drv.lastCursor, CursorArrow)
	}

	// Verify recorder got pointer data (not EventPointer itself).
	for _, e := range rec.events {
		if e.Type == EventPointer {
			t.Error("EventPointer should not be forwarded to target")
		}
	}
}

func TestPipelineHoverLeave(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	drv := &fakeDriver{}
	p.SetDriver(drv)
	rec := newRecorder("btn")

	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 40},
		Action: "btn",
		Z:      1,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	// First pointer move: enter.
	events := []Event{{
		Type: EventPointer,
		Data: PointerEventData{X: 50, Y: 20, Source: "test"},
	}}
	if !p.Process(events, rec) {
		t.Error("hover enter should mark dirty")
	}
	rec.events = nil // clear enter events

	// Second pointer move: outside the region → leave.
	events = []Event{{
		Type: EventPointer,
		Data: PointerEventData{X: 200, Y: 200, Source: "test"},
	}}
	if !p.Process(events, rec) {
		t.Error("hover leave should mark dirty")
	}

	// Verify EventPointerLeave was dispatched.
	foundLeave := false
	for _, e := range rec.events {
		if e.Type == EventPointerLeave {
			foundLeave = true
			break
		}
	}
	if !foundLeave {
		t.Error("no EventPointerLeave dispatched on hover leave")
	}

	// SetCursor should be called twice: once on enter, once on leave.
	if drv.cursorCalls != 2 {
		t.Errorf("SetCursor calls = %d, want 2", drv.cursorCalls)
	}
}

func TestPipelineHoverNoRegion(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	drv := &fakeDriver{}
	p.SetDriver(drv)
	rec := newRecorder("app")

	// No hit regions set up.
	events := []Event{{
		Type: EventPointer,
		Data: PointerEventData{X: 50, Y: 20, Source: "test"},
	}}
	p.Process(events, rec)

	// No events should be dispatched.
	if len(rec.events) != 0 {
		t.Errorf("got %d events, want 0 (no regions)", len(rec.events))
	}

	// SetCursor should not be called (no hover target).
	if drv.cursorCalls != 0 {
		t.Errorf("SetCursor calls = %d, want 0 (no regions)", drv.cursorCalls)
	}

	// Mouse should be at (0,0) with no hovered.
	if p.Mouse().hovered != nil {
		t.Error("hovered should be nil after pointer at (0,0) with no regions")
	}
}

func TestPipelineHoverSamePositionNoDispatch(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	drv := &fakeDriver{}
	p.SetDriver(drv)
	rec := newRecorder("btn")

	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 40},
		Action: "btn",
		Z:      1,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	// First pointer: enter.
	events := []Event{{
		Type: EventPointer,
		Data: PointerEventData{X: 50, Y: 20, Source: "test"},
	}}
	if !p.Process(events, rec) {
		t.Error("hover enter should mark dirty")
	}
	rec.events = nil
	drv.cursorCalls = 0

	// Second pointer at same position: no change.
	if p.Process(events, rec) {
		t.Error("same-region pointer move should stay clean")
	}

	// No additional events should be dispatched.
	if len(rec.events) != 0 {
		t.Errorf("got %d events, want 0 (same position)", len(rec.events))
	}
	// SetCursor should not be called again (cursor already correct).
	if drv.cursorCalls != 0 {
		t.Errorf("SetCursor calls = %d, want 0 (same position)", drv.cursorCalls)
	}
}

func TestPipelineHoverMoveBetweenSameTargetInstanceKeysMarksDirty(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("screen")
	regionA := layout.HitRegion{
		Rect:        flex.Rect{X: 0, Y: 0, Width: 50, Height: 40},
		Action:      "btn-a",
		Z:           1,
		InstanceKey: "button:a",
	}
	regionB := layout.HitRegion{
		Rect:        flex.Rect{X: 50, Y: 0, Width: 50, Height: 40},
		Action:      "btn-b",
		Z:           1,
		InstanceKey: "button:b",
	}
	p.UpdateTree([]HitResult{
		{Target: rec, Region: regionA},
		{Target: rec, Region: regionB},
	})

	if !p.Process([]Event{{Type: EventPointer, Data: PointerEventData{X: 25, Y: 20, Source: "test"}}}, rec) {
		t.Error("initial hover should mark dirty")
	}
	if !p.Process([]Event{{Type: EventPointer, Data: PointerEventData{X: 75, Y: 20, Source: "test"}}}, rec) {
		t.Error("same-target instance-key hover change should mark dirty")
	}
	if p.Process([]Event{{Type: EventPointer, Data: PointerEventData{X: 80, Y: 20, Source: "test"}}}, rec) {
		t.Error("same instance-key pointer move should stay clean")
	}
}

func TestPipelineHoverMoveBetweenRegions(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	drv := &fakeDriver{}
	p.SetDriver(drv)
	btnA := newRecorder("btn-a")
	btnB := newRecorder("btn-b")

	regionA := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 50, Height: 40},
		Action: "btn-a",
		Z:      1,
	}
	regionB := layout.HitRegion{
		Rect:   flex.Rect{X: 50, Y: 0, Width: 50, Height: 40},
		Action: "btn-b",
		Z:      1,
	}
	p.UpdateTree([]HitResult{
		{Target: btnA, Region: regionA},
		{Target: btnB, Region: regionB},
	})

	// Hover over btnA.
	p.Process([]Event{{Type: EventPointer, Data: PointerEventData{X: 25, Y: 20, Source: "test"}}}, btnA)
	if len(btnA.events) != 1 || btnA.events[0].Type != EventPointerEnter {
		t.Error("btnA should receive EventPointerEnter")
	}

	// Move to btnB.
	btnA.events = nil
	p.Process([]Event{{Type: EventPointer, Data: PointerEventData{X: 75, Y: 20, Source: "test"}}}, btnB)

	// btnA should get leave.
	foundLeave := false
	for _, e := range btnA.events {
		if e.Type == EventPointerLeave {
			foundLeave = true
			break
		}
	}
	if !foundLeave {
		t.Error("btnA should receive EventPointerLeave when moving to btnB")
	}

	// btnB should get enter.
	foundEnter := false
	for _, e := range btnB.events {
		if e.Type == EventPointerEnter {
			foundEnter = true
			break
		}
	}
	if !foundEnter {
		t.Error("btnB should receive EventPointerEnter")
	}
}

func TestPipelineHoverNilDriverNoCrash(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	// No driver set — headless mode.
	rec := newRecorder("btn")

	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 40},
		Action: "btn",
		Z:      1,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	events := []Event{{
		Type: EventPointer,
		Data: PointerEventData{X: 50, Y: 20, Source: "test"},
	}}
	// Must not panic.
	p.Process(events, rec)

	if len(rec.events) != 1 || rec.events[0].Type != EventPointerEnter {
		t.Error("should still dispatch enter events without driver")
	}
}

// Mouse returns the current mouse state (exported for test access).
func (ep *EventPipeline) Mouse() MouseState {
	return ep.mouse
}

// Modifiers returns a copy of the current modifier state (for test access).
func (ep *EventPipeline) Modifiers() ModifierState {
	return ep.mods
}

// -------------------------------------------------------------------------
// Drag capture tests
// -------------------------------------------------------------------------

func TestPipelineDragStartAndMove(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("drag-target")

	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 100},
		Action: "drag",
		Z:      1,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	// Press button 1 at (10, 10) — sets drag state, no EventDrag yet.
	p.Process([]Event{{
		Type: EventClick,
		Data: PointerEventData{X: 10, Y: 10, Button: 1, Source: "test"},
	}}, rec)

	// First EventPointer with button held: triggers initial EventDrag (dx=0, dy=0)
	// and then the actual move delta (dx=20, dy=15).
	p.Process([]Event{{
		Type: EventPointer,
		Data: PointerEventData{X: 30, Y: 25, Buttons: 1, Source: "test"},
	}}, rec)

	// Filter for EventDrag events only.
	var dragEvents []Event
	for _, e := range rec.events {
		if e.Type == EventDrag {
			dragEvents = append(dragEvents, e)
		}
	}

	// First EventPointer dispatches 2 EventDrag events:
	// 1. initial (dx=0, dy=0) — start signal per D005
	// 2. actual move delta (dx=20, dy=15)
	if len(dragEvents) != 2 {
		t.Fatalf("expected 2 EventDrag events, got %d", len(dragEvents))
	}

	// First drag event: initial dx=0, dy=0.
	dd0, ok := dragEvents[0].Data.(DragEventData)
	if !ok {
		t.Fatalf("first EventDrag data is not DragEventData, got %T", dragEvents[0].Data)
	}
	if dd0.DX != 0 || dd0.DY != 0 {
		t.Errorf("first EventDrag delta = (%f,%f), want (0,0)", dd0.DX, dd0.DY)
	}

	// Second drag event: actual delta from (10,10) to (30,25).
	dd1, ok := dragEvents[1].Data.(DragEventData)
	if !ok {
		t.Fatalf("second EventDrag data is not DragEventData, got %T", dragEvents[1].Data)
	}
	if dd1.DX != 20 || dd1.DY != 15 {
		t.Errorf("second EventDrag delta = (%f,%f), want (20,15)", dd1.DX, dd1.DY)
	}
}

func TestPipelineDragEndOnRelease(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("drag-target")

	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 100},
		Action: "drag",
		Z:      1,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	// Press at (10, 10)
	p.Process([]Event{{
		Type: EventClick,
		Data: PointerEventData{X: 10, Y: 10, Button: 1, Source: "test"},
	}}, rec)

	// Move to (30, 25)
	p.Process([]Event{{
		Type: EventPointer,
		Data: PointerEventData{X: 30, Y: 25, Buttons: 1, Source: "test"},
	}}, rec)

	// Release: EventPointer with Buttons=0 signals all buttons up.
	rec.events = nil
	p.Process([]Event{{
		Type: EventPointer,
		Data: PointerEventData{X: 40, Y: 35, Buttons: 0, Source: "test"},
	}}, rec)

	// Should have received EventDragEnd.
	foundEnd := false
	for _, e := range rec.events {
		if e.Type == EventDragEnd {
			foundEnd = true
			break
		}
	}
	if !foundEnd {
		t.Error("no EventDragEnd dispatched on release")
	}

	// Verify state is cleared.
	ms := p.Mouse()
	if ms.dragTarget != nil {
		t.Error("dragTarget should be nil after release")
	}
	if ms.buttons != 0 {
		t.Errorf("buttons = %d, want 0 after release", ms.buttons)
	}
}

func TestPipelineDragClearsState(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("drag-target")

	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 100},
		Action: "drag",
		Z:      1,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	// Press at (5, 5)
	p.Process([]Event{{
		Type: EventClick,
		Data: PointerEventData{X: 5, Y: 5, Button: 1, Source: "test"},
	}}, rec)

	// Verify drag target is set.
	if p.Mouse().dragTarget != rec {
		t.Error("dragTarget should be set after press")
	}
	if p.Mouse().buttons != 1 {
		t.Errorf("buttons = %d, want 1 (bit 0) after press", p.Mouse().buttons)
	}

	// Release.
	p.Process([]Event{{
		Type: EventPointer,
		Data: PointerEventData{X: 5, Y: 5, Buttons: 0, Source: "test"},
	}}, rec)

	ms := p.Mouse()
	if ms.dragTarget != nil {
		t.Error("dragTarget should be nil after release")
	}
	if ms.buttons != 0 {
		t.Errorf("buttons = %d, want 0 after release", ms.buttons)
	}
}

func TestPipelineDragSecondButtonNoTargetChange(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	recA := newRecorder("target-a")
	recB := newRecorder("target-b")

	regionA := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 50, Height: 50},
		Action: "a",
		Z:      1,
	}
	regionB := layout.HitRegion{
		Rect:   flex.Rect{X: 50, Y: 0, Width: 50, Height: 50},
		Action: "b",
		Z:      1,
	}
	p.UpdateTree([]HitResult{
		{Target: recA, Region: regionA},
		{Target: recB, Region: regionB},
	})

	// Press button 1 on recA (25, 25) — starts drag on recA.
	p.Process([]Event{{
		Type: EventClick,
		Data: PointerEventData{X: 25, Y: 25, Button: 1, Source: "test"},
	}}, recA)

	if p.Mouse().dragTarget != recA {
		t.Error("dragTarget should be recA after first press")
	}
	if p.Mouse().buttons != 1 {
		t.Errorf("buttons = %d, want 1 after first press", p.Mouse().buttons)
	}

	// Press button 2 on recB (75, 25) — additional button, should NOT change dragTarget.
	p.Process([]Event{{
		Type: EventClick,
		Data: PointerEventData{X: 75, Y: 25, Button: 2, Source: "test"},
	}}, recA)

	// dragTarget should still be recA.
	if p.Mouse().dragTarget != recA {
		t.Error("dragTarget should remain recA after second button press")
	}
	// buttons should have both bits 0 and 1 set.
	if p.Mouse().buttons != 3 {
		t.Errorf("buttons = %d, want 3 (bits 0+1) after second press", p.Mouse().buttons)
	}

	// Release all buttons (Buttons=0).
	p.Process([]Event{{
		Type: EventPointer,
		Data: PointerEventData{X: 75, Y: 25, Buttons: 0, Source: "test"},
	}}, recA)

	if p.Mouse().dragTarget != nil {
		t.Error("dragTarget should be nil after all buttons released")
	}
	if p.Mouse().buttons != 0 {
		t.Errorf("buttons = %d, want 0 after all released", p.Mouse().buttons)
	}
}

func TestPipelineDragNoHitNoStart(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("target")

	// No hit regions — empty tree.
	p.UpdateTree(nil)

	// Press button 1 at (50, 50) — no hit region.
	p.Process([]Event{{
		Type: EventClick,
		Data: PointerEventData{X: 50, Y: 50, Button: 1, Source: "test"},
	}}, rec)

	// Drag should not start.
	if p.Mouse().dragTarget != nil {
		t.Error("dragTarget should be nil when no hit region")
	}
	if p.Mouse().buttons != 0 {
		t.Errorf("buttons = %d, want 0 when no hit region", p.Mouse().buttons)
	}

	// Move pointer — no drag events should be dispatched.
	p.Process([]Event{{
		Type: EventPointer,
		Data: PointerEventData{X: 60, Y: 60, Button: 0, Source: "test"},
	}}, rec)

	for _, e := range rec.events {
		if e.Type == EventDrag || e.Type == EventDragEnd {
			t.Errorf("unexpected drag event %v when no drag started", e.Type)
		}
	}
}

func TestPipelineDragSingleFrameNoEvents(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("drag-target")

	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 100},
		Action: "drag",
		Z:      1,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	// Press and release in the same Process() call.
	// No drag events should be dispatched — just press handling.
	p.Process([]Event{
		{
			Type: EventClick,
			Data: PointerEventData{X: 10, Y: 10, Button: 1, Source: "test"},
		},
		{
			Type: EventPointer,
			Data: PointerEventData{X: 10, Y: 10, Button: 0, Source: "test"},
		},
	}, rec)

	// No drag events should be dispatched.
	for _, e := range rec.events {
		if e.Type == EventDrag || e.Type == EventDragEnd {
			t.Errorf("unexpected drag event %v in single-frame press+release", e.Type)
		}
	}

	// State should be cleared.
	if p.Mouse().dragTarget != nil {
		t.Error("dragTarget should be nil after release")
	}
	if p.Mouse().buttons != 0 {
		t.Errorf("buttons = %d, want 0 after release", p.Mouse().buttons)
	}
}

func TestPipelineDragReleaseOutsideWindow(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("drag-target")

	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 100},
		Action: "drag",
		Z:      1,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	// Press at (50, 50).
	p.Process([]Event{{
		Type: EventClick,
		Data: PointerEventData{X: 50, Y: 50, Button: 1, Source: "test"},
	}}, rec)

	// Move outside window — drag continues with negative coordinates.
	p.Process([]Event{{
		Type: EventPointer,
		Data: PointerEventData{X: -10, Y: -5, Buttons: 1, Source: "test"},
	}}, rec)

	// Verify EventDrag was dispatched with correct delta from dragStart (50,50) to (-10,-5).
	var dragEvents []Event
	for _, e := range rec.events {
		if e.Type == EventDrag {
			dragEvents = append(dragEvents, e)
		}
	}
	// First EventPointer dispatches 2 events: initial (0,0) + move delta (-60,-55).
	if len(dragEvents) < 2 {
		t.Fatalf("expected at least 2 EventDrag events, got %d", len(dragEvents))
	}
	dd := dragEvents[len(dragEvents)-1].Data.(DragEventData)
	if dd.DX != -60 || dd.DY != -55 {
		t.Errorf("EventDrag delta = (%f,%f), want (-60,-55)", dd.DX, dd.DY)
	}

	// Release outside window (Buttons=0).
	rec.events = nil
	p.Process([]Event{{
		Type: EventPointer,
		Data: PointerEventData{X: -10, Y: -5, Buttons: 0, Source: "test"},
	}}, rec)

	foundEnd := false
	for _, e := range rec.events {
		if e.Type == EventDragEnd {
			foundEnd = true
			break
		}
	}
	if !foundEnd {
		t.Error("EventDragEnd should be dispatched on release outside window")
	}

	// State should be cleared.
	if p.Mouse().dragTarget != nil {
		t.Error("dragTarget should be nil after release outside window")
	}
	if p.Mouse().buttons != 0 {
		t.Errorf("buttons = %d, want 0 after release", p.Mouse().buttons)
	}
}

func TestPipelineDragConsecutiveMoves(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("drag-target")

	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 200, Height: 200},
		Action: "drag",
		Z:      1,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	// Press at (100, 100).
	p.Process([]Event{{
		Type: EventClick,
		Data: PointerEventData{X: 100, Y: 100, Button: 1, Source: "test"},
	}}, rec)

	// Consecutive moves.
	moves := []struct {
		x, y   float64
		dx, dy float64 // expected delta from previous position
	}{
		{105, 100, 5, 0},
		{110, 110, 5, 10},
		{120, 105, 10, -5},
	}

	for i, m := range moves {
		p.Process([]Event{{
			Type: EventPointer,
			Data: PointerEventData{X: m.x, Y: m.y, Buttons: 1, Source: "test"},
		}}, rec)

		// The latest EventDrag should have the correct delta.
		var lastDrag *Event
		for _, e := range rec.events {
			if e.Type == EventDrag {
				lastDrag = &e
			}
		}
		if lastDrag == nil {
			t.Fatalf("move %d: no EventDrag dispatched", i)
		}
		dd := lastDrag.Data.(DragEventData)
		if dd.DX != m.dx || dd.DY != m.dy {
			t.Errorf("move %d: EventDrag delta = (%f,%f), want (%f,%f)",
				i, dd.DX, dd.DY, m.dx, m.dy)
		}
	}
}

// -------------------------------------------------------------------------
// Scroll routing tests
// -------------------------------------------------------------------------

func TestPipelineScrollToScrollableAncestor(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	child := newRecorder("child")
	parent := newRecorder("scrollable-parent")

	p.disp.SetParent(child, parent)

	// Parent is scrollable vertical, child is not.
	parentRegion := layout.HitRegion{
		Rect:       flex.Rect{X: 0, Y: 0, Width: 200, Height: 200},
		Action:     "parent",
		ScrollAxis: int(layout.ScrollVertical),
		Z:          1,
	}
	childRegion := layout.HitRegion{
		Rect:   flex.Rect{X: 10, Y: 10, Width: 100, Height: 50},
		Action: "child",
		Z:      2,
	}
	p.UpdateTree([]HitResult{
		{Target: parent, Region: parentRegion},
		{Target: child, Region: childRegion},
	})

	// Scroll down (button 5) over the child.
	events := []Event{{
		Type: EventScroll,
		Data: PointerEventData{X: 50, Y: 30, Button: 5, Source: "test"},
	}}
	handled := p.Process(events, parent)

	if !handled {
		t.Error("scroll over child of scrollable parent should be handled")
	}

	// Parent should receive the scroll event with dy=-1 (button 5 = scroll down).
	var scrollEvents []Event
	for _, e := range parent.events {
		if e.Type == EventScroll {
			scrollEvents = append(scrollEvents, e)
		}
	}
	if len(scrollEvents) != 1 {
		t.Fatalf("expected 1 scroll event on parent, got %d", len(scrollEvents))
	}
	dd, ok := scrollEvents[0].Data.(DragEventData)
	if !ok {
		t.Fatalf("scroll data is not DragEventData, got %T", scrollEvents[0].Data)
	}
	if dd.DX != 0 || dd.DY != -1 {
		t.Errorf("scroll delta = (%f,%f), want (0,-1)", dd.DX, dd.DY)
	}
}

func TestPipelineScrollVerticalIgnoresHorizontal(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	child := newRecorder("child")
	parent := newRecorder("scrollable-parent")

	p.disp.SetParent(child, parent)

	// Parent is scrollable vertical only.
	parentRegion := layout.HitRegion{
		Rect:       flex.Rect{X: 0, Y: 0, Width: 200, Height: 200},
		Action:     "parent",
		ScrollAxis: int(layout.ScrollVertical),
		Z:          1,
	}
	childRegion := layout.HitRegion{
		Rect:   flex.Rect{X: 10, Y: 10, Width: 100, Height: 50},
		Action: "child",
		Z:      2,
	}
	p.UpdateTree([]HitResult{
		{Target: parent, Region: parentRegion},
		{Target: child, Region: childRegion},
	})

	// Scroll left (button 6 = horizontal) over the child.
	// Vertical container should drop dx.
	events := []Event{{
		Type: EventScroll,
		Data: PointerEventData{X: 50, Y: 30, Button: 6, Source: "test"},
	}}
	handled := p.Process(events, parent)

	if handled {
		t.Error("horizontal scroll on vertical container should not be handled (dx filtered to 0)")
	}

	// No scroll events on parent.
	for _, e := range parent.events {
		if e.Type == EventScroll {
			t.Error("parent should not receive scroll event for filtered horizontal scroll")
		}
	}
}

func TestPipelineScrollHorizontalIgnoresVertical(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	child := newRecorder("child")
	parent := newRecorder("scrollable-parent")

	p.disp.SetParent(child, parent)

	// Parent is scrollable horizontal only.
	parentRegion := layout.HitRegion{
		Rect:       flex.Rect{X: 0, Y: 0, Width: 200, Height: 200},
		Action:     "parent",
		ScrollAxis: int(layout.ScrollHorizontal),
		Z:          1,
	}
	childRegion := layout.HitRegion{
		Rect:   flex.Rect{X: 10, Y: 10, Width: 100, Height: 50},
		Action: "child",
		Z:      2,
	}
	p.UpdateTree([]HitResult{
		{Target: parent, Region: parentRegion},
		{Target: child, Region: childRegion},
	})

	// Scroll down (button 5 = vertical) over the child.
	// Horizontal container should drop dy.
	events := []Event{{
		Type: EventScroll,
		Data: PointerEventData{X: 50, Y: 30, Button: 5, Source: "test"},
	}}
	handled := p.Process(events, parent)

	if handled {
		t.Error("vertical scroll on horizontal container should not be handled (dy filtered to 0)")
	}
}

func TestPipelineScrollBothKeepsBothAxes(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	child := newRecorder("child")
	parent := newRecorder("scrollable-parent")

	p.disp.SetParent(child, parent)

	// Parent is scrollable both axes.
	parentRegion := layout.HitRegion{
		Rect:       flex.Rect{X: 0, Y: 0, Width: 200, Height: 200},
		Action:     "parent",
		ScrollAxis: int(layout.ScrollBoth),
		Z:          1,
	}
	childRegion := layout.HitRegion{
		Rect:   flex.Rect{X: 10, Y: 10, Width: 100, Height: 50},
		Action: "child",
		Z:      2,
	}
	p.UpdateTree([]HitResult{
		{Target: parent, Region: parentRegion},
		{Target: child, Region: childRegion},
	})

	// Scroll left (button 6 = dx>0).
	events := []Event{{
		Type: EventScroll,
		Data: PointerEventData{X: 50, Y: 30, Button: 6, Source: "test"},
	}}
	handled := p.Process(events, parent)

	if !handled {
		t.Error("horizontal scroll on both-axis container should be handled")
	}

	var scrollEvents []Event
	for _, e := range parent.events {
		if e.Type == EventScroll {
			scrollEvents = append(scrollEvents, e)
		}
	}
	if len(scrollEvents) != 1 {
		t.Fatalf("expected 1 scroll event on parent, got %d", len(scrollEvents))
	}
	dd, ok := scrollEvents[0].Data.(DragEventData)
	if !ok {
		t.Fatalf("scroll data is not DragEventData, got %T", scrollEvents[0].Data)
	}
	if dd.DX != 1 || dd.DY != 0 {
		t.Errorf("scroll delta = (%f,%f), want (1,0)", dd.DX, dd.DY)
	}
}

func TestPipelineScrollHitSelfScrollable(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	self := newRecorder("self-scrollable")

	region := layout.HitRegion{
		Rect:       flex.Rect{X: 0, Y: 0, Width: 200, Height: 200},
		Action:     "self",
		ScrollAxis: int(layout.ScrollVertical),
		Z:          1,
	}
	p.UpdateTree([]HitResult{{Target: self, Region: region}})

	// Scroll down (button 5) directly on the scrollable target.
	events := []Event{{
		Type: EventScroll,
		Data: PointerEventData{X: 100, Y: 100, Button: 5, Source: "test"},
	}}
	handled := p.Process(events, self)

	if !handled {
		t.Error("scroll directly on scrollable target should be handled")
	}

	var scrollEvents []Event
	for _, e := range self.events {
		if e.Type == EventScroll {
			scrollEvents = append(scrollEvents, e)
		}
	}
	if len(scrollEvents) != 1 {
		t.Fatalf("expected 1 scroll event on target, got %d", len(scrollEvents))
	}
	dd, ok := scrollEvents[0].Data.(DragEventData)
	if !ok {
		t.Fatalf("scroll data is not DragEventData, got %T", scrollEvents[0].Data)
	}
	if dd.DX != 0 || dd.DY != -1 {
		t.Errorf("scroll delta = (%f,%f), want (0,-1)", dd.DX, dd.DY)
	}
}

func TestPipelineScrollNoScrollableAncestorToApp(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	child := newRecorder("child")
	parent := newRecorder("parent")

	p.disp.SetParent(child, parent)

	// Neither parent nor child is scrollable.
	parentRegion := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 200, Height: 200},
		Action: "parent",
		Z:      1,
	}
	childRegion := layout.HitRegion{
		Rect:   flex.Rect{X: 10, Y: 10, Width: 100, Height: 50},
		Action: "child",
		Z:      2,
	}
	p.UpdateTree([]HitResult{
		{Target: parent, Region: parentRegion},
		{Target: child, Region: childRegion},
	})

	// Scroll over child — no scrollable ancestor, should go to app (parent in this case).
	parent.events = nil
	child.events = nil

	events := []Event{{
		Type: EventScroll,
		Data: PointerEventData{X: 50, Y: 30, Button: 4, Source: "test"},
	}}
	handled := p.Process(events, parent)

	if handled {
		t.Error("scroll with no scrollable ancestor should not be marked handled")
	}

	// The raw event should be forwarded to the app (parent).
	foundScroll := false
	for _, e := range parent.events {
		if e.Type == EventScroll {
			foundScroll = true
			break
		}
	}
	if !foundScroll {
		t.Error("scroll event should be forwarded to app when no scrollable ancestor exists")
	}
}

func TestPipelineScrollOverNoHitRegionGoesToApp(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	app := newRecorder("app")

	// No hit regions at all.
	p.UpdateTree(nil)

	events := []Event{{
		Type: EventScroll,
		Data: PointerEventData{X: 50, Y: 30, Button: 4, Source: "test"},
	}}
	handled := p.Process(events, app)

	if handled {
		t.Error("scroll with no hit regions should not be marked handled")
	}

	// The raw event should be forwarded to the app.
	foundScroll := false
	for _, e := range app.events {
		if e.Type == EventScroll {
			foundScroll = true
			break
		}
	}
	if !foundScroll {
		t.Error("scroll event should be forwarded to app when no hit regions")
	}
}

func TestPipelineScrollParentScrollableChildNot(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	child := newRecorder("child")
	parent := newRecorder("scrollable-parent")
	grandparent := newRecorder("grandparent")

	p.disp.SetParent(child, parent)
	p.disp.SetParent(parent, grandparent)

	// Grandparent is scrollable, parent is not, child is not.
	grandparentRegion := layout.HitRegion{
		Rect:       flex.Rect{X: 0, Y: 0, Width: 300, Height: 300},
		Action:     "grandparent",
		ScrollAxis: int(layout.ScrollVertical),
		Z:          0,
	}
	parentRegion := layout.HitRegion{
		Rect:   flex.Rect{X: 10, Y: 10, Width: 200, Height: 200},
		Action: "parent",
		Z:      1,
	}
	childRegion := layout.HitRegion{
		Rect:   flex.Rect{X: 20, Y: 20, Width: 100, Height: 50},
		Action: "child",
		Z:      2,
	}
	p.UpdateTree([]HitResult{
		{Target: grandparent, Region: grandparentRegion},
		{Target: parent, Region: parentRegion},
		{Target: child, Region: childRegion},
	})

	// Scroll over child — should skip non-scrollable parent, find grandparent.
	events := []Event{{
		Type: EventScroll,
		Data: PointerEventData{X: 50, Y: 30, Button: 5, Source: "test"},
	}}
	handled := p.Process(events, grandparent)

	if !handled {
		t.Error("scroll should be handled by grandparent when parent is not scrollable")
	}

	var scrollEvents []Event
	for _, e := range grandparent.events {
		if e.Type == EventScroll {
			scrollEvents = append(scrollEvents, e)
		}
	}
	if len(scrollEvents) != 1 {
		t.Fatalf("expected 1 scroll event on grandparent, got %d", len(scrollEvents))
	}
	dd, ok := scrollEvents[0].Data.(DragEventData)
	if !ok {
		t.Fatalf("scroll data is not DragEventData, got %T", scrollEvents[0].Data)
	}
	if dd.DX != 0 || dd.DY != -1 {
		t.Errorf("scroll delta = (%f,%f), want (0,-1)", dd.DX, dd.DY)
	}

	// No scroll events on non-scrollable parent or child.
	for _, e := range parent.events {
		if e.Type == EventScroll {
			t.Error("non-scrollable parent should not receive scroll")
		}
	}
	for _, e := range child.events {
		if e.Type == EventScroll {
			t.Error("child should not receive scroll")
		}
	}
}

func TestPipelineScrollInvalidDataNoop(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	app := newRecorder("app")

	// Non-PointerEventData for EventScroll.
	events := []Event{{
		Type: EventScroll,
		Data: "invalid",
	}}
	handled := p.Process(events, app)

	if handled {
		t.Error("scroll with invalid data should not be handled")
	}

	// No events on app.
	if len(app.events) != 0 {
		t.Error("no events should be dispatched for invalid scroll data")
	}
}

func TestPipelineScrollUnknownButtonNoop(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("target")

	region := layout.HitRegion{
		Rect:       flex.Rect{X: 0, Y: 0, Width: 200, Height: 200},
		Action:     "target",
		ScrollAxis: int(layout.ScrollVertical),
		Z:          1,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	// Unknown button (e.g., 8).
	events := []Event{{
		Type: EventScroll,
		Data: PointerEventData{X: 100, Y: 100, Button: 8, Source: "test"},
	}}
	handled := p.Process(events, rec)

	if handled {
		t.Error("scroll with unknown button should not be handled")
	}

	// No events on target.
	for _, e := range rec.events {
		if e.Type == EventScroll {
			t.Error("no scroll event should be dispatched for unknown button")
		}
	}
}

func TestPipelineScrollUpDispatchedToContainer(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	child := newRecorder("child")
	parent := newRecorder("scrollable-parent")

	p.disp.SetParent(child, parent)

	parentRegion := layout.HitRegion{
		Rect:       flex.Rect{X: 0, Y: 0, Width: 200, Height: 200},
		Action:     "parent",
		ScrollAxis: int(layout.ScrollVertical),
		Z:          1,
	}
	childRegion := layout.HitRegion{
		Rect:   flex.Rect{X: 10, Y: 10, Width: 100, Height: 50},
		Action: "child",
		Z:      2,
	}
	p.UpdateTree([]HitResult{
		{Target: parent, Region: parentRegion},
		{Target: child, Region: childRegion},
	})

	// Scroll up (button 4 = dy>0) over the child.
	events := []Event{{
		Type: EventScroll,
		Data: PointerEventData{X: 50, Y: 30, Button: 4, Source: "test"},
	}}
	handled := p.Process(events, parent)

	if !handled {
		t.Error("scroll up over child of scrollable container should be handled")
	}

	var scrollEvents []Event
	for _, e := range parent.events {
		if e.Type == EventScroll {
			scrollEvents = append(scrollEvents, e)
		}
	}
	if len(scrollEvents) != 1 {
		t.Fatalf("expected 1 scroll event on parent, got %d", len(scrollEvents))
	}
	dd, ok := scrollEvents[0].Data.(DragEventData)
	if !ok {
		t.Fatalf("scroll data is not DragEventData, got %T", scrollEvents[0].Data)
	}
	if dd.DX != 0 || dd.DY != 1 {
		t.Errorf("scroll delta = (%f,%f), want (0,1) for button 4", dd.DX, dd.DY)
	}
}

func TestPipelineScrollHorizontalRightDispatched(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	child := newRecorder("child")
	parent := newRecorder("scrollable-parent")

	p.disp.SetParent(child, parent)

	parentRegion := layout.HitRegion{
		Rect:       flex.Rect{X: 0, Y: 0, Width: 200, Height: 200},
		Action:     "parent",
		ScrollAxis: int(layout.ScrollBoth),
		Z:          1,
	}
	childRegion := layout.HitRegion{
		Rect:   flex.Rect{X: 10, Y: 10, Width: 100, Height: 50},
		Action: "child",
		Z:      2,
	}
	p.UpdateTree([]HitResult{
		{Target: parent, Region: parentRegion},
		{Target: child, Region: childRegion},
	})

	// Scroll right (button 7 = dx<0) over the child.
	events := []Event{{
		Type: EventScroll,
		Data: PointerEventData{X: 50, Y: 30, Button: 7, Source: "test"},
	}}
	handled := p.Process(events, parent)

	if !handled {
		t.Error("scroll right over child of both-axis container should be handled")
	}

	var scrollEvents []Event
	for _, e := range parent.events {
		if e.Type == EventScroll {
			scrollEvents = append(scrollEvents, e)
		}
	}
	if len(scrollEvents) != 1 {
		t.Fatalf("expected 1 scroll event on parent, got %d", len(scrollEvents))
	}
	dd, ok := scrollEvents[0].Data.(DragEventData)
	if !ok {
		t.Fatalf("scroll data is not DragEventData, got %T", scrollEvents[0].Data)
	}
	if dd.DX != -1 || dd.DY != 0 {
		t.Errorf("scroll delta = (%f,%f), want (-1,0) for button 7", dd.DX, dd.DY)
	}
}

// -------------------------------------------------------------------------
// Context menu (right-click) tests
// -------------------------------------------------------------------------

func TestPipelineRightClickDispatchesContextMenu(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	child := newRecorder("child")
	parent := newRecorder("parent")
	p.disp.SetParent(child, parent)

	childRegion := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 40},
		Action: "sample:context",
		Z:      1,
	}
	p.UpdateTree([]HitResult{{Target: child, Region: childRegion}})

	events := []Event{{
		Type: EventClick,
		Data: PointerEventData{X: 50, Y: 20, Button: 3, Source: "test"},
	}}

	handled := p.Process(events, parent)
	if !handled {
		t.Error("right-click should be handled")
	}

	// Child (hit target) should receive EventContextMenu with PointerEventData via bubble.
	foundCtx := false
	for _, e := range child.events {
		if e.Type == EventContextMenu {
			foundCtx = true
			if _, ok := e.Data.(PointerEventData); !ok {
				t.Errorf("child EventContextMenu data type = %T, want PointerEventData", e.Data)
			}
		}
	}
	if !foundCtx {
		t.Error("no EventContextMenu dispatched to child")
	}

	// No EventClick should be dispatched from a right-click.
	for _, e := range child.events {
		if e.Type == EventClick {
			t.Error("EventClick should not be dispatched on right-click")
		}
	}
}

func TestPipelineRightClickBubblesToParent(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	child := newRecorder("child")
	parent := newRecorder("parent")
	p.disp.SetParent(child, parent)

	childRegion := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 50, Height: 40},
		Action: "child:ctx",
		Z:      2,
	}
	p.UpdateTree([]HitResult{{Target: child, Region: childRegion}})

	events := []Event{{
		Type: EventClick,
		Data: PointerEventData{X: 25, Y: 20, Button: 3, Source: "test"},
	}}

	p.Process(events, parent)

	// Both child and parent should receive EventContextMenu (bubbling).
	childCtx := false
	parentCtx := false
	for _, e := range child.events {
		if e.Type == EventContextMenu {
			childCtx = true
		}
	}
	for _, e := range parent.events {
		if e.Type == EventContextMenu {
			parentCtx = true
		}
	}
	if !childCtx {
		t.Error("child should receive EventContextMenu (first hit)")
	}
	if !parentCtx {
		t.Error("parent should receive EventContextMenu via bubbling")
	}
}

func TestPipelineLeftClickStillDispatchesClick(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("btn")

	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 40},
		Action: "sample:increment",
		Z:      1,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	// Button 1 (left-click) — still dispatches EventClick.
	events := []Event{{
		Type: EventClick,
		Data: PointerEventData{X: 50, Y: 20, Button: 1, Source: "test"},
	}}

	handled := p.Process(events, rec)
	if !handled {
		t.Error("left-click should be handled")
	}

	foundClick := false
	for _, e := range rec.events {
		if e.Type == EventClick {
			foundClick = true
			break
		}
	}
	if !foundClick {
		t.Error("left-click should dispatch EventClick")
	}

	// No EventContextMenu from left-click.
	for _, e := range rec.events {
		if e.Type == EventContextMenu {
			t.Error("EventContextMenu should not be dispatched on left-click")
		}
	}
}

func TestPipelineRightClickNoHitNoDispatch(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("app")

	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 40},
		Action: "btn",
		Z:      1,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	// Click outside hit region.
	events := []Event{{
		Type: EventClick,
		Data: PointerEventData{X: 200, Y: 200, Button: 3, Source: "test"},
	}}

	handled := p.Process(events, rec)
	if handled {
		t.Error("right-click outside hit region should not be handled")
	}

	for _, e := range rec.events {
		if e.Type == EventContextMenu {
			t.Error("no EventContextMenu should be dispatched for miss")
		}
	}
}

func TestPipelineRightClickNoRegionsNoDispatch(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("app")

	// No hit regions.
	p.UpdateTree(nil)

	events := []Event{{
		Type: EventClick,
		Data: PointerEventData{X: 50, Y: 20, Button: 3, Source: "test"},
	}}

	handled := p.Process(events, rec)
	if handled {
		t.Error("right-click with no regions should not be handled")
	}
}

// -------------------------------------------------------------------------
// Auto-focus tests
// -------------------------------------------------------------------------

func TestPipelineAutoFocusOnFirstRender(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	input1 := newRecorder("input1")
	input2 := newRecorder("input2")

	// Mark input1 as auto-focus target.
	p.SetAutoFocusTarget(input1, true)

	regions := []HitResult{
		{Target: input1, Region: layout.HitRegion{Rect: flex.Rect{X: 0, Y: 0, Width: 100, Height: 30}, Action: "input1", Z: 1, InputBinding: &fakeInputBinding{}}},
		{Target: input2, Region: layout.HitRegion{Rect: flex.Rect{X: 100, Y: 0, Width: 100, Height: 30}, Action: "input2", Z: 1, InputBinding: &fakeInputBinding{}}},
	}

	p.UpdateTree(regions)

	// input1 should be focused.
	if p.fm.Focused() != input1 {
		t.Errorf("Focused() = %v, want input1 (first AutoFocus)", p.fm.Focused())
	}

	// input1 should have received EventFocus.
	foundFocus := false
	for _, e := range input1.events {
		if e.Type == EventFocus {
			foundFocus = true
			break
		}
	}
	if !foundFocus {
		t.Error("input1 should receive EventFocus from auto-focus")
	}
}

func TestPipelineAutoFocusFirstInRegionsWins(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	first := newRecorder("first")
	second := newRecorder("second")

	// Both targets request auto-focus. First in regions list should win.
	p.SetAutoFocusTarget(first, true)
	p.SetAutoFocusTarget(second, true)

	regions := []HitResult{
		{Target: first, Region: layout.HitRegion{Rect: flex.Rect{X: 0, Y: 0, Width: 100, Height: 30}, Action: "first", Z: 1}},
		{Target: second, Region: layout.HitRegion{Rect: flex.Rect{X: 100, Y: 0, Width: 100, Height: 30}, Action: "second", Z: 1}},
	}

	p.UpdateTree(regions)

	// First in regions list gets focus.
	if p.fm.Focused() != first {
		t.Errorf("Focused() = %v, want first (first in regions)", p.fm.Focused())
	}
}

func TestPipelineAutoFocusNoDuplicate(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 30},
		Action: "input",
		Z:      1,
	}

	p.SetAutoFocusTarget(rec, true)

	// First UpdateTree: auto-focus triggers.
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	firstFocus := p.fm.Focused()

	// Clear events from initial focus.
	rec.events = nil

	// Blur the target to simulate manual blur.
	p.fm.Blur()

	// Second UpdateTree: should NOT re-auto-focus.
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	if p.fm.Focused() != nil {
		t.Error("auto-focus should not re-trigger for already-tracked target")
	}

	// Ensure original focus worked.
	if firstFocus != rec {
		t.Errorf("first auto-focus should focus rec, got %v", firstFocus)
	}
}

func TestPipelineAutoFocusReAddTriggersAgain(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 30},
		Action: "input",
		Z:      1,
	}

	p.SetAutoFocusTarget(rec, true)

	// First appearance: auto-focus triggers.
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	if p.fm.Focused() != rec {
		t.Fatal("first auto-focus should focus rec")
	}

	// Clear events and blur.
	rec.events = nil
	p.fm.Blur()

	// Simulate removal: UpdateTree without rec, then re-add.
	p.UpdateTree(nil)

	// Re-add: should trigger auto-focus again.
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	if p.fm.Focused() != rec {
		t.Error("auto-focus should trigger again on re-add")
	}
}

// -------------------------------------------------------------------------
// Disabled click pass-through and tab skip tests (TASK-019)
// -------------------------------------------------------------------------

func TestPipelineClickOnDisabledPassesThrough(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	b := &fakeInputBinding{}
	disabledInput := newRecorder("disabled-input")
	parent := newRecorder("parent")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 100, Height: 50},
		Action:       "input",
		Z:            2,
		InputBinding: b,
	}
	parentRegion := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 200, Height: 100},
		Action: "parent",
		Z:      1,
	}
	p.UpdateTree([]HitResult{
		{Target: disabledInput, Region: region},
		{Target: parent, Region: parentRegion},
	})
	p.SetDisabledTarget(disabledInput, true)

	// Click on disabled input region.
	events := []Event{{
		Type: EventClick,
		Data: PointerEventData{X: 50, Y: 25, Button: 1, Source: "test"},
	}}

	handled := p.Process(events, parent)

	// Click on disabled should NOT be handled (passes through).
	if handled {
		t.Error("click on disabled field should not be handled (pass-through)")
	}

	// Disabled input should NOT receive focus.
	if p.fm.Focused() == disabledInput {
		t.Error("disabled input should not receive focus on click")
	}

	// The binding should NOT have been called.
	if b.applied {
		t.Error("binding.ApplyEvent should not be called for disabled field")
	}
}

func TestPipelineTabSkipsDisabledFields(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	recA := newRecorder("a")
	recB := newRecorder("b-disabled")
	recC := newRecorder("c")

	regions := []HitResult{
		{Target: recA, Region: layout.HitRegion{Rect: flex.Rect{X: 0, Y: 0, Width: 50, Height: 30}, Action: "a", Z: 1, InputBinding: &fakeInputBinding{}, TabIndex: 0}},
		{Target: recB, Region: layout.HitRegion{Rect: flex.Rect{X: 50, Y: 0, Width: 50, Height: 30}, Action: "b", Z: 1, InputBinding: &fakeInputBinding{}, TabIndex: 1}},
		{Target: recC, Region: layout.HitRegion{Rect: flex.Rect{X: 100, Y: 0, Width: 50, Height: 30}, Action: "c", Z: 1, InputBinding: &fakeInputBinding{}, TabIndex: 2}},
	}
	p.UpdateTree(regions)
	p.SetDisabledTarget(recB, true)

	// Focus A, tab should skip B and go to C.
	p.fm.Focus(recA)
	handled := p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: "Tab", Source: "test"},
	}}, recA)

	if !handled {
		t.Error("Tab should be handled")
	}
	if p.fm.Focused() != recC {
		t.Errorf("Focused() = %v, want recC (disabled B should be skipped)", p.fm.Focused())
	}
}

func TestPipelineTabSkipsDisabledWrap(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	recA := newRecorder("a")
	recB := newRecorder("b-disabled")
	recC := newRecorder("c")

	regions := []HitResult{
		{Target: recA, Region: layout.HitRegion{Rect: flex.Rect{X: 0, Y: 0, Width: 50, Height: 30}, Action: "a", Z: 1, InputBinding: &fakeInputBinding{}, TabIndex: 0}},
		{Target: recB, Region: layout.HitRegion{Rect: flex.Rect{X: 50, Y: 0, Width: 50, Height: 30}, Action: "b", Z: 1, InputBinding: &fakeInputBinding{}, TabIndex: 1}},
		{Target: recC, Region: layout.HitRegion{Rect: flex.Rect{X: 100, Y: 0, Width: 50, Height: 30}, Action: "c", Z: 1, InputBinding: &fakeInputBinding{}, TabIndex: 2}},
	}
	p.UpdateTree(regions)
	p.SetDisabledTarget(recB, true)

	// Focus C, tab forward wraps to A (skipping disabled B).
	p.fm.Focus(recC)
	handled := p.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: "Tab", Source: "test"},
	}}, recA)

	if !handled {
		t.Error("Tab wrap should be handled")
	}
	if p.fm.Focused() != recA {
		t.Errorf("Focused() = %v, want recA (wrap from C, skip disabled B)", p.fm.Focused())
	}
}

func TestPipelineAutoFocusDisabledFieldNoAutoFocus(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("disabled-input")

	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 30},
		Action: "input",
		Z:      1,
	}

	// Mark as auto-focus target but also disabled — should NOT get focus.
	p.SetAutoFocusTarget(rec, true)
	p.SetDisabledTarget(rec, true)

	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	if p.fm.Focused() == rec {
		t.Error("disabled field should not be auto-focused")
	}
}

func TestPipelineAutoFocusNoAutoFocusNodes(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 30},
		Action: "input",
		Z:      1,
	}

	// No AutoFocus=true nodes.
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	if p.fm.Focused() != nil {
		t.Error("no auto-focus should happen without AutoFocus nodes")
	}
}

func TestPipelineAutoFocusEmptyRegionsNoop(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()

	// No regions.
	p.UpdateTree(nil)

	if p.fm.Focused() != nil {
		t.Error("no auto-focus with empty regions")
	}
}

func TestPipelineAutoFocusTargetAlreadyFocusedNoop(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 30},
		Action: "input",
		Z:      1,
	}

	// Mark as auto-focus target.
	p.SetAutoFocusTarget(rec, true)

	// Manually focus first.
	p.fm.Focus(rec)
	rec.events = nil

	// UpdateTree with auto-focus target that's already focused.
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	// Should not dispatch duplicate focus/blur.
	for _, e := range rec.events {
		if e.Type == EventFocus || e.Type == EventBlur {
			t.Errorf("no additional focus/blur for already-focused auto-focus target, got %v", e.Type)
		}
	}

	// Focus should still be on rec.
	if p.fm.Focused() != rec {
		t.Error("focus should remain on rec")
	}
}

// -------------------------------------------------------------------------
// Clipboard shortcuts (Ctrl+C/V/X) tests
// -------------------------------------------------------------------------

// fakeClipboardAwareBinding extends fakeInputBinding to implement clipboardAwareBinding.
type fakeClipboardAwareBinding struct {
	fakeInputBinding
	text     string
	cursor   int
	selStart int
	selEnd   int
	readOnly bool
	disabled bool
}

func (f *fakeClipboardAwareBinding) HasSelection() bool {
	return f.selStart >= 0 && f.selEnd >= 0 && f.selStart != f.selEnd
}

func (f *fakeClipboardAwareBinding) SelectedText() string {
	if !f.HasSelection() {
		return ""
	}
	start, end := f.selStart, f.selEnd
	if start > end {
		start, end = end, start
	}
	runes := []rune(f.text)
	if start < 0 {
		start = 0
	}
	if end > len(runes) {
		end = len(runes)
	}
	if start >= end {
		return ""
	}
	return string(runes[start:end])
}

func (f *fakeClipboardAwareBinding) ReadOnly() bool { return f.readOnly }
func (f *fakeClipboardAwareBinding) Disabled() bool { return f.disabled }
func (f *fakeClipboardAwareBinding) Text() string   { return f.text }
func (f *fakeClipboardAwareBinding) Cursor() int    { return f.cursor }
func (f *fakeClipboardAwareBinding) SetText(t string) {
	f.applied = true
	f.text = t
}
func (f *fakeClipboardAwareBinding) SetCursor(pos int) { f.cursor = pos }
func (f *fakeClipboardAwareBinding) ClearSelection() {
	f.selStart = f.cursor
	f.selEnd = f.cursor
}
func (f *fakeClipboardAwareBinding) SelectionRange() (int, int) {
	if !f.HasSelection() {
		return -1, -1
	}
	return f.selStart, f.selEnd
}

// simpleFakeClipboard implements core.Clipboard with a single string value.
type simpleFakeClipboard struct {
	data string
	err  error
}

func (fc *simpleFakeClipboard) Read(mime string) (string, error) {
	if fc.err != nil {
		return "", fc.err
	}
	return fc.data, nil
}

func (fc *simpleFakeClipboard) Write(mime, data string) error {
	if fc.err != nil {
		return fc.err
	}
	fc.data = data
	return nil
}

func TestPipelineClipboardCopyCopiesSelection(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	fc := &simpleFakeClipboard{}
	p.SetClipboard(fc)

	b := &fakeClipboardAwareBinding{
		text:     "hello world",
		cursor:   11,
		selStart: 0,
		selEnd:   5,
	}
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: b,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	p.fm.Focus(rec)

	// Press Ctrl first, then C.
	p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Key: KeyControlLeft, Source: "test"}}}, rec)
	handled := p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Rune: 'c', Key: "c", Source: "test"}}}, rec)

	if !handled {
		t.Error("Ctrl+C should be handled")
	}
	if fc.data != "hello" {
		t.Errorf("clipboard data = %q, want %q", fc.data, "hello")
	}
}

func TestPipelineClipboardCopyNoSelectionNoop(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	fc := &simpleFakeClipboard{}
	p.SetClipboard(fc)

	b := &fakeClipboardAwareBinding{
		text:     "hello",
		cursor:   0,
		selStart: 0,
		selEnd:   0,
	}
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: b,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	p.fm.Focus(rec)

	p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Key: KeyControlLeft, Source: "test"}}}, rec)
	handled := p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Rune: 'c', Key: "c", Source: "test"}}}, rec)

	if !handled {
		t.Error("Ctrl+C should still be handled even without selection")
	}
	if fc.data != "" {
		t.Errorf("clipboard data = %q, want empty (no selection)", fc.data)
	}
}

func TestPipelineClipboardPasteInsertsText(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	fc := &simpleFakeClipboard{data: "pasted!"}
	p.SetClipboard(fc)

	b := &fakeClipboardAwareBinding{
		text:     "hello ",
		cursor:   6,
		selStart: -1,
		selEnd:   -1,
	}
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: b,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	p.fm.Focus(rec)

	p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Key: KeyControlLeft, Source: "test"}}}, rec)
	handled := p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Rune: 'v', Key: "v", Source: "test"}}}, rec)

	if !handled {
		t.Error("Ctrl+V should be handled")
	}
	if b.text != "hello pasted!" {
		t.Errorf("text = %q, want %q", b.text, "hello pasted!")
	}
	if b.cursor != 13 {
		t.Errorf("cursor = %d, want 13", b.cursor)
	}
}

func TestPipelineClipboardPasteReplacesSelection(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	fc := &simpleFakeClipboard{data: "hi"}
	p.SetClipboard(fc)

	b := &fakeClipboardAwareBinding{
		text:     "hello world",
		cursor:   11,
		selStart: 0,
		selEnd:   5,
	}
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: b,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	p.fm.Focus(rec)

	p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Key: KeyControlLeft, Source: "test"}}}, rec)
	handled := p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Rune: 'v', Key: "v", Source: "test"}}}, rec)

	if !handled {
		t.Error("Ctrl+V should be handled")
	}
	if b.text != "hi world" {
		t.Errorf("text = %q, want %q", b.text, "hi world")
	}
	if b.cursor != 2 {
		t.Errorf("cursor = %d, want 2", b.cursor)
	}
}

func TestPipelineClipboardCutCopiesAndDeletesSelection(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	fc := &simpleFakeClipboard{}
	p.SetClipboard(fc)

	b := &fakeClipboardAwareBinding{
		text:     "hello world",
		cursor:   11,
		selStart: 6,
		selEnd:   11,
	}
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: b,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	p.fm.Focus(rec)

	p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Key: KeyControlLeft, Source: "test"}}}, rec)
	handled := p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Rune: 'x', Key: "x", Source: "test"}}}, rec)

	if !handled {
		t.Error("Ctrl+X should be handled")
	}
	if fc.data != "world" {
		t.Errorf("clipboard data = %q, want %q", fc.data, "world")
	}
	if b.text != "hello " {
		t.Errorf("text = %q, want %q", b.text, "hello ")
	}
	if b.cursor != 6 {
		t.Errorf("cursor = %d, want 6", b.cursor)
	}
}

func TestPipelineClipboardPasteReadOnlyNoop(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	fc := &simpleFakeClipboard{data: "should not appear"}
	p.SetClipboard(fc)

	b := &fakeClipboardAwareBinding{
		text:     "original",
		cursor:   8,
		selStart: -1,
		selEnd:   -1,
		readOnly: true,
	}
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: b,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	p.fm.Focus(rec)

	p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Key: KeyControlLeft, Source: "test"}}}, rec)
	handled := p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Rune: 'v', Key: "v", Source: "test"}}}, rec)

	if !handled {
		t.Error("Ctrl+V on ReadOnly should still be handled (shortcut recognized)")
	}
	if b.text != "original" {
		t.Errorf("text = %q, want %q (ReadOnly should prevent paste)", b.text, "original")
	}
}

func TestPipelineClipboardCopyNoClipboardNoop(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	// No clipboard set.

	b := &fakeClipboardAwareBinding{
		text:     "hello",
		cursor:   5,
		selStart: 0,
		selEnd:   5,
	}
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: b,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	p.fm.Focus(rec)

	p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Key: KeyControlLeft, Source: "test"}}}, rec)
	handled := p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Rune: 'c', Key: "c", Source: "test"}}}, rec)

	if !handled {
		t.Error("Ctrl+C should still be handled (shortcut recognized) even without clipboard")
	}
	// No panic, no crash.
}

func TestPipelineClipboardCutNoSelectionNoop(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	fc := &simpleFakeClipboard{}
	p.SetClipboard(fc)

	b := &fakeClipboardAwareBinding{
		text:     "hello",
		cursor:   3,
		selStart: -1,
		selEnd:   -1,
	}
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: b,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	p.fm.Focus(rec)

	p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Key: KeyControlLeft, Source: "test"}}}, rec)
	handled := p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Rune: 'x', Key: "x", Source: "test"}}}, rec)

	if !handled {
		t.Error("Ctrl+X should still be handled even without selection")
	}
	if fc.data != "" {
		t.Errorf("clipboard data = %q, want empty (no selection)", fc.data)
	}
	if b.text != "hello" {
		t.Errorf("text should not change when no selection, got %q", b.text)
	}
}

func TestPipelineClipboardEmptyClipboardPasteNoop(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	fc := &simpleFakeClipboard{data: ""}
	p.SetClipboard(fc)

	b := &fakeClipboardAwareBinding{
		text:     "hello",
		cursor:   5,
		selStart: -1,
		selEnd:   -1,
	}
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: b,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	p.fm.Focus(rec)

	p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Key: KeyControlLeft, Source: "test"}}}, rec)
	handled := p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Rune: 'v', Key: "v", Source: "test"}}}, rec)

	if !handled {
		t.Error("Ctrl+V should still be handled even with empty clipboard")
	}
	if b.text != "hello" {
		t.Errorf("text = %q, want %q (empty clipboard should not change text)", b.text, "hello")
	}
}

func TestPipelineClipboardPasteIntoEmptyField(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	fc := &simpleFakeClipboard{data: "pasted content"}
	p.SetClipboard(fc)

	b := &fakeClipboardAwareBinding{
		text:     "",
		cursor:   0,
		selStart: -1,
		selEnd:   -1,
	}
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: b,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	p.fm.Focus(rec)

	p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Key: KeyControlLeft, Source: "test"}}}, rec)
	handled := p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Rune: 'v', Key: "v", Source: "test"}}}, rec)

	if !handled {
		t.Error("Ctrl+V should be handled")
	}
	if b.text != "pasted content" {
		t.Errorf("text = %q, want %q", b.text, "pasted content")
	}
	if b.cursor != 14 {
		t.Errorf("cursor = %d, want 14", b.cursor)
	}
}

func TestPipelineClipboardClipboardErrorReadNoop(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	fc := &simpleFakeClipboard{err: assertError{}}
	p.SetClipboard(fc)

	b := &fakeClipboardAwareBinding{
		text:     "original",
		cursor:   8,
		selStart: -1,
		selEnd:   -1,
	}
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: b,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	p.fm.Focus(rec)

	p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Key: KeyControlLeft, Source: "test"}}}, rec)
	handled := p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Rune: 'v', Key: "v", Source: "test"}}}, rec)

	if !handled {
		t.Error("Ctrl+V should still be handled even with clipboard error")
	}
	if b.text != "original" {
		t.Errorf("text should not change on clipboard error, got %q", b.text)
	}
}

func TestPipelineClipboardClipboardErrorWriteSilentNoop(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	fc := &simpleFakeClipboard{err: assertError{}}
	p.SetClipboard(fc)

	b := &fakeClipboardAwareBinding{
		text:     "hello world",
		cursor:   11,
		selStart: 0,
		selEnd:   5,
	}
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: b,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	p.fm.Focus(rec)

	p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Key: KeyControlLeft, Source: "test"}}}, rec)
	handled := p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Rune: 'c', Key: "c", Source: "test"}}}, rec)

	if !handled {
		t.Error("Ctrl+C should still be handled even with clipboard write error")
	}
	// No panic, no crash.
}

func TestPipelineClipboardFocusNotOnInputNoop(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	fc := &simpleFakeClipboard{data: "data"}
	p.SetClipboard(fc)

	// No input binding — focus on a non-input target.
	rec := newRecorder("btn")

	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 40},
		Action: "btn",
		Z:      1,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	p.fm.Focus(rec)

	p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Key: KeyControlLeft, Source: "test"}}}, rec)
	handled := p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Rune: 'c', Key: "c", Source: "test"}}}, rec)

	if handled {
		t.Error("Ctrl+C on non-input target should not be handled")
	}
}

func TestPipelineClipboardCutNoClipboardNoop(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	// No clipboard set.

	b := &fakeClipboardAwareBinding{
		text:     "hello",
		cursor:   5,
		selStart: 0,
		selEnd:   5,
	}
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: b,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	p.fm.Focus(rec)

	p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Key: KeyControlLeft, Source: "test"}}}, rec)
	handled := p.Process([]Event{{Type: EventKeyDown, Data: KeyEventData{Rune: 'x', Key: "x", Source: "test"}}}, rec)

	if !handled {
		t.Error("Ctrl+X should still be handled (shortcut recognized) even without clipboard")
	}
	// No panic, no crash.
}

// -------------------------------------------------------------------------
// IME composition event routing tests (TASK-023)
// -------------------------------------------------------------------------

func TestPipelineCompositionStartDispatchedToFocused(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	input := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: &fakeInputBinding{},
	}
	p.UpdateTree([]HitResult{{Target: input, Region: region}})
	p.fm.Focus(input)

	input.events = nil

	compEvt := Event{
		Type: EventCompositionStart,
		Data: CompositionEventData{ComposingText: "", CommittedText: ""},
	}
	handled := p.Process([]Event{compEvt}, input)
	// Composition events don't return handled=true themselves.
	_ = handled

	foundStart := false
	for _, e := range input.events {
		if e.Type == EventCompositionStart {
			foundStart = true
			break
		}
	}
	if !foundStart {
		t.Error("focused target did not receive EventCompositionStart")
	}
}

func TestPipelineCompositionUpdateCarriesData(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	input := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: &fakeInputBinding{},
	}
	p.UpdateTree([]HitResult{{Target: input, Region: region}})
	p.fm.Focus(input)

	input.events = nil

	compEvt := Event{
		Type: EventCompositionUpdate,
		Data: CompositionEventData{
			ComposingText: "こん",
			CommittedText: "",
		},
	}
	p.Process([]Event{compEvt}, input)

	found := false
	for _, e := range input.events {
		if e.Type == EventCompositionUpdate {
			found = true
			cd, ok := e.Data.(CompositionEventData)
			if !ok {
				t.Fatalf("EventCompositionUpdate.Data type = %T, want CompositionEventData", e.Data)
			}
			if cd.ComposingText != "こん" {
				t.Errorf("ComposingText = %q, want %q", cd.ComposingText, "こん")
			}
			if cd.CommittedText != "" {
				t.Errorf("CommittedText = %q, want %q", cd.CommittedText, "")
			}
			break
		}
	}
	if !found {
		t.Error("focused target did not receive EventCompositionUpdate")
	}
}

func TestPipelineCompositionEndDispatchedToFocused(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	input := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: &fakeInputBinding{},
	}
	p.UpdateTree([]HitResult{{Target: input, Region: region}})
	p.fm.Focus(input)

	input.events = nil

	compEvt := Event{
		Type: EventCompositionEnd,
		Data: CompositionEventData{
			ComposingText: "",
			CommittedText: "完成",
		},
	}
	p.Process([]Event{compEvt}, input)

	foundEnd := false
	for _, e := range input.events {
		if e.Type == EventCompositionEnd {
			foundEnd = true
			cd, ok := e.Data.(CompositionEventData)
			if !ok {
				t.Fatalf("EventCompositionEnd.Data type = %T, want CompositionEventData", e.Data)
			}
			if cd.CommittedText != "完成" {
				t.Errorf("CommittedText = %q, want %q", cd.CommittedText, "完成")
			}
			break
		}
	}
	if !foundEnd {
		t.Error("focused target did not receive EventCompositionEnd")
	}
}

func TestPipelineCompositionDroppedWithoutFocus(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	input := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: &fakeInputBinding{},
	}
	p.UpdateTree([]HitResult{{Target: input, Region: region}})
	// Deliberately NOT focusing the input.

	compEvt := Event{
		Type: EventCompositionUpdate,
		Data: CompositionEventData{ComposingText: "abc", CommittedText: ""},
	}
	p.Process([]Event{compEvt}, input)

	for _, e := range input.events {
		if e.Type == EventCompositionStart || e.Type == EventCompositionUpdate || e.Type == EventCompositionEnd {
			t.Errorf("composition event %v should be dropped when no focused target", e.Type)
		}
	}
}

func TestPipelineCompositionEmptyUpdateDispatched(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	input := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: &fakeInputBinding{},
	}
	p.UpdateTree([]HitResult{{Target: input, Region: region}})
	p.fm.Focus(input)
	input.events = nil

	// Composition update with empty composing text (composition clearing).
	compEvt := Event{
		Type: EventCompositionUpdate,
		Data: CompositionEventData{ComposingText: "", CommittedText: ""},
	}
	p.Process([]Event{compEvt}, input)

	found := false
	for _, e := range input.events {
		if e.Type == EventCompositionUpdate {
			found = true
			break
		}
	}
	if !found {
		t.Error("EventCompositionUpdate with empty ComposingText should still be dispatched")
	}
}

func TestPipelineCompositionEndWithoutStart(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	input := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: &fakeInputBinding{},
	}
	p.UpdateTree([]HitResult{{Target: input, Region: region}})
	p.fm.Focus(input)
	input.events = nil

	// Composition end without preceding start — still dispatched (robustness).
	compEvt := Event{
		Type: EventCompositionEnd,
		Data: CompositionEventData{ComposingText: "", CommittedText: "final"},
	}
	p.Process([]Event{compEvt}, input)

	foundEnd := false
	for _, e := range input.events {
		if e.Type == EventCompositionEnd {
			foundEnd = true
			break
		}
	}
	if !foundEnd {
		t.Error("EventCompositionEnd without preceding Start should still be dispatched")
	}
}

func TestPipelineCompositionMultipleInFrame(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	input := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: &fakeInputBinding{},
	}
	p.UpdateTree([]HitResult{{Target: input, Region: region}})
	p.fm.Focus(input)
	input.events = nil

	// Multiple composition events in one frame.
	p.Process([]Event{
		{Type: EventCompositionStart, Data: CompositionEventData{ComposingText: "", CommittedText: ""}},
		{Type: EventCompositionUpdate, Data: CompositionEventData{ComposingText: "a", CommittedText: ""}},
		{Type: EventCompositionUpdate, Data: CompositionEventData{ComposingText: "ab", CommittedText: ""}},
		{Type: EventCompositionEnd, Data: CompositionEventData{ComposingText: "", CommittedText: "ab"}},
	}, input)

	gotStart, gotUpdate, gotEnd := 0, 0, 0
	for _, e := range input.events {
		switch e.Type {
		case EventCompositionStart:
			gotStart++
		case EventCompositionUpdate:
			gotUpdate++
		case EventCompositionEnd:
			gotEnd++
		default:
		}
	}

	if gotStart != 1 {
		t.Errorf("EventCompositionStart count = %d, want 1", gotStart)
	}
	if gotUpdate != 2 {
		t.Errorf("EventCompositionUpdate count = %d, want 2", gotUpdate)
	}
	if gotEnd != 1 {
		t.Errorf("EventCompositionEnd count = %d, want 1", gotEnd)
	}
}

// assertError is a simple error type for testing error paths.
type assertError struct{}

func (assertError) Error() string { return "assert error" }

// -------------------------------------------------------------------------
// PropagateStatus tests
// -------------------------------------------------------------------------

func TestPropagateStatus_SetsHoveredByHitRegionInstanceKey(t *testing.T) {
	p := NewEventPipeline()
	rec := newRecorder("screen")
	p.UpdateTree([]HitResult{{
		Target: rec,
		Region: layout.HitRegion{
			Rect:        flex.Rect{X: 0, Y: 0, Width: 100, Height: 40},
			InstanceKey: "button:primary",
		},
	}})

	p.Process([]Event{{
		Type: EventPointer,
		Data: PointerEventData{X: 10, Y: 10, Source: "test"},
	}}, rec)

	root := &render.RenderNode{
		Kind: render.KindView,
		Children: []render.RenderNode{
			{Kind: render.KindText, InstanceKey: "button:primary", Text: "hit"},
			{Kind: render.KindText, InstanceKey: "button:secondary", Text: "miss"},
		},
	}
	p.PropagateStatus(root)

	if root.Children[0].NodeStatus&render.StatusHovered == 0 {
		t.Error("expected hovered status on matching instance key")
	}
	if root.Children[1].NodeStatus&render.StatusHovered != 0 {
		t.Error("did not expect hovered status on non-matching instance key")
	}
}

func TestPropagateStatus_FocusVisibleOnlyMarksFocusedTarget(t *testing.T) {
	p := NewEventPipeline()
	left := newRecorder("pane:left")
	right := newRecorder("pane:right")
	p.UpdateTree([]HitResult{
		{Target: left, Region: layout.HitRegion{Rect: flex.Rect{X: 0, Y: 0, Width: 50, Height: 40}, Focusable: true, TabIndex: 0}},
		{Target: right, Region: layout.HitRegion{Rect: flex.Rect{X: 50, Y: 0, Width: 50, Height: 40}, Focusable: true, TabIndex: 1}},
	})
	p.fm.FocusVisibleTarget(left, true)

	root := &render.RenderNode{
		Kind: render.KindView,
		Children: []render.RenderNode{
			{Kind: render.KindView, InstanceKey: "pane:left", FocusVisibleStyle: "focus"},
			{Kind: render.KindView, InstanceKey: "pane:right", FocusVisibleStyle: "focus"},
		},
	}
	p.PropagateStatus(root)

	if root.Children[0].NodeStatus&render.StatusFocusVisible == 0 {
		t.Error("expected focus-visible on focused pane")
	}
	if root.Children[1].NodeStatus&render.StatusFocusVisible != 0 {
		t.Error("did not expect focus-visible on unfocused pane")
	}
}

func TestPropagateStatus_SetsPressedByHitRegionInstanceKey(t *testing.T) {
	p := NewEventPipeline()
	rec := newRecorder("screen")
	p.UpdateTree([]HitResult{{
		Target: rec,
		Region: layout.HitRegion{
			Rect:        flex.Rect{X: 0, Y: 0, Width: 100, Height: 40},
			Action:      "sample:increment",
			InstanceKey: "button:primary",
		},
	}})

	p.Process([]Event{{
		Type: EventClick,
		Data: PointerEventData{X: 10, Y: 10, Button: 1, Source: "test"},
	}}, rec)

	root := &render.RenderNode{
		Kind: render.KindView,
		Children: []render.RenderNode{
			{Kind: render.KindText, InstanceKey: "button:primary", Text: "hit"},
			{Kind: render.KindText, InstanceKey: "button:secondary", Text: "miss"},
		},
	}
	p.PropagateStatus(root)

	if root.Children[0].NodeStatus&render.StatusPressed == 0 {
		t.Error("expected pressed status on matching instance key")
	}
	if root.Children[1].NodeStatus&render.StatusPressed != 0 {
		t.Error("did not expect pressed status on non-matching instance key")
	}
}

func TestPointerReleaseClearsPressedAndMarksDirty(t *testing.T) {
	p := NewEventPipeline()
	rec := newRecorder("screen")
	p.UpdateTree([]HitResult{{
		Target: rec,
		Region: layout.HitRegion{
			Rect:        flex.Rect{X: 0, Y: 0, Width: 100, Height: 40},
			Action:      "sample:increment",
			InstanceKey: "button:primary",
		},
	}})

	p.Process([]Event{{
		Type: EventPointer,
		Data: PointerEventData{X: 10, Y: 10, Source: "test"},
	}}, rec)
	p.Process([]Event{{
		Type: EventClick,
		Data: PointerEventData{X: 10, Y: 10, Button: 1, Buttons: 1, Source: "test"},
	}}, rec)

	pressedRoot := &render.RenderNode{
		Kind: render.KindView,
		Children: []render.RenderNode{
			{Kind: render.KindText, InstanceKey: "button:primary", Text: "hit"},
		},
	}
	p.PropagateStatus(pressedRoot)
	if pressedRoot.Children[0].NodeStatus&render.StatusPressed == 0 {
		t.Fatal("expected pressed status before release")
	}

	if !p.Process([]Event{{
		Type: EventPointer,
		Data: PointerEventData{X: 10, Y: 10, Buttons: 0, Source: "test"},
	}}, rec) {
		t.Error("release should mark dirty so pressed style can clear")
	}

	releasedRoot := &render.RenderNode{
		Kind: render.KindView,
		Children: []render.RenderNode{
			{Kind: render.KindText, InstanceKey: "button:primary", Text: "hit"},
		},
	}
	p.PropagateStatus(releasedRoot)
	if releasedRoot.Children[0].NodeStatus&render.StatusPressed != 0 {
		t.Error("did not expect pressed status after release")
	}
}

// -------------------------------------------------------------------------
// PropagateFocus tests
// -------------------------------------------------------------------------

// mockInputBinding implements InputBinding for PropagateFocus tests without
// importing the input package (avoids import cycle).
type mockInputBinding struct {
	applied bool
}

func (m *mockInputBinding) ApplyEvent(Event) bool               { m.applied = true; return true }
func (m *mockInputBinding) Changed() bool                       { return m.applied }
func (m *mockInputBinding) ResetChanged()                       { m.applied = false }
func (m *mockInputBinding) PlaceCursor(int)                     {}
func (m *mockInputBinding) SetCursorAndSelection(int, int, int) {}

// focusBindingStub implements Target and exposes an InputBinding() any method
// so PropagateFocus can extract the binding for matching.
type focusBindingStub struct {
	binding *mockInputBinding
}

func (f *focusBindingStub) HandleEvent(Event)    {}
func (f *focusBindingStub) NodeIdentity() string { return "" }
func (f *focusBindingStub) InputBinding() any    { return f.binding }

// focusNoBindingStub implements Target but does not expose Binding().
type focusNoBindingStub struct{}

func (f *focusNoBindingStub) HandleEvent(Event)    {}
func (f *focusNoBindingStub) NodeIdentity() string { return "" }

func TestPropagateFocus_SetsHasFocus(t *testing.T) {
	pipeline := NewEventPipeline()

	b := &mockInputBinding{}
	stub := &focusBindingStub{binding: b}
	pipeline.fm.Focus(stub)

	root := &render.RenderNode{
		Kind: render.KindView,
		Children: []render.RenderNode{
			{
				Kind:         kindInputField,
				InputProps:   &struct{}{},
				InputBinding: b,
			},
			{
				Kind: render.KindText,
				Text: "label",
			},
		},
	}

	pipeline.PropagateFocus(root)

	if root.Children[0].NodeStatus&render.StatusFocused == 0 {
		t.Error("expected Focused=true on matching input node")
	}
	if root.Children[1].NodeStatus&render.StatusFocused != 0 {
		t.Error("expected Focused=false on non-input sibling")
	}
}

func TestPropagateFocus_NoFocusedTarget(t *testing.T) {
	pipeline := NewEventPipeline()

	b := &mockInputBinding{}

	root := &render.RenderNode{
		Kind: render.KindView,
		Children: []render.RenderNode{
			{
				Kind:         kindInputField,
				InputProps:   &struct{}{},
				InputBinding: b,
				NodeStatus:   render.StatusFocused, // pre-set
			},
		},
	}

	// No focused target → no NodeStatus changes (early return).
	pipeline.PropagateFocus(root)

	// NodeStatus should remain set because the function bails early
	// when focused is nil without walking the tree.
	if root.Children[0].NodeStatus&render.StatusFocused == 0 {
		t.Error("expected Focused unchanged when no target is focused (early return)")
	}
}

func TestPropagateFocus_NoBindingOnTarget(t *testing.T) {
	pipeline := NewEventPipeline()
	pipeline.fm.Focus(&focusNoBindingStub{})

	b := &mockInputBinding{}

	root := &render.RenderNode{
		Kind: render.KindView,
		Children: []render.RenderNode{
			{
				Kind:         kindInputField,
				InputProps:   &struct{}{},
				InputBinding: b,
				NodeStatus:   render.StatusFocused, // pre-set
			},
		},
	}

	pipeline.PropagateFocus(root)

	// Since the target doesn't implement Binding() any, the walk is skipped.
	// NodeStatus should remain unchanged.
	if root.Children[0].NodeStatus&render.StatusFocused == 0 {
		t.Error("expected Focused unchanged when focused target has no Binding() method")
	}
}

func TestPropagateFocus_NilRoot(t *testing.T) {
	pipeline := NewEventPipeline()
	// Must not panic.
	pipeline.PropagateFocus(nil)
}

// -------------------------------------------------------------------------
// HasFocusedInput tests (TASK-BROWSE-BLINK)
// -------------------------------------------------------------------------

func TestPipelineHasFocusedInput_FalseWithoutFocus(t *testing.T) {
	t.Parallel()
	p := NewEventPipeline()

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 100, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: &fakeInputBinding{},
	}
	p.UpdateTree([]HitResult{{Target: newRecorder("rec"), Region: region}})
	// No focus set.

	if p.HasFocusedInput() {
		t.Error("HasFocusedInput should be false when no target is focused")
	}
}

func TestPipelineHasFocusedInput_TrueWithFocusedInput(t *testing.T) {
	t.Parallel()
	p := NewEventPipeline()
	rec := newRecorder("input")

	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 100, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: &fakeInputBinding{},
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	p.fm.Focus(rec)

	if !p.HasFocusedInput() {
		t.Error("HasFocusedInput should be true when focused target has InputBinding")
	}
}

func TestPipelineHasFocusedInput_FalseWithFocusedNonInput(t *testing.T) {
	t.Parallel()
	p := NewEventPipeline()
	rec := newRecorder("btn")

	region := layout.HitRegion{
		Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 40},
		Action: "btn",
		Z:      1,
		// No InputBinding.
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})
	p.fm.Focus(rec)

	if p.HasFocusedInput() {
		t.Error("HasFocusedInput should be false when focused target has no InputBinding")
	}
}

func TestPipelineHasFocusedInput_FalseWhenTargetNotInRegions(t *testing.T) {
	t.Parallel()
	p := NewEventPipeline()
	rec := newRecorder("orphan")

	// Focus a target that doesn't appear in the regions.
	p.fm.Focus(rec)
	p.UpdateTree(nil)

	if p.HasFocusedInput() {
		t.Error("HasFocusedInput should be false when focused target not in regions")
	}
}
