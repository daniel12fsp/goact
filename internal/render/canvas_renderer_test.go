//go:build unit

package render

import (
	"testing"

	"fyne.io/fyne/v2/canvas"
	"my_bar/internal/module"
)

func TestRenderNodeToCanvasObjectsText(t *testing.T) {
	renderer, _ := NewCanvasRenderer(nil)

	node := &module.Node{
		Type: module.NodeText,
		Text: "Hello",
		Style: module.Style{
			Color:    &module.Color{R: 255, G: 255, B: 255, A: 255},
			FontSize: 12,
		},
	}

	objects := renderer.RenderNode(node, 0, 0, 100, 30)

	if len(objects) == 0 {
		t.Fatal("expected canvas objects to be created")
	}

	textObj, ok := objects[0].(*canvas.Text)
	if !ok {
		t.Fatalf("expected *canvas.Text, got %T", objects[0])
	}

	if textObj.Text != "Hello" {
		t.Errorf("expected text 'Hello', got %q", textObj.Text)
	}
}

func TestRenderNodeToCanvasObjectsContainer(t *testing.T) {
	renderer, _ := NewCanvasRenderer(nil)

	node := &module.Node{
		Type: module.NodeContainer,
		Children: []*module.Node{
			{Type: module.NodeText, Text: "Left"},
			{Type: module.NodeText, Text: "Right"},
		},
	}

	objects := renderer.RenderNode(node, 0, 0, 200, 30)

	if len(objects) < 2 {
		t.Errorf("expected at least 2 objects for container with 2 children, got %d", len(objects))
	}
}

func TestRenderTreeToCanvasObjects(t *testing.T) {
	renderer, _ := NewCanvasRenderer(nil)

	tree := &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Children: []*module.Node{
				{Type: module.NodeText, Text: "Workspace 1"},
				{Type: module.NodeText, Text: " "},
				{Type: module.NodeText, Text: "10:30 AM"},
			},
		},
	}

	output, err := renderer.Render([]*module.RenderTree{tree}, 800, 30, nil, nil)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if len(output.Objects) == 0 {
		t.Error("expected canvas objects to be created")
	}

	if len(output.Regions) == 0 {
		t.Errorf("expected click regions for hover detection, got %d", len(output.Regions))
	}
}

func TestRenderTreeWithClickRegions(t *testing.T) {
	renderer, _ := NewCanvasRenderer(nil)

	tree := &module.RenderTree{
		Root: &module.Node{
			Type:   module.NodeText,
			Text:   "Click Me",
			Action: &module.Action{Type: module.ActionClick},
		},
	}

	output, err := renderer.Render([]*module.RenderTree{tree}, 100, 30, nil, nil)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if len(output.Regions) != 1 {
		t.Errorf("expected 1 click region, got %d", len(output.Regions))
	}

	if output.Regions[0].Action == nil {
		t.Error("expected click region to have action")
	}
}

func TestCanvasRendererRendersBackground(t *testing.T) {
	renderer, _ := NewCanvasRenderer(nil)

	tree := &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeText,
			Text: "Test",
		},
	}

	bg := &module.Color{R: 50, G: 50, B: 50, A: 255}
	fg := &module.Color{R: 200, G: 200, B: 200, A: 255}

	output, err := renderer.RenderWithBackground([]*module.RenderTree{tree}, 800, 30, bg, fg)
	if err != nil {
		t.Fatalf("RenderWithBackground failed: %v", err)
	}

	if len(output.Objects) == 0 {
		t.Fatal("expected at least one object (background)")
	}

	firstObj, ok := output.Objects[0].(*canvas.Rectangle)
	if !ok {
		t.Fatalf("expected first object to be background rectangle, got %T", output.Objects[0])
	}

	_ = firstObj
}
