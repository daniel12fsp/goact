package ui

import (
	"testing"

	"toolkit/dsl"
	"toolkit/render"
	"toolkit/ui/components"
)

func TestRuntimeRoundedWindowAlpha(t *testing.T) {
	canvas, err := render.NewCanvasRenderer(nil)
	if err != nil {
		t.Fatal(err)
	}
	runtime := &FrameworkRuntime{root: dsl.Window(map[string]any{"windowRadius": 12}), canvasRenderer: canvas}
	runtime.style = runtimeStyleFromRoot(runtime.root)
	tree := &components.RenderTree{Root: &components.RenderNode{Type: components.RenderNodeContainer, Style: components.RenderStyle{Width: 40, Height: 30, Background: &components.RenderColor{R: 31, G: 35, B: 43, A: 255}}}}
	frame, _, err := runtime.renderTreeToImage([]*components.RenderTree{tree}, 40, 30)
	if err != nil {
		t.Fatal(err)
	}
	if frame.RGBAAt(0, 0).A != 0 || frame.RGBAAt(39, 29).A != 0 {
		t.Fatal("rounded runtime did not cut out opaque container corners")
	}
	if frame.RGBAAt(20, 15).A != 255 {
		t.Fatal("runtime made the launcher interior transparent")
	}
}

func TestRuntimeWindowRadiusIsOptIn(t *testing.T) {
	for _, value := range []any{nil, -1, "invalid"} {
		style := runtimeStyleFromRoot(dsl.Window(map[string]any{"windowRadius": value}))
		if style.WindowRadius != 0 {
			t.Fatalf("invalid radius enabled transparent surface: %+v", style)
		}
	}
}
