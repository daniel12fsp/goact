package render

import (
	"testing"

	module "my_bar/internal/bar/components"
)

func TestDrawPowerlineSeparator_RendersTriangle(t *testing.T) {
	canvas := NewCanvas(100, 30, nil)

	sepColor := mustRGBAFromHex("#5a96ffff")
	fgColor := mustRGBAFromHex("#c8c8c8ff")

	DrawPowerlineSeparator(canvas, 50, 30, 12, sepColor, fgColor, PowerlineRight)

	img := canvas.Image()
	if img == nil {
		t.Fatal("canvas Image() returned nil")
	}
}

func TestDrawPowerlineSeparator_LeftDirection(t *testing.T) {
	canvas := NewCanvas(100, 30, nil)

	sepColor := mustRGBAFromHex("#5a96ffff")
	fgColor := mustRGBAFromHex("#c8c8c8ff")

	DrawPowerlineSeparator(canvas, 50, 30, 12, sepColor, fgColor, PowerlineLeft)

	img := canvas.Image()
	if img == nil {
		t.Fatal("canvas Image() returned nil")
	}
}

func TestCanvas_DrawTriangle(t *testing.T) {
	canvas := NewCanvas(100, 30, nil)

	canvas.DrawTriangle(50, 0, 60, 15, 50, 30, mustRGBAFromHex("#646464ff"))

	img := canvas.Image()
	if img == nil {
		t.Fatal("canvas Image() returned nil")
	}
}

func TestCanvas_DrawRoundedRect(t *testing.T) {
	canvas := NewCanvas(100, 30, nil)

	canvas.DrawRoundedRect(10, 2, 80, 26, 5, mustRGBAFromHex("#323232ff"))

	img := canvas.Image()
	if img == nil {
		t.Fatal("canvas Image() returned nil")
	}
}

func TestCanvas_DrawBorderedRoundedRect(t *testing.T) {
	canvas := NewCanvas(100, 30, nil)

	canvas.DrawBorderedRoundedRect(10, 2, 80, 26, 5, mustRGBAFromHex("#323232ff"), mustRGBAFromHex("#646464ff"), 1)

	img := canvas.Image()
	if img == nil {
		t.Fatal("canvas Image() returned nil")
	}
}

func TestColorFromModuleColor(t *testing.T) {
	moduleColor := mustModuleColorFromHex("#6496c8ff")
	rgba := ColorFromModuleColor(moduleColor)

	if rgba.R != 100 || rgba.G != 150 || rgba.B != 200 || rgba.A != 255 {
		t.Errorf("expected RGBA(100,150,200,255), got %v", rgba)
	}
}

func mustModuleColorFromHex(raw string) *module.Color {
	rgba, ok := rgbaFromHex(raw)
	if !ok {
		panic("invalid hex color: " + raw)
	}
	return &module.Color{R: rgba.R, G: rgba.G, B: rgba.B, A: rgba.A}
}
