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
