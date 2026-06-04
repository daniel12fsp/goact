package core

import (
	"testing"

	"toolkit/flex"
	"toolkit/layout"
)

func TestPipelineClickFocusableRegionSetsFocus(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("focusable")
	region := layout.HitRegion{
		Rect:                  flex.Rect{X: 0, Y: 0, Width: 100, Height: 40},
		Focusable:             true,
		FocusVisibleOnPointer: true,
		Z:                     1,
	}
	p.UpdateTree([]HitResult{{Target: rec, Region: region}})

	handled := p.Process([]Event{{
		Type: EventClick,
		Data: PointerEventData{X: 10, Y: 10, Button: 1, Source: "test"},
	}}, rec)

	if !handled {
		t.Fatal("click should be handled")
	}
	if p.FocusManager().Focused() != rec {
		t.Fatalf("focused = %v, want rec", p.FocusManager().Focused())
	}
	if !p.FocusManager().FocusVisible() {
		t.Fatal("pointer focus should be focus-visible when region opts in")
	}
}

func TestPipelineClickAwayClearsFocus(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	rec := newRecorder("focusable")
	p.FocusManager().Focus(rec)

	handled := p.Process([]Event{{
		Type: EventClick,
		Data: PointerEventData{X: 200, Y: 200, Button: 1, Source: "test"},
	}}, rec)

	if !handled {
		t.Fatal("click-away blur should mark handled")
	}
	if p.FocusManager().Focused() != nil {
		t.Fatalf("focused = %v, want nil", p.FocusManager().Focused())
	}
}

func TestPipelineClickNonFocusableRegionBlurs(t *testing.T) {
	t.Parallel()

	p := NewEventPipeline()
	focused := newRecorder("focused")
	other := newRecorder("other")
	p.FocusManager().Focus(focused)
	region := layout.HitRegion{Rect: flex.Rect{X: 0, Y: 0, Width: 100, Height: 40}, Z: 1}
	p.UpdateTree([]HitResult{{Target: other, Region: region}})

	p.Process([]Event{{
		Type: EventClick,
		Data: PointerEventData{X: 10, Y: 10, Button: 1, Source: "test"},
	}}, other)

	if p.FocusManager().Focused() != nil {
		t.Fatalf("focused = %v, want nil", p.FocusManager().Focused())
	}
}
