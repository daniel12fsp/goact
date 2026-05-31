package core

import (
	"testing"

	"toolkit/flex"
	"toolkit/layout"
)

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

func (f *fakeInputBinding) Changed() bool     { return f.changed }
func (f *fakeInputBinding) ResetChanged()     { f.changed = false }

// fakeDriver records SetCursor calls for testing.
type fakeDriver struct {
	lastCursor  CursorShape
	cursorCalls int
}

func (d *fakeDriver) Init(config WindowConfig) (Target, error) { return nil, nil }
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
func (d *fakeDriver) CreateImage(data ImageData) (ImageRef, error) { return nil, nil }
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
	p.Process(events, rec)
	rec.events = nil // clear enter events

	// Second pointer move: outside the region → leave.
	events = []Event{{
		Type: EventPointer,
		Data: PointerEventData{X: 200, Y: 200, Source: "test"},
	}}
	p.Process(events, rec)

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
	p.Process(events, rec)
	rec.events = nil
	drv.cursorCalls = 0

	// Second pointer at same position: no change.
	p.Process(events, rec)

	// No additional events should be dispatched.
	if len(rec.events) != 0 {
		t.Errorf("got %d events, want 0 (same position)", len(rec.events))
	}
	// SetCursor should not be called again (cursor already correct).
	if drv.cursorCalls != 0 {
		t.Errorf("SetCursor calls = %d, want 0 (same position)", drv.cursorCalls)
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