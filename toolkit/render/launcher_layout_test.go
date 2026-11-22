package render

import (
	"image/color"
	"testing"

	"toolkit/flex"
	"toolkit/ui/components"
)

func TestLauncherColumnMeasurementAndStretch(t *testing.T) {
	r := &canvasRenderer{theme: DefaultThemeConfig()}
	node := &components.RenderNode{Type: components.RenderNodeContainer, Style: components.RenderStyle{Direction: "column", Align: "stretch", Gap: 8}, Children: []*components.RenderNode{
		{Type: components.RenderNodeContainer, Style: components.RenderStyle{Width: 100, Height: 30}},
		{Type: components.RenderNodeContainer, Style: components.RenderStyle{Width: 200, Height: 330}},
		{Type: components.RenderNodeContainer, Style: components.RenderStyle{Width: 100, Height: 26}},
	}}
	w, h := r.MeasureNodeDimensions(node)
	if w != 200 || h != 402 {
		t.Fatalf("column dimensions = %dx%d, want 200x402", w, h)
	}
	rects := r.computeContainerChildLayout(node, 435, 402)
	for i, rect := range rects {
		if rect.W != 435 {
			t.Fatalf("child %d not stretched: %+v", i, rect)
		}
	}
	if convertRenderAlign("stretch") != flex.AlignStretch {
		t.Fatal("stretch alignment not supported")
	}
	node.Style.Direction = "row"
	if r.MeasureNode(node) != 416 {
		t.Fatal("row measurement must include gaps")
	}
}

func TestRoundedBorderPreservesFill(t *testing.T) {
	canvas := NewCanvas(60, 40, nil)
	fill := color.RGBA{R: 31, G: 35, B: 43, A: 255}
	border := color.RGBA{R: 108, G: 115, B: 127, A: 255}
	canvas.DrawBorderedRoundedRect(0, 0, 60, 40, 12, fill, border, 1)
	if got := canvas.Image().RGBAAt(30, 20); got != fill {
		t.Fatalf("border overwrote interior: %v", got)
	}
	if got := canvas.Image().RGBAAt(30, 0); got != border {
		t.Fatalf("missing border: %v", got)
	}
	canvas.DrawBorderedRoundedRect(0, 0, 60, 40, 12, fill, border, 0)
	if got := canvas.Image().RGBAAt(30, 0); got != fill {
		t.Fatalf("zero-width border: %v", got)
	}
}

func TestLauncherTailClippedCaretDoesNotMutateTree(t *testing.T) {
	r := &canvasRenderer{theme: DefaultThemeConfig()}
	caret := 8
	node := &components.RenderNode{Type: components.RenderNodeText, Text: "abcdefgh", EventPayload: "input:query", CaretIndex: &caret}
	text, visible := r.visibleTextNode(node, 24, 12)
	if text != "efgh" || *visible.CaretIndex != 4 || *node.CaretIndex != 8 {
		t.Fatalf("clipped text=%q caret=%d original=%d", text, *visible.CaretIndex, *node.CaretIndex)
	}
	node.EventPayload = ""
	text, visible = r.visibleTextNode(node, 24, 12)
	if text != node.Text || visible != node {
		t.Fatal("non-input caret layout changed")
	}
}

func TestChooseUnsuffixedRegularFont(t *testing.T) {
	got, ok := chooseBestFontPath([]string{"/fonts/DejaVuSans-Bold.ttf", "/fonts/DejaVuSans.ttf"})
	if !ok || got != "/fonts/DejaVuSans.ttf" {
		t.Fatalf("font = %q, %v", got, ok)
	}
}
