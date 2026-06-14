package ui_test

import (
	"context"
	"testing"

	headlessadapter "toolkit/adapter/headless"
	"toolkit/flex"
	"toolkit/font"
	"toolkit/layout"
	"toolkit/render"
	headlessrenderer "toolkit/renderer/headless"
	"toolkit/styles"
	"toolkit/ui"
)

type spacingPixel struct {
	x, y int
	rgba [4]uint8
}

type spacingRender struct {
	tree       render.RenderTree
	positioned map[string]flex.Rect
	buf        *headlessadapter.PixelBuffer
}

func TestStyleSpacingIntegration_HeadlessPaddingAndMarginVariations(t *testing.T) {
	cases := []struct {
		name      string
		root      *ui.Node
		width     int
		height    int
		checkTree func(*testing.T, render.RenderTree)
		wantRects map[string]flex.Rect
		pixels    []spacingPixel
	}{
		{
			name:   "container padding insets child",
			width:  20,
			height: 12,
			root: ui.Row([]ui.Option{
				ui.WithInstanceKey("root"),
				ui.WithStyle(ui.NewStyle(
					ui.Background(ui.RGB(10, 10, 10)),
					ui.PaddingTRBL(2, 4, 3, 5),
				)),
			},
				ui.Rect(
					ui.WithInstanceKey("child"),
					ui.ItemWidth(3),
					ui.ItemHeight(2),
					ui.WithStyle(ui.NewStyle(ui.Background(ui.RGB(220, 0, 0)))),
				),
			),
			checkTree: func(t *testing.T, tree render.RenderTree) {
				t.Helper()
				got := flex.ContainerFor(&tree.Root).Padding
				want := [4]float64{2, 4, 3, 5}
				if got != want {
					t.Fatalf("root padding metadata = %v, want %v", got, want)
				}
			},
			wantRects: map[string]flex.Rect{
				"child": {X: 5, Y: 2, Width: 3, Height: 2},
			},
			pixels: []spacingPixel{
				{x: 4, y: 2, rgba: [4]uint8{10, 10, 10, 255}},
				{x: 5, y: 2, rgba: [4]uint8{220, 0, 0, 255}},
			},
		},
		{
			name:   "item margin offsets siblings",
			width:  16,
			height: 10,
			root: ui.Row([]ui.Option{
				ui.WithInstanceKey("root"),
				ui.WithStyle(ui.NewStyle(ui.Background(ui.RGB(10, 10, 10)))),
			},
				ui.Rect(
					ui.WithInstanceKey("first"),
					ui.ItemWidth(3),
					ui.ItemHeight(2),
					ui.WithStyle(ui.NewStyle(
						ui.Background(ui.RGB(220, 0, 0)),
						ui.Margin(2),
					)),
				),
				ui.Rect(
					ui.WithInstanceKey("second"),
					ui.ItemWidth(2),
					ui.ItemHeight(2),
					ui.WithStyle(ui.NewStyle(ui.Background(ui.RGB(0, 180, 0)))),
				),
			),
			checkTree: func(t *testing.T, tree render.RenderTree) {
				t.Helper()
				got := flex.ItemFor(&tree.Root.Children[0]).Margin
				want := [4]float64{2, 2, 2, 2}
				if got != want {
					t.Fatalf("first margin metadata = %v, want %v", got, want)
				}
			},
			wantRects: map[string]flex.Rect{
				"first":  {X: 2, Y: 2, Width: 3, Height: 2},
				"second": {X: 7, Y: 0, Width: 2, Height: 2},
			},
			pixels: []spacingPixel{
				{x: 1, y: 2, rgba: [4]uint8{10, 10, 10, 255}},
				{x: 2, y: 2, rgba: [4]uint8{220, 0, 0, 255}},
				{x: 7, y: 0, rgba: [4]uint8{0, 180, 0, 255}},
			},
		},
		{
			name:   "container padding and item margin compose",
			width:  18,
			height: 10,
			root: ui.Row([]ui.Option{
				ui.WithInstanceKey("root"),
				ui.WithStyle(ui.NewStyle(
					ui.Background(ui.RGB(10, 10, 10)),
					ui.PaddingTRBL(1, 0, 0, 3),
				)),
			},
				ui.Rect(
					ui.WithInstanceKey("child"),
					ui.ItemWidth(2),
					ui.ItemHeight(2),
					ui.WithStyle(ui.NewStyle(
						ui.Background(ui.RGB(220, 0, 0)),
						ui.Margin(2),
					)),
				),
			),
			checkTree: func(t *testing.T, tree render.RenderTree) {
				t.Helper()
				if got, want := flex.ContainerFor(&tree.Root).Padding, [4]float64{1, 0, 0, 3}; got != want {
					t.Fatalf("root padding metadata = %v, want %v", got, want)
				}
				if got, want := flex.ItemFor(&tree.Root.Children[0]).Margin, [4]float64{2, 2, 2, 2}; got != want {
					t.Fatalf("child margin metadata = %v, want %v", got, want)
				}
			},
			wantRects: map[string]flex.Rect{
				"child": {X: 5, Y: 3, Width: 2, Height: 2},
			},
			pixels: []spacingPixel{
				{x: 4, y: 3, rgba: [4]uint8{10, 10, 10, 255}},
				{x: 5, y: 3, rgba: [4]uint8{220, 0, 0, 255}},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := renderSpacing(t, tc.root, tc.width, tc.height, nil)
			if tc.checkTree != nil {
				tc.checkTree(t, got.tree)
			}
			for key, want := range tc.wantRects {
				assertRect(t, got.positioned[key], want, key)
			}
			for _, p := range tc.pixels {
				assertPixel(t, got.buf, p.x, p.y, p.rgba)
			}
		})
	}
}

func TestStyleSpacingIntegration_HeadlessTextPaddingMovesGlyphs(t *testing.T) {
	plain := renderSpacing(t, textPaddingNode(0), 24, 12, font.BitmapProvider())
	padded := renderSpacing(t, textPaddingNode(4), 24, 12, font.BitmapProvider())

	plainRect := plain.positioned["label"]
	paddedRect := padded.positioned["label"]
	if got, want := paddedRect.Width-plainRect.Width, float64(8); got != want {
		t.Fatalf("text padded width delta = %.0f, want %.0f", got, want)
	}
	if got, want := flex.ItemFor(&padded.tree.Root.Children[0]).Padding, [4]float64{0, 4, 0, 4}; got != want {
		t.Fatalf("text padding metadata = %v, want %v", got, want)
	}

	plainX := minMatchingPixelX(t, plain.buf, isGreenTextPixel)
	paddedX := minMatchingPixelX(t, padded.buf, isGreenTextPixel)
	if got, want := paddedX-plainX, 4; got != want {
		t.Fatalf("text glyph x shift from padding = %d, want %d (plain=%d padded=%d)", got, want, plainX, paddedX)
	}
}

func textPaddingNode(pad float64) *ui.Node {
	return ui.Row([]ui.Option{ui.WithInstanceKey("root")},
		ui.Text("A",
			ui.WithInstanceKey("label"),
			ui.ItemHeight(10),
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(0, 220, 0)),
				ui.PaddingTRBL(0, pad, 0, pad),
			)),
		),
	)
}

func renderSpacing(t *testing.T, root *ui.Node, width, height int, fontProvider font.Provider) spacingRender {
	t.Helper()
	tree, _, err := ui.ConvertWithMountScope(root, context.Background(), nil, nil, ui.NewMountScope())
	if err != nil {
		t.Fatalf("ConvertWithMountScope: %v", err)
	}
	positioned, _ := layout.LayoutNode(&tree.Root, flex.Rect{Width: float64(width), Height: float64(height)})
	byKey := make(map[string]flex.Rect, len(positioned))
	for _, pn := range positioned {
		if pn.Node.InstanceKey != "" {
			byKey[string(pn.Node.InstanceKey)] = pn.Rect
		}
	}
	ops := layout.BuildDrawOps(positioned)
	buf := headlessrenderer.NewRasterizer(styles.DefaultRegistry(), fontProvider).Snapshot(width, height, ops)
	return spacingRender{tree: tree, positioned: byKey, buf: buf}
}

func assertRect(t *testing.T, got, want flex.Rect, name string) {
	t.Helper()
	if got != want {
		t.Fatalf("%s rect = %+v, want %+v", name, got, want)
	}
}

func assertPixel(t *testing.T, buf *headlessadapter.PixelBuffer, x, y int, want [4]uint8) {
	t.Helper()
	idx := (y*buf.Width + x) * 4
	got := [4]uint8{buf.Pixels[idx], buf.Pixels[idx+1], buf.Pixels[idx+2], buf.Pixels[idx+3]}
	if got != want {
		t.Fatalf("pixel (%d,%d) = rgba(%d,%d,%d,%d), want rgba(%d,%d,%d,%d)", x, y, got[0], got[1], got[2], got[3], want[0], want[1], want[2], want[3])
	}
}

func minMatchingPixelX(t *testing.T, buf *headlessadapter.PixelBuffer, match func(r, g, b, a uint8) bool) int {
	t.Helper()
	minX := buf.Width
	for y := 0; y < buf.Height; y++ {
		for x := 0; x < buf.Width; x++ {
			idx := (y*buf.Width + x) * 4
			if match(buf.Pixels[idx], buf.Pixels[idx+1], buf.Pixels[idx+2], buf.Pixels[idx+3]) && x < minX {
				minX = x
			}
		}
	}
	if minX == buf.Width {
		t.Fatal("no matching pixel found")
	}
	return minX
}

func isGreenTextPixel(r, g, b, a uint8) bool {
	return r < 20 && g > 180 && b < 20 && a > 180
}
