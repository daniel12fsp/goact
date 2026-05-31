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

// fakeInputBinding implements core.InputBinding for testing.
type fakeInputBinding struct {
	applied bool
	changed bool
}

func (f *fakeInputBinding) ApplyEvent(Event) bool {
	f.applied = true
	f.changed = true
	return true
}

func (f *fakeInputBinding) Changed() bool     { return f.changed }
func (f *fakeInputBinding) ResetChanged()     { f.changed = false }