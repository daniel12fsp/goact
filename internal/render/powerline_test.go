package render

import (
	"image/color"
	"testing"

	module "my_bar/internal/bar/components"
)

func TestDrawPowerlineSeparator_RendersTriangle(t *testing.T) {
	canvas := NewCanvas(100, 30, nil)

	sepColor := color.RGBA{R: 90, G: 150, B: 255, A: 255}
	fgColor := color.RGBA{R: 200, G: 200, B: 200, A: 255}

	DrawPowerlineSeparator(canvas, 50, 30, 12, sepColor, fgColor, PowerlineRight)

	img := canvas.Image()
	if img == nil {
		t.Fatal("canvas Image() returned nil")
	}
}

func TestDrawPowerlineSeparator_LeftDirection(t *testing.T) {
	canvas := NewCanvas(100, 30, nil)

	sepColor := color.RGBA{R: 90, G: 150, B: 255, A: 255}
	fgColor := color.RGBA{R: 200, G: 200, B: 200, A: 255}

	DrawPowerlineSeparator(canvas, 50, 30, 12, sepColor, fgColor, PowerlineLeft)

	img := canvas.Image()
	if img == nil {
		t.Fatal("canvas Image() returned nil")
	}
}

func TestCanvas_DrawTriangle(t *testing.T) {
	canvas := NewCanvas(100, 30, nil)

	canvas.DrawTriangle(50, 0, 60, 15, 50, 30, color.RGBA{R: 100, G: 100, B: 100, A: 255})

	img := canvas.Image()
	if img == nil {
		t.Fatal("canvas Image() returned nil")
	}
}

func TestCanvas_DrawRoundedRect(t *testing.T) {
	canvas := NewCanvas(100, 30, nil)

	canvas.DrawRoundedRect(10, 2, 80, 26, 5, color.RGBA{R: 50, G: 50, B: 50, A: 255})

	img := canvas.Image()
	if img == nil {
		t.Fatal("canvas Image() returned nil")
	}
}

func TestCanvas_DrawBorderedRoundedRect(t *testing.T) {
	canvas := NewCanvas(100, 30, nil)

	canvas.DrawBorderedRoundedRect(10, 2, 80, 26, 5, color.RGBA{R: 50, G: 50, B: 50, A: 255}, color.RGBA{R: 100, G: 100, B: 100, A: 255}, 1)

	img := canvas.Image()
	if img == nil {
		t.Fatal("canvas Image() returned nil")
	}
}

func TestColorFromModuleColor(t *testing.T) {
	moduleColor := &module.Color{R: 100, G: 150, B: 200, A: 255}
	rgba := ColorFromModuleColor(moduleColor)

	if rgba.R != 100 || rgba.G != 150 || rgba.B != 200 || rgba.A != 255 {
		t.Errorf("expected RGBA(100,150,200,255), got %v", rgba)
	}
}
