package testkit

import (
	"testing"
	"time"

	"toolkit/core"
)

func TestInputSequenceEmpty(t *testing.T) {
	t.Parallel()
	h := NewHarness(800, 600)
	seq := NewInputSequence()
	if err := seq.Run(h); err != nil {
		t.Fatalf("empty sequence Run: %v", err)
	}
	events := h.Driver.RecordedEvents()
	if len(events) != 0 {
		t.Fatalf("expected 0 events, got %d", len(events))
	}
}

func TestInputSequenceDoubleRunPanics(t *testing.T) {
	t.Parallel()
	h := NewHarness(800, 600)
	seq := NewInputSequence().Move(10, 20).Click(1)

	if err := seq.Run(h); err != nil {
		t.Fatalf("first Run: %v", err)
	}

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on second Run")
		}
	}()
	_ = seq.Run(h) // must panic
}

func TestInputSequenceMoveAndClick(t *testing.T) {
	t.Parallel()
	h := NewHarness(800, 600)
	seq := NewInputSequence().Move(100, 200).Click(1)

	if err := seq.Run(h); err != nil {
		t.Fatalf("Run: %v", err)
	}

	events := h.Driver.RecordedEvents()
	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}

	// Move → EventPointer
	if events[0].Type != core.EventPointer {
		t.Errorf("events[0].Type = %v, want EventPointer", events[0].Type)
	}
	ptr, ok := events[0].Data.(core.PointerEventData)
	if !ok {
		t.Fatalf("events[0].Data type = %T, want PointerEventData", events[0].Data)
	}
	if ptr.X != 100 || ptr.Y != 200 {
		t.Errorf("events[0] position = (%.0f, %.0f), want (100, 200)", ptr.X, ptr.Y)
	}

	// Click → EventClick
	if events[1].Type != core.EventClick {
		t.Errorf("events[1].Type = %v, want EventClick", events[1].Type)
	}
	clk, ok := events[1].Data.(core.PointerEventData)
	if !ok {
		t.Fatalf("events[1].Data type = %T, want PointerEventData", events[1].Data)
	}
	if clk.X != 100 || clk.Y != 200 {
		t.Errorf("events[1] position = (%.0f, %.0f), want (100, 200)", clk.X, clk.Y)
	}
	if clk.Button != 1 {
		t.Errorf("events[1] Button = %d, want 1", clk.Button)
	}
}

func TestInputSequenceRightClick(t *testing.T) {
	t.Parallel()
	h := NewHarness(800, 600)
	seq := NewInputSequence().Move(50, 75).RightClick()

	if err := seq.Run(h); err != nil {
		t.Fatalf("Run: %v", err)
	}

	events := h.Driver.RecordedEvents()
	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}

	if events[1].Type != core.EventClick {
		t.Errorf("events[1].Type = %v, want EventClick", events[1].Type)
	}
	clk, ok := events[1].Data.(core.PointerEventData)
	if !ok {
		t.Fatalf("events[1].Data type = %T, want PointerEventData", events[1].Data)
	}
	if clk.Button != 3 {
		t.Errorf("RightClick button = %d, want 3", clk.Button)
	}
	if clk.X != 50 || clk.Y != 75 {
		t.Errorf("RightClick position = (%.0f, %.0f), want (50, 75)", clk.X, clk.Y)
	}
}

func TestInputSequenceKeyDownUp(t *testing.T) {
	t.Parallel()
	h := NewHarness(800, 600)
	seq := NewInputSequence().
		KeyDown("a", uint16(core.ShiftMask)).
		KeyUp("a", 0)

	if err := seq.Run(h); err != nil {
		t.Fatalf("Run: %v", err)
	}

	events := h.Driver.RecordedEvents()
	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}

	if events[0].Type != core.EventKeyDown {
		t.Errorf("events[0].Type = %v, want EventKeyDown", events[0].Type)
	}
	kd, ok := events[0].Data.(core.KeyEventData)
	if !ok {
		t.Fatalf("events[0].Data = %T", events[0].Data)
	}
	if kd.Key != "a" || kd.Modifiers != uint16(core.ShiftMask) {
		t.Errorf("KeyDown: got Key=%q Mods=%d", kd.Key, kd.Modifiers)
	}

	if events[1].Type != core.EventKeyUp {
		t.Errorf("events[1].Type = %v, want EventKeyUp", events[1].Type)
	}
}

func TestInputSequenceKeyRune(t *testing.T) {
	t.Parallel()
	h := NewHarness(800, 600)
	seq := NewInputSequence().Key('x', 0)

	if err := seq.Run(h); err != nil {
		t.Fatalf("Run: %v", err)
	}

	events := h.Driver.RecordedEvents()
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}

	if events[0].Type != core.EventKeyDown {
		t.Errorf("events[0].Type = %v, want EventKeyDown", events[0].Type)
	}
	kd, ok := events[0].Data.(core.KeyEventData)
	if !ok {
		t.Fatalf("events[0].Data = %T", events[0].Data)
	}
	if kd.Rune != 'x' {
		t.Errorf("Rune = %q, want 'x'", kd.Rune)
	}
}

func TestInputSequenceDrag(t *testing.T) {
	t.Parallel()
	h := NewHarness(800, 600)
	seq := NewInputSequence().Drag(10, 20, 300, 400, 2)

	if err := seq.Run(h); err != nil {
		t.Fatalf("Run: %v", err)
	}

	events := h.Driver.RecordedEvents()
	if len(events) != 3 {
		t.Fatalf("expected 3 events, got %d", len(events))
	}

	// Event 1: pointer press at (10,20) with button 2
	if events[0].Type != core.EventClick {
		t.Errorf("events[0].Type = %v, want EventClick", events[0].Type)
	}
	p1, _ := events[0].Data.(core.PointerEventData)
	if p1.X != 10 || p1.Y != 20 || p1.Button != 2 {
		t.Errorf("press: (%.0f, %.0f) button=%d", p1.X, p1.Y, p1.Button)
	}

	// Event 2: pointer move to (300,400)
	if events[1].Type != core.EventPointer {
		t.Errorf("events[1].Type = %v, want EventPointer", events[1].Type)
	}
	p2, _ := events[1].Data.(core.PointerEventData)
	if p2.X != 300 || p2.Y != 400 {
		t.Errorf("move: (%.0f, %.0f)", p2.X, p2.Y)
	}

	// Event 3: pointer up with button 2 at (300,400)
	if events[2].Type != core.EventPointer {
		t.Errorf("events[2].Type = %v, want EventPointer", events[2].Type)
	}
	p3, _ := events[2].Data.(core.PointerEventData)
	if p3.Button != 2 {
		t.Errorf("release button = %d, want 2", p3.Button)
	}
}

func TestInputSequenceDragSameStartEnd(t *testing.T) {
	t.Parallel()
	h := NewHarness(800, 600)
	seq := NewInputSequence().Drag(50, 50, 50, 50, 1)

	if err := seq.Run(h); err != nil {
		t.Fatalf("Run: %v", err)
	}

	events := h.Driver.RecordedEvents()
	if len(events) != 3 {
		t.Fatalf("expected 3 events for drag with same start/end, got %d", len(events))
	}

	// Still dispatches press → move(0,0) → release
	p1, _ := events[0].Data.(core.PointerEventData)
	p2, _ := events[1].Data.(core.PointerEventData)
	p3, _ := events[2].Data.(core.PointerEventData)

	if p1.X != 50 || p1.Y != 50 || p1.Button != 1 {
		t.Errorf("press: (%.0f, %.0f) button=%d", p1.X, p1.Y, p1.Button)
	}
	if p2.X != 50 || p2.Y != 50 {
		t.Errorf("move: (%.0f, %.0f), want (50, 50)", p2.X, p2.Y)
	}
	if p3.X != 50 || p3.Y != 50 || p3.Button != 1 {
		t.Errorf("release: (%.0f, %.0f) button=%d", p3.X, p3.Y, p3.Button)
	}
}

func TestInputSequenceScroll(t *testing.T) {
	t.Parallel()
	h := NewHarness(800, 600)
	seq := NewInputSequence().Scroll(0, -10)

	if err := seq.Run(h); err != nil {
		t.Fatalf("Run: %v", err)
	}

	events := h.Driver.RecordedEvents()
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}

	if events[0].Type != core.EventScroll {
		t.Errorf("events[0].Type = %v, want EventScroll", events[0].Type)
	}
	scroll, ok := events[0].Data.(core.DragEventData)
	if !ok {
		t.Fatalf("events[0].Data = %T", events[0].Data)
	}
	if scroll.DX != 0 || scroll.DY != -10 {
		t.Errorf("Scroll delta = (%.0f, %.0f), want (0, -10)", scroll.DX, scroll.DY)
	}
}

func TestInputSequenceWait(t *testing.T) {
	t.Parallel()
	h := NewHarness(800, 600)
	start := h.Clock.Now()
	seq := NewInputSequence().Wait(50 * time.Millisecond)

	if err := seq.Run(h); err != nil {
		t.Fatalf("Run: %v", err)
	}

	elapsed := h.Clock.Now().Sub(start)
	if elapsed != 50*time.Millisecond {
		t.Errorf("clock advanced by %v, want 50ms", elapsed)
	}

	// No events should be injected for Wait
	events := h.Driver.RecordedEvents()
	if len(events) != 0 {
		t.Errorf("expected 0 events from Wait, got %d", len(events))
	}
}

func TestInputSequenceWaitZeroDuration(t *testing.T) {
	t.Parallel()
	h := NewHarness(800, 600)
	start := h.Clock.Now()
	seq := NewInputSequence().Wait(0)

	if err := seq.Run(h); err != nil {
		t.Fatalf("Run: %v", err)
	}

	if !h.Clock.Now().Equal(start) {
		t.Errorf("clock should not advance for zero-duration Wait")
	}
}

func TestInputSequenceCompose(t *testing.T) {
	t.Parallel()
	h := NewHarness(800, 600)
	seq := NewInputSequence().Compose("hello", "hello")

	if err := seq.Run(h); err != nil {
		t.Fatalf("Run: %v", err)
	}

	events := h.Driver.RecordedEvents()
	if len(events) != 3 {
		t.Fatalf("expected 3 composition events, got %d", len(events))
	}

	// EventCompositionStart
	if events[0].Type != core.EventCompositionStart {
		t.Errorf("events[0].Type = %v, want EventCompositionStart", events[0].Type)
	}

	// EventCompositionUpdate
	if events[1].Type != core.EventCompositionUpdate {
		t.Errorf("events[1].Type = %v, want EventCompositionUpdate", events[1].Type)
	}
	cu, ok := events[1].Data.(core.CompositionEventData)
	if !ok {
		t.Fatalf("events[1].Data = %T", events[1].Data)
	}
	if cu.ComposingText != "hello" {
		t.Errorf("ComposingText = %q, want %q", cu.ComposingText, "hello")
	}

	// EventCompositionEnd
	if events[2].Type != core.EventCompositionEnd {
		t.Errorf("events[2].Type = %v, want EventCompositionEnd", events[2].Type)
	}
	ce, ok := events[2].Data.(core.CompositionEventData)
	if !ok {
		t.Fatalf("events[2].Data = %T", events[2].Data)
	}
	if ce.CommittedText != "hello" {
		t.Errorf("CommittedText = %q, want %q", ce.CommittedText, "hello")
	}
}

func TestInputSequenceComposeEmpty(t *testing.T) {
	t.Parallel()
	h := NewHarness(800, 600)
	seq := NewInputSequence().Compose("", "")

	if err := seq.Run(h); err != nil {
		t.Fatalf("Run: %v", err)
	}

	events := h.Driver.RecordedEvents()
	if len(events) != 3 {
		t.Fatalf("expected 3 composition events, got %d", len(events))
	}

	// All three events should fire even with empty composing text
	if events[0].Type != core.EventCompositionStart {
		t.Errorf("events[0].Type = %v, want EventCompositionStart", events[0].Type)
	}
	if events[1].Type != core.EventCompositionUpdate {
		t.Errorf("events[1].Type = %v, want EventCompositionUpdate", events[1].Type)
	}
	if events[2].Type != core.EventCompositionEnd {
		t.Errorf("events[2].Type = %v, want EventCompositionEnd", events[2].Type)
	}
}

func TestInputSequenceChaining(t *testing.T) {
	t.Parallel()
	h := NewHarness(800, 600)
	seq := NewInputSequence().
		Move(100, 200).
		Click(1).
		Key('a', 0).
		Drag(100, 200, 300, 200, 1).
		Scroll(0, -10).
		Wait(50 * time.Millisecond)

	if err := seq.Run(h); err != nil {
		t.Fatalf("Run: %v", err)
	}

	events := h.Driver.RecordedEvents()
	// Move(1) + Click(1) + Key(1) + Drag(3) + Scroll(1) = 7 events, Wait = 0 events
	if len(events) != 7 {
		t.Fatalf("expected 7 events, got %d", len(events))
	}

	// Verify clock advanced
	if elapsed := h.Clock.Since(time.Time{}); elapsed != 50*time.Millisecond {
		t.Errorf("clock advanced by %v, want 50ms", elapsed)
	}

	// Full sequence verification
	if events[0].Type != core.EventPointer { // Move
		t.Errorf("events[0] = %v, want EventPointer", events[0].Type)
	}
	if events[1].Type != core.EventClick { // Click
		t.Errorf("events[1] = %v, want EventClick", events[1].Type)
	}
	if events[2].Type != core.EventKeyDown { // Key(rune)
		t.Errorf("events[2] = %v, want EventKeyDown", events[2].Type)
	}
	if events[3].Type != core.EventClick { // Drag press
		t.Errorf("events[3] = %v, want EventClick", events[3].Type)
	}
	if events[4].Type != core.EventPointer { // Drag move
		t.Errorf("events[4] = %v, want EventPointer", events[4].Type)
	}
	if events[5].Type != core.EventPointer { // Drag release
		t.Errorf("events[5] = %v, want EventPointer", events[5].Type)
	}
	if events[6].Type != core.EventScroll { // Scroll
		t.Errorf("events[6] = %v, want EventScroll", events[6].Type)
	}
}

func TestInputSequenceNonPointerOpsDoNotMovePosition(t *testing.T) {
	t.Parallel()
	h := NewHarness(800, 600)
	// Move → Click(1) → Key → Click(2) — second click should use same position
	seq := NewInputSequence().Move(50, 50).Click(1).Key('x', 0).Click(2)

	if err := seq.Run(h); err != nil {
		t.Fatalf("Run: %v", err)
	}

	events := h.Driver.RecordedEvents()
	if len(events) != 4 {
		t.Fatalf("expected 4 events, got %d", len(events))
	}

	clk2, ok := events[3].Data.(core.PointerEventData)
	if !ok {
		t.Fatalf("events[3].Data = %T", events[3].Data)
	}
	if clk2.X != 50 || clk2.Y != 50 {
		t.Errorf("second click at (%.0f, %.0f), want (50, 50)", clk2.X, clk2.Y)
	}
}

func TestInputSequenceKeyboardModifiers(t *testing.T) {
	t.Parallel()
	h := NewHarness(800, 600)
	seq := NewInputSequence().
		KeyDown("ControlLeft", uint16(core.CtrlMask)).
		Key('c', uint16(core.CtrlMask)).
		KeyUp("ControlLeft", uint16(core.CtrlMask))

	if err := seq.Run(h); err != nil {
		t.Fatalf("Run: %v", err)
	}

	events := h.Driver.RecordedEvents()
	if len(events) != 3 {
		t.Fatalf("expected 3 events, got %d", len(events))
	}

	if events[0].Type != core.EventKeyDown {
		t.Errorf("events[0] = %v", events[0].Type)
	}
	kd, _ := events[0].Data.(core.KeyEventData)
	if kd.Key != "ControlLeft" || kd.Modifiers != uint16(core.CtrlMask) {
		t.Errorf("KeyDown: %+v", kd)
	}

	if events[1].Type != core.EventKeyDown {
		t.Errorf("events[1] = %v", events[1].Type)
	}
	kr, _ := events[1].Data.(core.KeyEventData)
	if kr.Rune != 'c' || kr.Modifiers != uint16(core.CtrlMask) {
		t.Errorf("Key: %+v", kr)
	}

	if events[2].Type != core.EventKeyUp {
		t.Errorf("events[2] = %v", events[2].Type)
	}
}
