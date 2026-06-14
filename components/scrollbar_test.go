package components

import (
	"context"
	"testing"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/ui"
)

func TestVerticalScrollbarHiddenWhenContentFits(t *testing.T) {
	node := VerticalScrollbar(VerticalScrollbarConfig{Total: 3, Visible: 3, Height: 100})
	if node != nil {
		t.Fatalf("scrollbar = %#v, want nil when content fits", node)
	}
}

func TestVerticalScrollbarTrackClickPagesDown(t *testing.T) {
	offset := 0
	pipeline := verticalScrollbarPipeline(t, VerticalScrollbarConfig{
		InstanceKey:    "test:scrollbar",
		Total:          100,
		Visible:        10,
		Offset:         offset,
		Height:         100,
		OnOffsetChange: func(next int) { offset = next },
	})

	pipeline.Process([]core.Event{{
		Type: core.EventClick,
		Data: core.PointerEventData{X: 5, Y: 50, Button: 1},
	}}, "test")
	if offset != 10 {
		t.Fatalf("offset after track-after click = %d, want 10", offset)
	}
}

func TestVerticalScrollbarTrackClickPagesUp(t *testing.T) {
	offset := 50
	pipeline := verticalScrollbarPipeline(t, VerticalScrollbarConfig{
		InstanceKey:    "test:scrollbar",
		Total:          100,
		Visible:        10,
		Offset:         offset,
		Height:         100,
		OnOffsetChange: func(next int) { offset = next },
	})

	pipeline.Process([]core.Event{{
		Type: core.EventClick,
		Data: core.PointerEventData{X: 5, Y: 10, Button: 1},
	}}, "test")
	if offset != 40 {
		t.Fatalf("offset after track-before click = %d, want 40", offset)
	}
}

func TestVerticalScrollbarWheelAndDragClamp(t *testing.T) {
	offset := 0
	pipeline := verticalScrollbarPipeline(t, VerticalScrollbarConfig{
		InstanceKey:    "test:scrollbar",
		Total:          100,
		Visible:        10,
		Offset:         offset,
		Height:         100,
		LineStep:       3,
		OnOffsetChange: func(next int) { offset = next },
	})

	pipeline.Process([]core.Event{{
		Type: core.EventScroll,
		Data: core.PointerEventData{X: 5, Y: 5, Button: 5},
	}}, "test")
	if offset != 3 {
		t.Fatalf("offset after wheel down = %d, want 3", offset)
	}

	pipeline.Process([]core.Event{{
		Type: core.EventClick,
		Data: core.PointerEventData{X: 5, Y: 5, Button: 1},
	}, {
		Type: core.EventPointer,
		Data: core.PointerEventData{X: 5, Y: 500, Buttons: 1},
	}}, "test")
	if offset != 90 {
		t.Fatalf("offset after large thumb drag = %d, want clamp 90", offset)
	}
}

func verticalScrollbarPipeline(t *testing.T, cfg VerticalScrollbarConfig) *core.EventPipeline {
	t.Helper()
	node := VerticalScrollbar(cfg)
	if node == nil {
		t.Fatal("scrollbar unexpectedly nil")
	}
	tree, _ := ui.Convert(node, context.Background(), nil, nil)
	_, regions := layout.LayoutNode(&tree.Root, flex.Rect{Width: 10, Height: cfg.Height})
	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: render.InstanceKey("test"), Region: r}
	}
	pipeline := core.NewEventPipeline()
	pipeline.SetHandlerMap(tree.HandlerMap)
	pipeline.UpdateTree(hits)
	return pipeline
}
