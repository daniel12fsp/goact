package core

import (
	"testing"

	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
)

func TestEventTypeConstants_AreDistinct(t *testing.T) {
	// Collect all known EventType values and verify no duplicates.
	seen := make(map[EventType]string)

	all := []struct {
		name  string
		value EventType
	}{
		{"EventClick", EventClick},
		{"EventKeyDown", EventKeyDown},
		{"EventKeyUp", EventKeyUp},
		{"EventPointer", EventPointer},
		{"EventFocus", EventFocus},
		{"EventBlur", EventBlur},
		{"EventResize", EventResize},
		{"EventScroll", EventScroll},
		{"EventClose", EventClose},
		{"EventAppQuit", EventAppQuit},
		{"EventChange", EventChange},
		{"EventPointerEnter", EventPointerEnter},
		{"EventPointerLeave", EventPointerLeave},
		{"EventDrag", EventDrag},
		{"EventDragEnd", EventDragEnd},
		{"EventContextMenu", EventContextMenu},
		{"EventCompositionStart", EventCompositionStart},
		{"EventCompositionUpdate", EventCompositionUpdate},
		{"EventCompositionEnd", EventCompositionEnd},
	}

	for _, entry := range all {
		if prev, ok := seen[entry.value]; ok {
			t.Errorf("duplicate EventType value %q: %s and %s", entry.value, prev, entry.name)
		}
		seen[entry.value] = entry.name
	}
}

func TestEventTypeConstants_StringValues(t *testing.T) {
	tests := []struct {
		name  string
		value EventType
		want  string
	}{
		{"EventPointerEnter", EventPointerEnter, "pointerenter"},
		{"EventPointerLeave", EventPointerLeave, "pointerleave"},
		{"EventDrag", EventDrag, "drag"},
		{"EventDragEnd", EventDragEnd, "dragend"},
		{"EventContextMenu", EventContextMenu, "contextmenu"},
		{"EventCompositionStart", EventCompositionStart, "compositionstart"},
		{"EventCompositionUpdate", EventCompositionUpdate, "compositionupdate"},
		{"EventCompositionEnd", EventCompositionEnd, "compositionend"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if string(tc.value) != tc.want {
				t.Errorf("got %q, want %q", string(tc.value), tc.want)
			}
		})
	}
}

func TestDragEventData(t *testing.T) {
	d := DragEventData{DX: 10.5, DY: -3.2}
	if d.DX != 10.5 || d.DY != -3.2 {
		t.Errorf("DragEventData fields not set correctly: %+v", d)
	}
}

func TestCompositionEventData(t *testing.T) {
	c := CompositionEventData{ComposingText: "你好", CommittedText: ""}
	if c.ComposingText != "你好" {
		t.Errorf("CompositionEventData.ComposingText not set: %+v", c)
	}
}

func TestTabWithDuplicateFocusedIdentityDispatchesKeyDown(t *testing.T) {
	pipeline := NewEventPipeline()
	focused := render.InstanceKey("input")
	action := render.ActionID("input-keydown")
	dispatched := false

	pipeline.SetHandlerMap(render.HandlerMap{
		action: func(event render.Event) {
			dispatched = true
		},
	})
	pipeline.UpdateTree([]HitResult{
		{
			Target: focused,
			Region: layout.HitRegion{
				Rect:         flex.Rect{Width: 100, Height: 20},
				InstanceKey:  focused,
				EventActions: map[string]render.ActionID{"keydown": action},
				Focusable:    true,
			},
		},
		{
			Target: focused,
			Region: layout.HitRegion{
				Rect:        flex.Rect{Width: 100, Height: 20},
				InstanceKey: focused,
				Focusable:   true,
			},
		},
	})
	pipeline.FocusManager().Focus(focused)

	pipeline.Process([]Event{{
		Type: EventKeyDown,
		Data: KeyEventData{Key: "Tab"},
	}}, focused)

	if !dispatched {
		t.Fatal("Tab keydown was not dispatched to focused target")
	}
}

func TestArrowHorizontalKeyDownHandlerMarksProcessDirty(t *testing.T) {
	keys := []string{"ArrowLeft", "ArrowRight"}

	for _, key := range keys {
		t.Run(key, func(t *testing.T) {
			pipeline := NewEventPipeline()
			focused := render.InstanceKey("input")
			action := render.ActionID("input-keydown")
			dispatched := false
			dirtyCallback := false

			pipeline.SetDirtyCallback(func() { dirtyCallback = true })
			pipeline.SetHandlerMap(render.HandlerMap{
				action: func(event render.Event) {
					dispatched = true
				},
			})
			pipeline.UpdateTree([]HitResult{{
				Target: focused,
				Region: layout.HitRegion{
					Rect:         flex.Rect{Width: 100, Height: 20},
					InstanceKey:  focused,
					EventActions: map[string]render.ActionID{"keydown": action},
					Focusable:    true,
				},
			}})
			pipeline.FocusManager().Focus(focused)

			dirty := pipeline.Process([]Event{{
				Type: EventKeyDown,
				Data: KeyEventData{Key: key},
			}}, focused)

			if !dispatched {
				t.Fatalf("%s keydown was not dispatched", key)
			}
			if !dirty {
				t.Fatalf("%s keydown handler did not mark Process dirty", key)
			}
			if !dirtyCallback {
				t.Fatalf("%s keydown handler did not invoke dirty callback", key)
			}
		})
	}
}

func TestFocusedKeyDownDispatchesWhenFirstDuplicateRegionHasNoHandler(t *testing.T) {
	keys := []string{"ArrowDown", "ArrowLeft", "ArrowUp", "ArrowRight", "Enter", "Escape"}

	for _, key := range keys {
		t.Run(key, func(t *testing.T) {
			pipeline := NewEventPipeline()
			focused := render.InstanceKey("input")
			action := render.ActionID("input-keydown")
			dispatched := false

			pipeline.SetHandlerMap(render.HandlerMap{
				action: func(event render.Event) {
					dispatched = true
				},
			})
			pipeline.UpdateTree([]HitResult{
				{
					Target: focused,
					Region: layout.HitRegion{
						Rect:        flex.Rect{Width: 100, Height: 20},
						InstanceKey: focused,
						Focusable:   true,
					},
				},
				{
					Target: focused,
					Region: layout.HitRegion{
						Rect:         flex.Rect{Width: 100, Height: 20},
						InstanceKey:  focused,
						EventActions: map[string]render.ActionID{"keydown": action},
						Focusable:    true,
					},
				},
			})
			pipeline.FocusManager().Focus(focused)

			pipeline.Process([]Event{{
				Type: EventKeyDown,
				Data: KeyEventData{Key: key},
			}}, focused)

			if !dispatched {
				t.Fatalf("%s keydown was not dispatched to later duplicate focused target", key)
			}
		})
	}
}
