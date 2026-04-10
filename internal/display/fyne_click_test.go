//go:build unit

package display

import (
	"image"
	"testing"

	"my_bar/internal/module"
	"my_bar/internal/render"
)

func TestClickEventOnWorkspaceButton(t *testing.T) {
	surface := &FyneBarSurface{
		width:  800,
		height: 30,
	}

	actionCalled := false
	surface.clickHandler = func(x, y int) error {
		actionCalled = true
		return nil
	}

	surface.regions = []render.ClickRegion{
		{
			Bounds: image.Rect(0, 0, 100, 30),
			Action: &module.Action{Type: module.ActionClick},
			X:      0,
			Y:      0,
			Width:  100,
			Height: 30,
		},
	}

	err := surface.simulateMouseClick(50, 15)
	if err != nil {
		t.Errorf("simulateMouseClick failed: %v", err)
	}

	if !actionCalled {
		t.Error("expected click handler to be called")
	}
}
