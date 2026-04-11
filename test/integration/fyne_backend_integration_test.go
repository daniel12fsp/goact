//go:build integration

package integration

import (
	"testing"

	"fyne.io/fyne/v2/test"
	"my_bar/internal/display"
	"my_bar/internal/module"
	"my_bar/internal/render"
)

func TestFyneBackend_CreateBar_InitializesSurface(t *testing.T) {
	test.NewApp()

	backend := display.NewFyneBackend()

	cfg := &display.DisplayConfig{
		Type:     display.DisplayFyne,
		Position: display.PositionTop,
		Height:   30,
	}

	err := backend.Init(cfg)
	if err != nil {
		t.Fatalf("FyneBackend.Init() failed: %v", err)
	}
	defer backend.Close()

	surface, err := backend.CreateBar(display.BarOptions{
		Position: display.PositionTop,
		Height:   30,
		Width:    1920,
	})
	if err != nil {
		t.Fatalf("CreateBar failed: %v", err)
	}

	if surface == nil {
		t.Fatal("Expected non-nil surface")
	}
}

func TestFyneBarSurface_UpdateCanvas_AcceptsFyneObjects(t *testing.T) {
	test.NewApp()

	backend := display.NewFyneBackend()
	err := backend.Init(&display.DisplayConfig{
		Type:     display.DisplayFyne,
		Position: display.PositionTop,
		Height:   30,
	})
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	defer backend.Close()

	surface, err := backend.CreateBar(display.BarOptions{
		Position: display.PositionTop,
		Height:   30,
		Width:    1920,
	})
	if err != nil {
		t.Fatalf("CreateBar failed: %v", err)
	}

	fonts, _ := render.NewFontManager("FiraCode Nerd Font")
	if fonts != nil {
		defer fonts.Close()
	}

	canvasRenderer, err := render.NewCanvasRenderer(fonts)
	if err != nil {
		t.Fatalf("NewCanvasRenderer failed: %v", err)
	}

	tree := &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeText,
			Text: "Test",
		},
	}

	output, err := canvasRenderer.Render([]*module.RenderTree{tree}, 1920, 30, nil, nil)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	err = surface.UpdateCanvas(output.Objects, output.Regions, nil, nil)
	if err != nil {
		t.Fatalf("UpdateCanvas failed: %v", err)
	}
}

func TestFyneBarSurface_RenderPipeline_WithCanvasRenderer(t *testing.T) {
	test.NewApp()

	backend := display.NewFyneBackend()
	_ = backend.Init(&display.DisplayConfig{
		Type:     display.DisplayFyne,
		Position: display.PositionTop,
		Height:   30,
	})
	defer backend.Close()

	surface, _ := backend.CreateBar(display.BarOptions{
		Position: display.PositionTop,
		Height:   30,
		Width:    1920,
	})

	fonts, _ := render.NewFontManager("FiraCode Nerd Font")
	if fonts != nil {
		defer fonts.Close()
	}

	canvasRenderer, _ := render.NewCanvasRenderer(fonts)

	// Create multiple render trees like real bar would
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

	output, err := canvasRenderer.Render(trees, 1920, 30, nil, nil)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// Verify we got Fyne objects
	if len(output.Objects) == 0 {
		t.Fatal("Expected CanvasObjects from render")
	}

	// Verify they are valid Fyne objects
	for i, obj := range output.Objects {
		if obj == nil {
			t.Errorf("Object %d is nil", i)
			continue
		}
		// Should be able to get position and size without panic
		_ = obj.Position()
		_ = obj.Size()
	}

	// Update surface with objects
	err = surface.UpdateCanvas(output.Objects, output.Regions, nil, nil)
	if err != nil {
		t.Fatalf("UpdateCanvas failed: %v", err)
	}
}
