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

func TestIconRendersAsImageWhenIconSrcProvided(t *testing.T) {
	icons := NewIconProvider()
	renderer, _ := NewCanvasRendererWithIcons(nil, icons)

	node := &module.Node{
		Type:    module.NodeIcon,
		IconSrc: "battery-full",
		Style: module.Style{
			FontSize: 14,
		},
	}

	objects := renderer.RenderNode(node, 0, 0, 14, 14)

	if len(objects) == 0 {
		t.Fatal("expected canvas object to be created for icon with IconSrc")
	}

	imgObj, ok := objects[0].(*canvas.Image)
	if !ok {
		t.Fatalf("expected *canvas.Image for NodeIcon with IconSrc, got %T", objects[0])
	}

	if imgObj.Image == nil {
		t.Error("expected icon image to have image data")
	}

	if imgObj.FillMode != canvas.ImageFillContain {
		t.Errorf("expected ImageFillContain, got %v", imgObj.FillMode)
	}

	if imgObj.Size().Width != 14 || imgObj.Size().Height != 14 {
		t.Errorf("expected icon size 14x14, got %vx%v", imgObj.Size().Width, imgObj.Size().Height)
	}
}

func TestIconFallsBackToTextWhenNoIconSrc(t *testing.T) {
	icons := NewIconProvider()
	renderer, _ := NewCanvasRendererWithIcons(nil, icons)

	node := &module.Node{
		Type: module.NodeIcon,
		Text: "\uf582",
		Style: module.Style{
			Color:    &module.Color{R: 255, G: 255, B: 255, A: 255},
			FontSize: 14,
		},
	}

	objects := renderer.RenderNode(node, 0, 0, 14, 14)

	if len(objects) == 0 {
		t.Fatal("expected canvas object to be created")
	}

	textObj, ok := objects[0].(*canvas.Text)
	if !ok {
		t.Fatalf("expected *canvas.Text fallback for NodeIcon without IconSrc, got %T", objects[0])
	}

	if textObj.Text != "\uf582" {
		t.Errorf("expected text fallback '\uf582', got %q", textObj.Text)
	}
}

func TestIconFallsBackToTextWhenUnknownIconSrc(t *testing.T) {
	icons := NewIconProvider()
	renderer, _ := NewCanvasRendererWithIcons(nil, icons)

	node := &module.Node{
		Type:    module.NodeIcon,
		IconSrc: "nonexistent-icon",
		Text:    "?",
		Style: module.Style{
			Color:    &module.Color{R: 255, G: 100, B: 100, A: 255},
			FontSize: 14,
		},
	}

	objects := renderer.RenderNode(node, 0, 0, 14, 14)

	if len(objects) == 0 {
		t.Fatal("expected canvas object to be created")
	}

	textObj, ok := objects[0].(*canvas.Text)
	if !ok {
		t.Fatalf("expected *canvas.Text fallback for unknown IconSrc, got %T", objects[0])
	}

	if textObj.Text != "?" {
		t.Errorf("expected text fallback '?', got %q", textObj.Text)
	}
}

func TestIconFallsBackToTextWhenNoIconProvider(t *testing.T) {
	renderer, _ := NewCanvasRenderer(nil)

	node := &module.Node{
		Type:    module.NodeIcon,
		IconSrc: "battery-full",
		Text:    "\uf582",
		Style: module.Style{
			FontSize: 14,
		},
	}

	objects := renderer.RenderNode(node, 0, 0, 14, 14)

	if len(objects) == 0 {
		t.Fatal("expected canvas object to be created")
	}

	_, ok := objects[0].(*canvas.Text)
	if !ok {
		t.Fatalf("expected *canvas.Text fallback without IconProvider, got %T", objects[0])
	}
}

func TestIconWithWidthUsesWidthAsSize(t *testing.T) {
	renderer, _ := NewCanvasRendererWithIcons(nil, NewIconProvider())

	node := &module.Node{
		Type:    module.NodeIcon,
		IconSrc: "battery-full",
		Style: module.Style{
			FontSize: 14,
			Width:    24,
		},
	}

	objects := renderer.RenderNode(node, 0, 0, 24, 24)

	if len(objects) == 0 {
		t.Fatal("expected canvas object")
	}

	imgObj, ok := objects[0].(*canvas.Image)
	if !ok {
		t.Fatalf("expected *canvas.Image, got %T", objects[0])
	}

	if imgObj.Size().Width != 24 || imgObj.Size().Height != 24 {
		t.Errorf("expected icon size 24x24, got %vx%v", imgObj.Size().Width, imgObj.Size().Height)
	}
}

func TestMeasureNodeIconWithWidth(t *testing.T) {
	renderer, _ := NewCanvasRenderer(nil)

	node := &module.Node{
		Type: module.NodeIcon,
		Style: module.Style{
			FontSize: 14,
			Width:    24,
		},
	}

	width := renderer.measureNode(node)
	if width != 24 {
		t.Errorf("expected icon width 24 with Style.Width, got %d", width)
	}
}

func TestMeasureNodeIconWithoutWidth(t *testing.T) {
	renderer, _ := NewCanvasRenderer(nil)

	node := &module.Node{
		Type: module.NodeIcon,
		Style: module.Style{
			FontSize: 14,
		},
	}

	width := renderer.measureNode(node)
	if width != 14 {
		t.Errorf("expected icon width 14 (fontSize) without Style.Width, got %d", width)
	}
}
