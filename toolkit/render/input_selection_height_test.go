package render

import (
	"context"
	"testing"

	"toolkit/ui/components"
)

func TestInputSelection_DoesNotChangeMeasuredHeight(t *testing.T) {
	ctx := context.Background()
	c := components.NewInputComponent(map[string]any{
		"value": "hello",
		"style": map[string]any{
			"padding":     2,
			"borderWidth": 1,
			"width":       100,
			"fontSize":    12,
		},
	})

	c.Handle(ctx, components.Event{Type: components.EventButtonPress})

	rtNoSel, err := c.Render(ctx)
	if err != nil {
		t.Fatalf("render (no selection) error: %v", err)
	}
	if rtNoSel == nil || rtNoSel.Root == nil {
		t.Fatal("expected render root (no selection)")
	}

	c.Handle(ctx, components.Event{Type: components.EventKeyPress, KeySym: components.KeySymShiftArrowLeft})
	c.Handle(ctx, components.Event{Type: components.EventKeyPress, KeySym: components.KeySymShiftArrowLeft})

	rtSel, err := c.Render(ctx)
	if err != nil {
		t.Fatalf("render (selection) error: %v", err)
	}
	if rtSel == nil || rtSel.Root == nil {
		t.Fatal("expected render root (selection)")
	}

	r := &canvasRenderer{theme: DefaultThemeConfig(), images: NoopImageProvider{}}
	_, h1 := r.MeasureNodeDimensions(rtNoSel.Root)
	_, h2 := r.MeasureNodeDimensions(rtSel.Root)
	if h1 != h2 {
		t.Fatalf("measured height changed with selection: noSel=%d sel=%d", h1, h2)
	}
}
