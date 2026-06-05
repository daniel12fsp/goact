// Package toolkit_ui_test exercises the full input pipeline end-to-end:
// driver → event pipeline → input binding → rendered state.
package toolkit_ui_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/input"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/testkit"
	"toolkit/ui"
)

// ──────────────────────────────────────────────
// Test helpers
// ──────────────────────────────────────────────

// testRecorder records all events received for test assertions.
type testRecorder struct {
	name   string
	events []core.Event
}

func newRecorder(name string) *testRecorder {
	return &testRecorder{name: name}
}

func (tr *testRecorder) HandleEvent(evt core.Event) {
	tr.events = append(tr.events, evt)
}

func (tr *testRecorder) NodeIdentity() string { return tr.name }

// clipboardPipelineBinding wraps input.Binding to also satisfy the
// clipboardAwareBinding interface (HasSelection, SelectedText, etc.).
type clipboardPipelineBinding struct {
	*input.Binding
	selStart *int
	selEnd   *int
}

func (cb *clipboardPipelineBinding) HasSelection() bool {
	return cb.State.HasSelection()
}

func (cb *clipboardPipelineBinding) SelectedText() string {
	return cb.State.SelectedText()
}

func (cb *clipboardPipelineBinding) Text() string {
	return cb.State.Text()
}

func (cb *clipboardPipelineBinding) Cursor() int {
	return cb.State.Cursor()
}

func (cb *clipboardPipelineBinding) SetText(t string) {
	cb.State.SetText(t)
}

func (cb *clipboardPipelineBinding) SetCursor(pos int) {
	cb.State.SetCursor(pos)
}

func (cb *clipboardPipelineBinding) ClearSelection() {
	cb.State.ClearSelection()
}

func (cb *clipboardPipelineBinding) SelectionRange() (int, int) {
	if cb.selStart == nil || cb.selEnd == nil {
		return -1, -1
	}
	start := *cb.selStart
	end := *cb.selEnd
	if start > end {
		start, end = end, start
	}
	runeLen := len([]rune(cb.State.Text()))
	if start < 0 {
		start = 0
	}
	if end > runeLen {
		end = runeLen
	}
	if start >= end {
		return -1, -1
	}
	return start, end
}

// injectAndProcess sends the events accumulated in the harness driver
// through the event pipeline and returns handled.
func injectAndProcess(h *testkit.Harness, p *core.EventPipeline, app core.Target) bool {
	events, err := h.Driver.Poll()
	if err != nil {
		panic("injectAndProcess: Poll error: " + err.Error())
	}
	return p.Process(events, app)
}

// makeInputBinding creates an input.Binding with backing state pointers.
func makeInputBinding() (*input.Binding, *string, *int, *int, *int) {
	text := ""
	cursor := 0
	selStart := 0
	selEnd := 0
	state := input.NewState(&text, &cursor, &selStart, &selEnd)
	b := input.NewBinding(input.Props{}, state)
	return b, &text, &cursor, &selStart, &selEnd
}

// makeClipboardBinding creates a clipboardPipelineBinding.
func makeClipboardBinding() (*clipboardPipelineBinding, *string, *int, *int, *int) {
	text := ""
	cursor := 0
	selStart := 0
	selEnd := 0
	state := input.NewState(&text, &cursor, &selStart, &selEnd)
	b := input.NewBinding(input.Props{}, state)
	return &clipboardPipelineBinding{
		Binding:  b,
		selStart: &selStart,
		selEnd:   &selEnd,
	}, &text, &cursor, &selStart, &selEnd
}

// ──────────────────────────────────────────────
// Test 1: Type text
// ──────────────────────────────────────────────

func TestInputIntegration_TypeText(t *testing.T) {
	h := testkit.NewHarness(800, 600)
	p := core.NewEventPipeline()

	binding, text, cursor, _, _ := makeInputBinding()
	rec := newRecorder("input")

	p.UpdateTree([]core.HitResult{{
		Target: rec,
		Region: layout.HitRegion{
			Rect:         flex.Rect{X: 10, Y: 10, Width: 200, Height: 30},
			Action:       "input",
			Z:            1,
			InputBinding: binding,
			TabIndex:     0,
		},
	}})

	// Focus the field via click, then type 'H' and 'i'.
	seq := testkit.NewInputSequence().
		Move(110, 25).
		Click(1).
		Key('H', 0).
		Key('i', 0)
	if err := seq.Run(h); err != nil {
		t.Fatal(err)
	}

	injectAndProcess(h, p, rec)

	if *text != "Hi" {
		t.Errorf("text = %q, want %q", *text, "Hi")
	}
	if *cursor != 2 {
		t.Errorf("cursor = %d, want 2", *cursor)
	}
}

// ──────────────────────────────────────────────
// Test 2: Selection with Shift+Arrow
// ──────────────────────────────────────────────

func TestInputIntegration_SelectionShiftArrow(t *testing.T) {
	h := testkit.NewHarness(800, 600)
	p := core.NewEventPipeline()

	binding, text, cursor, selStart, selEnd := makeInputBinding()
	rec := newRecorder("input")

	p.UpdateTree([]core.HitResult{{
		Target: rec,
		Region: layout.HitRegion{
			Rect:         flex.Rect{X: 10, Y: 10, Width: 200, Height: 30},
			Action:       "input",
			Z:            1,
			InputBinding: binding,
			TabIndex:     0,
		},
	}})

	// Click to focus, type "Hello", then Shift+ArrowLeft twice.
	seq := testkit.NewInputSequence().
		Move(110, 25).
		Click(1).
		Key('H', 0).
		Key('e', 0).
		Key('l', 0).
		Key('l', 0).
		Key('o', 0).
		KeyDown("ShiftLeft", 0).
		KeyDown("ArrowLeft", 0).
		KeyDown("ArrowLeft", 0).
		KeyUp("ShiftLeft", 0)
	if err := seq.Run(h); err != nil {
		t.Fatal(err)
	}

	injectAndProcess(h, p, rec)

	// After "Hello": cursor=5
	// Shift+Left first anchors at 5 and selects (4,5).
	// Shift+Left second keeps anchor 5 and extends to (3,5).
	if *text != "Hello" {
		t.Errorf("text = %q, want %q", *text, "Hello")
	}
	if *cursor != 3 {
		t.Errorf("cursor = %d, want 3", *cursor)
	}
	if *selStart != 3 || *selEnd != 5 {
		t.Errorf("selection = (%d,%d), want (3,5)", *selStart, *selEnd)
	}
}

// ──────────────────────────────────────────────
// Regression: Arrow keys move caret and schedule redraw
// ──────────────────────────────────────────────

func TestInputIntegration_ArrowKeysMarkDirty(t *testing.T) {
	p := core.NewEventPipeline()

	binding, text, cursor, selStart, selEnd := makeInputBinding()
	*text = "abc"
	*cursor = 2
	*selStart = 2
	*selEnd = 2
	rec := newRecorder("input")

	dirty := false
	p.SetDirtyCallback(func() { dirty = true })
	p.UpdateTree([]core.HitResult{{
		Target: rec,
		Region: layout.HitRegion{
			Rect:         flex.Rect{X: 10, Y: 10, Width: 200, Height: 30},
			Action:       "input",
			Z:            1,
			InputBinding: binding,
			TabIndex:     0,
		},
	}})
	p.FocusManager().Focus(rec)

	handled := p.Process([]core.Event{{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "ArrowLeft", Source: "test"},
	}}, rec)
	if !handled {
		t.Fatal("ArrowLeft cursor movement was not handled/dirty")
	}
	if !dirty {
		t.Fatal("ArrowLeft cursor movement did not invoke dirty callback")
	}
	if *cursor != 1 {
		t.Fatalf("cursor after ArrowLeft = %d, want 1", *cursor)
	}
	assertNoChangeEvent(t, rec.events)

	dirty = false
	rec.events = nil
	handled = p.Process([]core.Event{{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "ArrowRight", Source: "test"},
	}}, rec)
	if !handled {
		t.Fatal("ArrowRight cursor movement was not handled/dirty")
	}
	if !dirty {
		t.Fatal("ArrowRight cursor movement did not invoke dirty callback")
	}
	if *cursor != 2 {
		t.Fatalf("cursor after ArrowRight = %d, want 2", *cursor)
	}
	assertNoChangeEvent(t, rec.events)

	dirty = false
	rec.events = nil
	*cursor = 0
	handled = p.Process([]core.Event{{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "ArrowLeft", Source: "test"},
	}}, rec)
	if handled {
		t.Fatal("ArrowLeft at start should not be handled/dirty")
	}
	if dirty {
		t.Fatal("ArrowLeft at start should not invoke dirty callback")
	}
	if *cursor != 0 {
		t.Fatalf("cursor after ArrowLeft at start = %d, want 0", *cursor)
	}
	assertNoChangeEvent(t, rec.events)
}

func assertNoChangeEvent(t *testing.T, events []core.Event) {
	t.Helper()
	for _, evt := range events {
		if evt.Type == core.EventChange {
			t.Fatalf("unexpected EventChange for cursor-only movement: %+v", evt)
		}
	}
}

func TestCaretMovementResetsBlinkVisible(t *testing.T) {
	clk := testkit.NewClock()
	rt := core.NewRuntime(clk, 0)
	clk.Advance(530 * time.Millisecond)
	rt.EndFrame()
	if rt.CursorBlinkVisible() {
		t.Fatal("expected blink hidden before caret movement")
	}

	p := core.NewEventPipeline()
	p.SetInputActivityCallback(func() { rt.ResetCursorBlink() })

	binding, text, cursor, selStart, selEnd := makeInputBinding()
	*text = "abc"
	*cursor = 2
	*selStart = 2
	*selEnd = 2
	rec := newRecorder("input")

	p.UpdateTree([]core.HitResult{{
		Target: rec,
		Region: layout.HitRegion{
			Rect:         flex.Rect{X: 10, Y: 10, Width: 200, Height: 30},
			Action:       "input",
			Z:            1,
			InputBinding: binding,
			TabIndex:     0,
		},
	}})
	p.FocusManager().Focus(rec)

	handled := p.Process([]core.Event{{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "ArrowLeft", Source: "test"},
	}}, rec)
	if !handled {
		t.Fatal("ArrowLeft cursor movement was not handled")
	}
	if *cursor != 1 {
		t.Fatalf("cursor after ArrowLeft = %d, want 1", *cursor)
	}
	if !rt.CursorBlinkVisible() {
		t.Fatal("caret movement did not reset hidden blink to visible")
	}
	assertNoChangeEvent(t, rec.events)
}

// ──────────────────────────────────────────────
// Test 3: Ctrl+A select all
// ──────────────────────────────────────────────

func TestInputIntegration_CtrlASelectAll(t *testing.T) {
	h := testkit.NewHarness(800, 600)
	p := core.NewEventPipeline()

	binding, text, cursor, selStart, selEnd := makeInputBinding()
	rec := newRecorder("input")

	p.UpdateTree([]core.HitResult{{
		Target: rec,
		Region: layout.HitRegion{
			Rect:         flex.Rect{X: 10, Y: 10, Width: 200, Height: 30},
			Action:       "input",
			Z:            1,
			InputBinding: binding,
			TabIndex:     0,
		},
	}})

	// Type "Test", then Ctrl+A.
	seq := testkit.NewInputSequence().
		Move(110, 25).
		Click(1).
		Key('T', 0).
		Key('e', 0).
		Key('s', 0).
		Key('t', 0).
		KeyDown("ControlLeft", 0).
		Key('a', 0). // Ctrl+A
		KeyUp("ControlLeft", 0)
	if err := seq.Run(h); err != nil {
		t.Fatal(err)
	}

	injectAndProcess(h, p, rec)

	if *text != "Test" {
		t.Errorf("text = %q, want %q", *text, "Test")
	}
	// Ctrl+A selects all: selStart=0, selEnd=4
	if *selStart != 0 || *selEnd != 4 {
		t.Errorf("selection after Ctrl+A = (%d,%d), want (0,4)", *selStart, *selEnd)
	}
	if *cursor != 4 {
		t.Errorf("cursor after Ctrl+A = %d, want 4", *cursor)
	}
}

// ──────────────────────────────────────────────
// Test 4: Copy/paste
// ──────────────────────────────────────────────

func TestInputIntegration_CopyPaste(t *testing.T) {
	h := testkit.NewHarness(800, 600)
	p := core.NewEventPipeline()

	binding, text, cursor, _, _ := makeClipboardBinding()
	rec := newRecorder("input")

	p.UpdateTree([]core.HitResult{{
		Target: rec,
		Region: layout.HitRegion{
			Rect:         flex.Rect{X: 10, Y: 10, Width: 200, Height: 30},
			Action:       "input",
			Z:            1,
			InputBinding: binding,
			TabIndex:     0,
		},
	}})

	// Set clipboard on pipeline so Ctrl+C/V/X can write/read.
	p.SetClipboard(h.Driver.Clipboard())

	// Flow:
	// 1. Type "ab" (2 chars, cursor=2)
	// 2. Ctrl+A (select all) — selection (0,2)
	// 3. Ctrl+C (copy) — clipboard gets "ab"
	// 4. ArrowLeft — cursor 2→1, clears selection (1,1)
	// 5. Ctrl+V (paste) — inserts "ab" at position 1
	// Result: runes[:1] + "ab" + runes[1:] = "a" + "ab" + "b" = "aabb"
	seq := testkit.NewInputSequence().
		Move(110, 25).
		Click(1).
		Key('a', 0).
		Key('b', 0).
		KeyDown("ControlLeft", 0).
		Key('a', 0). // Ctrl+A: select all
		Key('c', 0). // Ctrl+C: copy
		KeyUp("ControlLeft", 0).
		KeyDown("ArrowLeft", 0). // clear selection, cursor 2→1
		KeyDown("ControlLeft", 0).
		Key('v', 0). // Ctrl+V: paste at cursor
		KeyUp("ControlLeft", 0)
	if err := seq.Run(h); err != nil {
		t.Fatal(err)
	}

	injectAndProcess(h, p, rec)

	if *text != "aabb" {
		t.Errorf("text = %q, want %q", *text, "aabb")
	}
	clipData := h.Driver.ClipData()
	if clipData != "ab" {
		t.Errorf("clipboard = %q, want %q", clipData, "ab")
	}
	if *cursor != 3 {
		t.Errorf("cursor after paste = %d, want 3", *cursor)
	}
}

// ──────────────────────────────────────────────
// Test 5: Tab navigation
// ──────────────────────────────────────────────

func TestInputIntegration_TabNavigation(t *testing.T) {
	h := testkit.NewHarness(800, 600)
	p := core.NewEventPipeline()

	textA, cursorA := "", 0
	textB, cursorB := "", 0
	selA, selB := 0, 0

	stateA := input.NewState(&textA, &cursorA, &selA, &selA)
	stateB := input.NewState(&textB, &cursorB, &selB, &selB)
	bindingA := input.NewBinding(input.Props{}, stateA)
	bindingB := input.NewBinding(input.Props{}, stateB)

	recA := newRecorder("field-a")
	recB := newRecorder("field-b")

	p.UpdateTree([]core.HitResult{
		{
			Target: recA,
			Region: layout.HitRegion{
				Rect:         flex.Rect{X: 10, Y: 10, Width: 100, Height: 30},
				Action:       "field-a",
				Z:            1,
				InputBinding: bindingA,
				TabIndex:     0,
			},
		},
		{
			Target: recB,
			Region: layout.HitRegion{
				Rect:         flex.Rect{X: 10, Y: 50, Width: 100, Height: 30},
				Action:       "field-b",
				Z:            1,
				InputBinding: bindingB,
				TabIndex:     1,
			},
		},
	})

	// Focus field A by clicking.
	seq := testkit.NewInputSequence().
		Move(60, 25).
		Click(1)
	if err := seq.Run(h); err != nil {
		t.Fatal(err)
	}

	injectAndProcess(h, p, recA)

	if p.FocusManager().Focused() != recA {
		t.Fatal("expected focus on field A after click")
	}

	// Now press Tab to move to field B.
	seq2 := testkit.NewInputSequence().
		KeyDown("Tab", 0).
		KeyUp("Tab", 0)
	if err := seq2.Run(h); err != nil {
		t.Fatal(err)
	}

	injectAndProcess(h, p, recB)

	if p.FocusManager().Focused() != recB {
		t.Errorf("after Tab: focused = %v, want recB", p.FocusManager().Focused())
	}
}

// ──────────────────────────────────────────────
// Test 6: Shortcut dispatch
// ──────────────────────────────────────────────

func TestInputIntegration_ShortcutDispatch(t *testing.T) {
	h := testkit.NewHarness(800, 600)
	p := core.NewEventPipeline()

	text := ""
	cursor := 0
	selStart := 0
	selEnd := 0
	state := input.NewState(&text, &cursor, &selStart, &selEnd)
	binding := input.NewBinding(input.Props{}, state)

	parent := newRecorder("parent")
	child := newRecorder("child")

	p.Dispatcher().SetParent(child, parent)
	p.UpdateTree([]core.HitResult{{
		Target: parent,
		Region: layout.HitRegion{
			Rect:         flex.Rect{X: 0, Y: 0, Width: 400, Height: 200},
			Action:       "parent",
			Z:            1,
			InputBinding: binding,
			EventActions: map[string]render.ActionID{"shortcut:s:2": "app:save"},
		},
	}})
	p.FocusManager().Focus(child)

	// Press Ctrl key, then 's' with modifier state from Ctrl.
	seq := testkit.NewInputSequence().
		KeyDown("ControlLeft", 0).
		KeyDown("s", 0).
		KeyUp("s", 0).
		KeyUp("ControlLeft", 0)
	if err := seq.Run(h); err != nil {
		t.Fatal(err)
	}

	injectAndProcess(h, p, child)

	// The parent should have received EventClick with "app:save" action.
	found := false
	for _, e := range parent.events {
		if e.Type == core.EventClick {
			if s, ok := e.Data.(string); ok && s == "app:save" {
				found = true
				break
			}
		}
	}
	if !found {
		t.Error("parent did not receive EventClick with 'app:save' from shortcut")
	}
}

// ──────────────────────────────────────────────
// Test 7: Validation error
// ──────────────────────────────────────────────

func TestInputIntegration_ValidationError(t *testing.T) {
	h := testkit.NewHarness(800, 600)
	p := core.NewEventPipeline()

	text := ""
	cursor := 0
	selStart := 0
	selEnd := 0
	state := input.NewState(&text, &cursor, &selStart, &selEnd)
	binding := input.NewBinding(input.Props{
		Validate: func(txt string) error {
			if len([]rune(txt)) < 3 {
				return errTooShort
			}
			return nil
		},
	}, state)
	rec := newRecorder("input")

	p.UpdateTree([]core.HitResult{{
		Target: rec,
		Region: layout.HitRegion{
			Rect:         flex.Rect{X: 10, Y: 10, Width: 200, Height: 30},
			Action:       "input",
			Z:            1,
			InputBinding: binding,
			TabIndex:     0,
		},
	}})

	// Focus and type single character "a" — should trigger validation error.
	seq := testkit.NewInputSequence().
		Move(110, 25).
		Click(1).
		Key('a', 0)
	if err := seq.Run(h); err != nil {
		t.Fatal(err)
	}

	injectAndProcess(h, p, rec)

	if text != "a" {
		t.Errorf("text = %q, want %q", text, "a")
	}
	if binding.ValidationError() == nil {
		t.Error("ValidationError() = nil, want error for short text")
	}

	// Type more characters to pass validation.
	seq2 := testkit.NewInputSequence().
		Key('b', 0).
		Key('c', 0)
	if err := seq2.Run(h); err != nil {
		t.Fatal(err)
	}

	injectAndProcess(h, p, rec)

	if text != "abc" {
		t.Errorf("text = %q, want %q", text, "abc")
	}
	if err := binding.ValidationError(); err != nil {
		t.Errorf("ValidationError() = %v, want nil after valid input", err)
	}
}

var errTooShort = errors.New("too short")

// ──────────────────────────────────────────────
// Test 8: Disabled field
// ──────────────────────────────────────────────

func TestInputIntegration_DisabledField(t *testing.T) {
	h := testkit.NewHarness(800, 600)
	p := core.NewEventPipeline()

	text := ""
	cursor := 0
	selStart := 0
	selEnd := 0
	state := input.NewState(&text, &cursor, &selStart, &selEnd)
	binding := input.NewBinding(input.Props{Disabled: true}, state)
	rec := newRecorder("input")

	p.UpdateTree([]core.HitResult{{
		Target: rec,
		Region: layout.HitRegion{
			Rect:         flex.Rect{X: 10, Y: 10, Width: 200, Height: 30},
			Action:       "input",
			Z:            1,
			InputBinding: binding,
			TabIndex:     0,
		},
	}})
	p.SetDisabledTarget(rec, true)

	// Try to click on disabled field.
	seq := testkit.NewInputSequence().
		Move(110, 25).
		Click(1)
	if err := seq.Run(h); err != nil {
		t.Fatal(err)
	}

	injectAndProcess(h, p, rec)

	// Focus should NOT be set on disabled field.
	if p.FocusManager().Focused() != nil {
		t.Error("disabled field should not receive focus")
	}
}

// ──────────────────────────────────────────────
// Test 9: Hover cursor
// ──────────────────────────────────────────────

func TestInputIntegration_HoverCursorChange(t *testing.T) {
	h := testkit.NewHarness(800, 600)
	p := core.NewEventPipeline()

	binding, _, _, _, _ := makeInputBinding()
	rec := newRecorder("input")

	p.UpdateTree([]core.HitResult{{
		Target: rec,
		Region: layout.HitRegion{
			Rect:         flex.Rect{X: 10, Y: 10, Width: 200, Height: 30},
			Action:       "input",
			Z:            1,
			InputBinding: binding,
			TabIndex:     0,
		},
	}})
	p.SetDriver(h.Driver)

	// Move pointer over the input field.
	seq := testkit.NewInputSequence().
		Move(110, 25)
	if err := seq.Run(h); err != nil {
		t.Fatal(err)
	}

	injectAndProcess(h, p, rec)

	// Verify EventPointerEnter was dispatched.
	foundEnter := false
	for _, e := range rec.events {
		if e.Type == core.EventPointerEnter {
			foundEnter = true
			break
		}
	}
	if !foundEnter {
		t.Error("no EventPointerEnter dispatched on hover")
	}

	// Move pointer away.
	rec.events = nil
	seq2 := testkit.NewInputSequence().
		Move(500, 500)
	if err := seq2.Run(h); err != nil {
		t.Fatal(err)
	}

	injectAndProcess(h, p, rec)

	// Verify EventPointerLeave was dispatched.
	foundLeave := false
	for _, e := range rec.events {
		if e.Type == core.EventPointerLeave {
			foundLeave = true
			break
		}
	}
	if !foundLeave {
		t.Error("no EventPointerLeave dispatched on hover leave")
	}
}

// ──────────────────────────────────────────────
// Test 10: Drag selection
// ──────────────────────────────────────────────

func TestInputIntegration_DragSelection(t *testing.T) {
	h := testkit.NewHarness(800, 600)
	p := core.NewEventPipeline()

	binding, _, _, _, _ := makeInputBinding()
	rec := newRecorder("drag-target")

	p.UpdateTree([]core.HitResult{{
		Target: rec,
		Region: layout.HitRegion{
			Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 50},
			Action:       "drag",
			Z:            1,
			InputBinding: binding,
		},
	}})

	// Manual drag injection: the InputSequence.Drag builder uses
	// InjectPointerMove (button=0) which the pipeline treats as
	// release. Inject proper events instead.
	// Click at (10,25) to start drag.
	h.Driver.InjectPointer(10, 25, 1)
	// Move to (150,25) with button 1 held — triggers EventDrag.
	h.Driver.QueueEvent(core.Event{
		Type: core.EventPointer,
		Data: core.PointerEventData{X: 150, Y: 25, Buttons: 1},
	})
	// Release.
	h.Driver.QueueEvent(core.Event{
		Type: core.EventPointer,
		Data: core.PointerEventData{X: 150, Y: 25, Buttons: 0},
	})

	injectAndProcess(h, p, rec)

	// Drag dispatches EventDrag events via pointer moves.
	dragCount := 0
	for _, e := range rec.events {
		if e.Type == core.EventDrag {
			dragCount++
		}
	}
	if dragCount < 1 {
		t.Error("expected at least 1 EventDrag event")
	}

	// After release, no panic / clean state.
}

// ──────────────────────────────────────────────
// Test 11: Scroll routing
// ──────────────────────────────────────────────

func TestInputIntegration_ScrollRouting(t *testing.T) {
	h := testkit.NewHarness(800, 600)
	p := core.NewEventPipeline()

	binding, _, _, _, _ := makeInputBinding()
	rec := newRecorder("scroll-target")

	p.UpdateTree([]core.HitResult{{
		Target: rec,
		Region: layout.HitRegion{
			Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 200},
			Action:       "container",
			Z:            1,
			ScrollAxis:   int(layout.ScrollVertical),
			InputBinding: binding,
		},
	}})

	// Inject a scroll event at (50, 50) with button 4 (scroll up).
	// The pipeline's handleScroll converts button 4 to dy=1.
	h.Driver.QueueEvent(core.Event{
		Type: core.EventScroll,
		Data: core.PointerEventData{X: 50, Y: 50, Button: 4},
	})

	injectAndProcess(h, p, rec)

	// The scrollable target should have received EventScroll.
	foundScroll := false
	for _, e := range rec.events {
		if e.Type == core.EventScroll {
			foundScroll = true
			if dd, ok := e.Data.(core.DragEventData); ok {
				if dd.DY != 1 {
					t.Errorf("scroll DY = %f, want 1", dd.DY)
				}
			}
			break
		}
	}
	if !foundScroll {
		t.Error("scrollable target did not receive EventScroll")
	}
}

// ──────────────────────────────────────────────
// Test 12: Right-click context menu
// ──────────────────────────────────────────────

func TestInputIntegration_RightClickContextMenu(t *testing.T) {
	h := testkit.NewHarness(800, 600)
	p := core.NewEventPipeline()

	binding, _, _, _, _ := makeInputBinding()
	rec := newRecorder("context-target")

	p.UpdateTree([]core.HitResult{{
		Target: rec,
		Region: layout.HitRegion{
			Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 50},
			Action:       "ctx-input",
			Z:            1,
			InputBinding: binding,
		},
	}})

	// Right-click at (50, 25).
	seq := testkit.NewInputSequence().
		Move(50, 25).
		RightClick()
	if err := seq.Run(h); err != nil {
		t.Fatal(err)
	}

	injectAndProcess(h, p, rec)

	// The target should have received EventContextMenu.
	foundCtx := false
	for _, e := range rec.events {
		if e.Type == core.EventContextMenu {
			foundCtx = true
			break
		}
	}
	if !foundCtx {
		t.Error("target did not receive EventContextMenu on right-click")
	}
}

// ──────────────────────────────────────────────
// Edge case: Empty field operations
// ──────────────────────────────────────────────

func TestInputIntegration_EmptyField(t *testing.T) {
	h := testkit.NewHarness(800, 600)
	p := core.NewEventPipeline()

	binding, text, cursor, _, _ := makeInputBinding()
	rec := newRecorder("input")

	p.UpdateTree([]core.HitResult{{
		Target: rec,
		Region: layout.HitRegion{
			Rect:         flex.Rect{X: 10, Y: 10, Width: 200, Height: 30},
			Action:       "input",
			Z:            1,
			InputBinding: binding,
			TabIndex:     0,
		},
	}})

	// Arrow keys on empty field should not change anything.
	seq := testkit.NewInputSequence().
		Move(110, 25).
		Click(1).
		KeyDown("ArrowLeft", 0).
		KeyDown("ArrowRight", 0).
		KeyDown("Home", 0).
		KeyDown("End", 0)
	if err := seq.Run(h); err != nil {
		t.Fatal(err)
	}

	injectAndProcess(h, p, rec)

	if *text != "" {
		t.Errorf("text = %q, want empty", *text)
	}
	if *cursor != 0 {
		t.Errorf("cursor = %d, want 0", *cursor)
	}
}

// ──────────────────────────────────────────────
// Edge case: Rapid event sequence
// ──────────────────────────────────────────────

func TestInputIntegration_RapidEvents(t *testing.T) {
	h := testkit.NewHarness(800, 600)
	p := core.NewEventPipeline()

	binding, text, cursor, _, _ := makeInputBinding()
	rec := newRecorder("input")

	p.UpdateTree([]core.HitResult{{
		Target: rec,
		Region: layout.HitRegion{
			Rect:         flex.Rect{X: 10, Y: 10, Width: 200, Height: 30},
			Action:       "input",
			Z:            1,
			InputBinding: binding,
			TabIndex:     0,
		},
	}})

	// Rapid sequence: focus, type chars, backspace, arrows, delete.
	seq := testkit.NewInputSequence().
		Move(110, 25).
		Click(1).
		Key('a', 0).Key('b', 0).Key('c', 0).
		Key('d', 0).Key('e', 0).Key('f', 0).
		KeyDown("Backspace", 0). // delete 'f'
		KeyDown("ArrowLeft", 0). // cursor at 4
		KeyDown("ArrowLeft", 0). // cursor at 3
		KeyDown("Delete", 0).    // delete 'd'
		Wait(50 * time.Millisecond)
	if err := seq.Run(h); err != nil {
		t.Fatal(err)
	}

	injectAndProcess(h, p, rec)

	if *text != "abce" {
		t.Errorf("text = %q, want %q", *text, "abce")
	}
	if *cursor != 3 {
		t.Errorf("cursor = %d, want 3", *cursor)
	}
}

// ──────────────────────────────────────────────
// Edge case: Events with no focused target
// ──────────────────────────────────────────────

func TestInputIntegration_NoFocusedTarget(t *testing.T) {
	h := testkit.NewHarness(800, 600)
	p := core.NewEventPipeline()

	rec := newRecorder("app")

	// No hit regions, no focus. Inject a key event — should be no-op.
	h.Driver.InjectRune('x', 0)
	injectAndProcess(h, p, rec)

	// No crash expected.
	if len(rec.events) != 0 {
		t.Errorf("got %d events, want 0 (no focused target)", len(rec.events))
	}
}

// ──────────────────────────────────────────────
// Edge case: Same TabIndex fields
// ──────────────────────────────────────────────

func TestInputIntegration_SameTabIndex(t *testing.T) {
	h := testkit.NewHarness(800, 600)
	p := core.NewEventPipeline()

	textA, cursorA := "", 0
	textB, cursorB := "", 0
	selA, selB := 0, 0

	stateA := input.NewState(&textA, &cursorA, &selA, &selA)
	stateB := input.NewState(&textB, &cursorB, &selB, &selB)
	bindingA := input.NewBinding(input.Props{}, stateA)
	bindingB := input.NewBinding(input.Props{}, stateB)

	recA := newRecorder("a")
	recB := newRecorder("b")

	p.UpdateTree([]core.HitResult{
		{
			Target: recA,
			Region: layout.HitRegion{
				Rect:         flex.Rect{X: 0, Y: 0, Width: 50, Height: 30},
				Action:       "a",
				Z:            1,
				InputBinding: bindingA,
				TabIndex:     0,
			},
		},
		{
			Target: recB,
			Region: layout.HitRegion{
				Rect:         flex.Rect{X: 50, Y: 0, Width: 50, Height: 30},
				Action:       "b",
				Z:            1,
				InputBinding: bindingB,
				TabIndex:     0,
			},
		},
	})

	p.FocusManager().Focus(recA)

	seq := testkit.NewInputSequence().
		KeyDown("Tab", 0).
		KeyUp("Tab", 0)
	if err := seq.Run(h); err != nil {
		t.Fatal(err)
	}

	injectAndProcess(h, p, recA)

	// Same TabIndex: preserved slice order moves from A to B.
	if p.FocusManager().Focused() != recB {
		t.Errorf("Focused() = %v, want recB (same TabIndex, next in slice)", p.FocusManager().Focused())
	}
}

// ──────────────────────────────────────────────
// Edge case: Multiple pointer moves
// ──────────────────────────────────────────────

func TestInputIntegration_MousePositionTracking(t *testing.T) {
	h := testkit.NewHarness(800, 600)
	p := core.NewEventPipeline()

	rec := newRecorder("target")

	p.UpdateTree([]core.HitResult{{
		Target: rec,
		Region: layout.HitRegion{
			Rect:   flex.Rect{X: 0, Y: 0, Width: 100, Height: 100},
			Action: "area",
			Z:      1,
		},
	}})

	// Move pointer into region, then out.
	seq := testkit.NewInputSequence().
		Move(50, 50).
		Move(200, 200)
	if err := seq.Run(h); err != nil {
		t.Fatal(err)
	}

	injectAndProcess(h, p, rec)

	foundEnter := false
	foundLeave := false
	for _, e := range rec.events {
		switch e.Type {
		case core.EventPointerEnter:
			foundEnter = true
		case core.EventPointerLeave:
			foundLeave = true
		default:
		}
	}
	if !foundEnter {
		t.Error("expected EventPointerEnter")
	}
	if !foundLeave {
		t.Error("expected EventPointerLeave")
	}
}

// ──────────────────────────────────────────────
// Click-to-position & drag-selection (glyph advances)
// ──────────────────────────────────────────────

func TestInputIntegration_ClickToCursorPosition(t *testing.T) {
	h := testkit.NewHarness(800, 600)
	p := core.NewEventPipeline()

	// Pre-fill text so click has actual runes to map to.
	text := "Hello"
	cursor := 0
	selStart := 0
	selEnd := 0
	state := input.NewState(&text, &cursor, &selStart, &selEnd)
	binding := input.NewBinding(input.Props{}, state)
	rec := newRecorder("input")

	// Glyph advances: 8px per rune (bitmap font). 5 chars = 40px wide.
	advances := []int{8, 8, 8, 8, 8}

	p.UpdateTree([]core.HitResult{{
		Target: rec,
		Region: layout.HitRegion{
			Rect:          flex.Rect{X: 10, Y: 10, Width: 200, Height: 30},
			Action:        "input",
			Z:             1,
			InputBinding:  binding,
			TabIndex:      0,
			GlyphAdvances: advances,
		},
	}})

	// Click at field X=10 + 16px offset → midpoint of 3rd rune (at 8*2=16).
	// ClosestRuneOffset should return 2 (the 'l' at [2]).
	seq := testkit.NewInputSequence().
		Move(26, 25). // 10 + 16
		Click(1)
	if err := seq.Run(h); err != nil {
		t.Fatal(err)
	}

	injectAndProcess(h, p, rec)

	if cursor != 2 {
		t.Errorf("cursor = %d, want 2 (click at midpoint of 3rd char)", cursor)
	}
}

func TestInputIntegration_ClickPastEndOfText(t *testing.T) {
	h := testkit.NewHarness(800, 600)
	p := core.NewEventPipeline()

	text := "AB"
	cursor := 0
	selStart := 0
	selEnd := 0
	state := input.NewState(&text, &cursor, &selStart, &selEnd)
	binding := input.NewBinding(input.Props{}, state)
	rec := newRecorder("input")

	advances := []int{8, 8}

	p.UpdateTree([]core.HitResult{{
		Target: rec,
		Region: layout.HitRegion{
			Rect:          flex.Rect{X: 10, Y: 10, Width: 200, Height: 30},
			Action:        "input",
			Z:             1,
			InputBinding:  binding,
			TabIndex:      0,
			GlyphAdvances: advances,
		},
	}})

	// Click at field X=10 + 100px offset → well past 2 chars (16px total).
	// ClosestRuneOffset should return len(runes) = 2.
	seq := testkit.NewInputSequence().
		Move(110, 25). // 10 + 100
		Click(1)
	if err := seq.Run(h); err != nil {
		t.Fatal(err)
	}

	injectAndProcess(h, p, rec)

	if cursor != 2 {
		t.Errorf("cursor = %d, want 2 (click past end of text)", cursor)
	}
}

func TestInputIntegration_DragSelectionPosition(t *testing.T) {
	h := testkit.NewHarness(800, 600)
	p := core.NewEventPipeline()

	text := "Hello"
	cursor := 0
	selStart := 0
	selEnd := 0
	state := input.NewState(&text, &cursor, &selStart, &selEnd)
	binding := input.NewBinding(input.Props{}, state)
	rec := newRecorder("drag-target")

	advances := []int{8, 8, 8, 8, 8}

	p.UpdateTree([]core.HitResult{{
		Target: rec,
		Region: layout.HitRegion{
			Rect:          flex.Rect{X: 10, Y: 10, Width: 200, Height: 30},
			Action:        "input",
			Z:             1,
			InputBinding:  binding,
			TabIndex:      0,
			GlyphAdvances: advances,
		},
	}})

	// Click at x=10 (field origin) → cursor=0, anchor=0.
	h.Driver.InjectPointer(10, 25, 1)
	// Drag to x=10+24 (3 chars in) with button 1 held.
	h.Driver.QueueEvent(core.Event{
		Type: core.EventPointer,
		Data: core.PointerEventData{X: 34, Y: 25, Buttons: 1},
	})
	// Release.
	h.Driver.QueueEvent(core.Event{
		Type: core.EventPointer,
		Data: core.PointerEventData{X: 34, Y: 25, Buttons: 0},
	})

	injectAndProcess(h, p, rec)

	if selStart != 0 || selEnd != 3 {
		t.Errorf("selection = (%d,%d), want (0,3) after drag from 0 to 24px", selStart, selEnd)
	}
}

func TestInputIntegration_ClickAtStartOfText(t *testing.T) {
	h := testkit.NewHarness(800, 600)
	p := core.NewEventPipeline()

	text := "Hello"
	cursor := 5 // cursor at end before click
	selStart := 0
	selEnd := 0
	state := input.NewState(&text, &cursor, &selStart, &selEnd)
	binding := input.NewBinding(input.Props{}, state)
	rec := newRecorder("input")

	advances := []int{8, 8, 8, 8, 8}

	p.UpdateTree([]core.HitResult{{
		Target: rec,
		Region: layout.HitRegion{
			Rect:          flex.Rect{X: 10, Y: 10, Width: 200, Height: 30},
			Action:        "input",
			Z:             1,
			InputBinding:  binding,
			TabIndex:      0,
			GlyphAdvances: advances,
		},
	}})

	// Click at field X=10+2px → slightly into first char, but before midpoint (4px).
	// ClosestRuneOffset should return 0.
	seq := testkit.NewInputSequence().
		Move(12, 25). // 10 + 2
		Click(1)
	if err := seq.Run(h); err != nil {
		t.Fatal(err)
	}

	injectAndProcess(h, p, rec)

	if cursor != 0 {
		t.Errorf("cursor = %d, want 0 (click near start of first char)", cursor)
	}
}

// TestInputIntegration_ShiftArrowRendersSelection verifies the full loop:
// shift+arrow events → state update → render → selection pixels.
func TestInputIntegration_ShiftArrowRendersSelection(t *testing.T) {
	h := testkit.NewHarness(800, 600)
	p := core.NewEventPipeline()

	text := "Hello"
	cursor := 5
	selStart := 0
	selEnd := 0
	state := input.NewState(&text, &cursor, &selStart, &selEnd)
	binding := input.NewBinding(input.Props{}, state)
	rec := newRecorder("input")

	advances := []int{8, 8, 8, 8, 8}

	p.UpdateTree([]core.HitResult{{
		Target: rec,
		Region: layout.HitRegion{
			Rect:          flex.Rect{X: 10, Y: 10, Width: 200, Height: 30},
			Action:        "input",
			Z:             1,
			InputBinding:  binding,
			TabIndex:      0,
			GlyphAdvances: advances,
		},
	}})

	// Click to focus.
	seq := testkit.NewInputSequence().
		Move(50, 25).
		Click(1)
	if err := seq.Run(h); err != nil {
		t.Fatal(err)
	}
	injectAndProcess(h, p, rec)

	// Manually dispatch Shift+ArrowLeft (simulating separate frames).
	// Frame 1: Shift key press — sets modifier, returns false (no position change).
	h.Driver.QueueEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "ShiftLeft", Source: "test"},
	})
	handled := injectAndProcess(h, p, rec)
	// ShiftLeft alone on focused input: no text change, no position change → handled=false.
	_ = handled

	// Frame 2: ArrowLeft with shift held — cursor moves, selection extends.
	h.Driver.QueueEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "ArrowLeft", Source: "test"},
	})
	handled = injectAndProcess(h, p, rec)
	if !handled {
		t.Error("Shift+ArrowLeft should be handled (position changed)")
	}
	if cursor != 4 {
		t.Errorf("cursor = %d, want 4 after Shift+ArrowLeft", cursor)
	}
	if selStart != 4 || selEnd != 5 {
		t.Errorf("selection = (%d,%d), want (4,5) after Shift+ArrowLeft", selStart, selEnd)
	}

	// Frame 3: Another ArrowLeft with shift still held → selection extends further.
	h.Driver.QueueEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "ArrowLeft", Source: "test"},
	})
	handled = injectAndProcess(h, p, rec)
	if !handled {
		t.Error("Second Shift+ArrowLeft should be handled")
	}
	if cursor != 3 {
		t.Errorf("cursor = %d, want 3 after second Shift+ArrowLeft", cursor)
	}
	if selStart != 3 || selEnd != 5 {
		t.Errorf("selection = (%d,%d), want (3,5) after second Shift+ArrowLeft", selStart, selEnd)
	}

	// Verify that the ui.Node carries correct selection values.
	unode := ui.InputField(text, cursor, selStart, selEnd, "")
	tree, _ := ui.Convert(unode, context.Background(), nil)
	node := &tree.Root
	if node.SelectionStart != 3 || node.SelectionEnd != 5 {
		t.Errorf("render node selection = (%d,%d), want (3,5)", node.SelectionStart, node.SelectionEnd)
	}

	// Build draw ops and check InputFieldData carries selection.
	ops := layout.BuildDrawOps([]layout.PositionedNode{{
		Node: *node,
		Rect: flex.Rect{X: 10, Y: 10, Width: 200, Height: 30},
		Z:    1,
	}})

	var found bool
	for _, op := range ops {
		if inp, ok := op.Data.(layout.InputFieldData); ok {
			if inp.SelectionStart != 3 || inp.SelectionEnd != 5 {
				t.Errorf("draw op selection = (%d,%d), want (3,5)", inp.SelectionStart, inp.SelectionEnd)
			}
			found = true
		}
	}
	if !found {
		t.Error("no InputFieldData draw op found")
	}
}
