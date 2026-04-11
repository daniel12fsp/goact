//go:build unit

package render

import (
	"testing"

	"fyne.io/fyne/v2/canvas"
	"my_bar/internal/module"
)

func TestCanvasRenderer_RenderWithModules(t *testing.T) {
	fonts, err := NewFontManager("FiraCode Nerd Font")
	if err != nil {
		t.Skipf("Font not available: %v", err)
	}
	defer fonts.Close()

	renderer, err := NewCanvasRenderer(fonts)
	if err != nil {
		t.Fatalf("NewCanvasRenderer failed: %v", err)
	}

	trees := []*module.RenderTree{
		{
			Root: &module.Node{
				Type: module.NodeText,
				Text: "Hello",
				Style: module.Style{
					FontSize: 12,
					Color:    &module.Color{R: 255, G: 255, B: 255, A: 255},
				},
			},
		},
	}

	output, err := renderer.Render(trees, 500, 30, nil, nil)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if output == nil {
		t.Fatal("Expected non-nil output")
	}

	if len(output.Objects) == 0 {
		t.Error("Expected at least one CanvasObject")
	}

	// Verify objects are valid fyne.CanvasObject
	for i, obj := range output.Objects {
		if obj == nil {
			t.Errorf("Object %d is nil", i)
			continue
		}
		// Check it's a valid Fyne object
		_ = obj.Position()
		_ = obj.Size()
	}

	if len(output.Regions) == 0 {
		t.Error("Expected at least one ClickRegion")
	}
}

func TestCanvasRenderer_RenderWithBackground(t *testing.T) {
	fonts, err := NewFontManager("FiraCode Nerd Font")
	if err != nil {
		t.Skipf("Font not available: %v", err)
	}
	defer fonts.Close()

	renderer, err := NewCanvasRenderer(fonts)
	if err != nil {
		t.Fatalf("NewCanvasRenderer failed: %v", err)
	}

	bg := &module.Color{R: 30, G: 30, B: 30, A: 255}
	output, err := renderer.RenderWithBackground([]*module.RenderTree{}, 500, 30, bg, nil)
	if err != nil {
		t.Fatalf("RenderWithBackground failed: %v", err)
	}

	// Should have background rectangle as first object
	if len(output.Objects) == 0 {
		t.Error("Expected background object")
	}

	// Verify it's a rectangle
	if _, ok := output.Objects[0].(*canvas.Rectangle); !ok {
		t.Error("First object should be a Rectangle (background)")
	}
}

func TestCanvasRenderer_Render_MultipleModules(t *testing.T) {
	fonts, err := NewFontManager("FiraCode Nerd Font")
	if err != nil {
		t.Skipf("Font not available: %v", err)
	}
	defer fonts.Close()

	renderer, err := NewCanvasRenderer(fonts)
	if err != nil {
		t.Fatalf("NewCanvasRenderer failed: %v", err)
	}

	trees := []*module.RenderTree{
		{
			Root: &module.Node{
				Type: module.NodeText,
				Text: "Module1",
				Style: module.Style{
					FontSize: 12,
					Color:    &module.Color{R: 255, G: 255, B: 255, A: 255},
				},
			},
		},
		{
			Root: &module.Node{
				Type: module.NodeText,
				Text: "Module2",
				Style: module.Style{
					FontSize: 12,
					Color:    &module.Color{R: 200, G: 200, B: 200, A: 255},
				},
			},
		},
	}

	output, err := renderer.Render(trees, 500, 30, nil, nil)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// Should have objects for both modules
	if len(output.Objects) < 2 {
		t.Errorf("Expected at least 2 objects, got %d", len(output.Objects))
	}

	// Should have click regions for both modules
	if len(output.Regions) < 2 {
		t.Errorf("Expected at least 2 regions, got %d", len(output.Regions))
	}
}

func TestCanvasRenderer_Render_NilTree(t *testing.T) {
	fonts, err := NewFontManager("FiraCode Nerd Font")
	if err != nil {
		t.Skipf("Font not available: %v", err)
	}
	defer fonts.Close()

	renderer, err := NewCanvasRenderer(fonts)
	if err != nil {
		t.Fatalf("NewCanvasRenderer failed: %v", err)
	}

	// Test with nil tree - should not panic
	trees := []*module.RenderTree{nil}
	output, err := renderer.Render(trees, 500, 30, nil, nil)
	if err != nil {
		t.Fatalf("Render with nil tree failed: %v", err)
	}

	// Should return empty output
	if output == nil {
		t.Error("Expected non-nil output even with nil tree")
	}
}

func TestCanvasRenderer_Render_EmptyTree(t *testing.T) {
	fonts, err := NewFontManager("FiraCode Nerd Font")
	if err != nil {
		t.Skipf("Font not available: %v", err)
	}
	defer fonts.Close()

	renderer, err := NewCanvasRenderer(fonts)
	if err != nil {
		t.Fatalf("NewCanvasRenderer failed: %v", err)
	}

	trees := []*module.RenderTree{{}} // Empty tree
	output, err := renderer.Render(trees, 500, 30, nil, nil)
	if err != nil {
		t.Fatalf("Render with empty tree failed: %v", err)
	}

	if output == nil {
		t.Error("Expected non-nil output")
	}
}
