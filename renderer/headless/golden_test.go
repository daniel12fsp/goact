package headless

import (
	"testing"

	adapter "toolkit/adapter/headless"
	"toolkit/font"
	"toolkit/layout"
	"toolkit/styles"
)

// goldenTest is a rendering scenario whose output must be deterministic
// across runs and platforms.
type goldenTest struct {
	name     string
	width    int
	height   int
	registry func() *styles.Registry
	fontProv font.Provider
	ops      []layout.DrawOp
	// checks are pixel assertions in the form (x, y) -> expected RGBA.
	checks []pixelCheck
}

type pixelCheck struct {
	x, y       int
	r, g, b, a uint8
}

func TestGolden_RectFill(t *testing.T) {
	runGolden(t,
		goldenTest{
			name:   "solid_red_fill_10x10",
			width:  10,
			height: 10,
			registry: func() *styles.Registry {
				reg := styles.NewRegistry()
				reg.Register("red", styles.WithBackground(styles.NewColor(255, 0, 0, 255)))
				return reg
			},
			ops: []layout.DrawOp{
				{Kind: layout.DrawOpRect, Style: "red", Rect: rectF(0, 0, 10, 10), Z: 0},
			},
			checks: []pixelCheck{
				{0, 0, 255, 0, 0, 255},
				{9, 9, 255, 0, 0, 255},
				{5, 5, 255, 0, 0, 255},
			},
		})
}

func TestGolden_TextRendering(t *testing.T) {
	runGolden(t,
		goldenTest{
			name:   "bitmap_text_hello",
			width:  50,
			height: 20,
			registry: func() *styles.Registry {
				reg := styles.NewRegistry()
				reg.Register("white-text", styles.WithForeground(styles.NewColor(255, 255, 255, 255)))
				return reg
			},
			fontProv: font.BitmapProvider(),
			ops: []layout.DrawOp{
				{Kind: layout.DrawOpText, Style: "white-text", Rect: rectF(2, 4, 46, 10), Z: 0, Data: "Hi!"},
			},
			checks: []pixelCheck{
				// At least the 'H' glyph has pixel data at roughly (2,4) offset.
				// We check that these pixels are non-zero white.
				{3, 4, 255, 255, 255, 255},
				{3, 5, 255, 255, 255, 255},
			},
		})
}

func TestGolden_MultilineText(t *testing.T) {
	// Two-line text "AA\nBB" in a 20px-tall rect. With lineHeight=10 the
	// 20px block fills it exactly: line 0 occupies y~2-9, line 1 y~12-19,
	// leaving an empty gap at y=10-11. Proves the renderer stacks '\n'-separated
	// lines instead of drawing a single line.
	registry := func() *styles.Registry {
		reg := styles.NewRegistry()
		reg.Register("white-text", styles.WithForeground(styles.NewColor(255, 255, 255, 255)))
		return reg
	}
	runGolden(t,
		goldenTest{
			name:     "multiline_two_lines",
			width:    40,
			height:   24,
			registry: registry,
			fontProv: font.BitmapProvider(),
			ops: []layout.DrawOp{
				{Kind: layout.DrawOpText, Style: "white-text", Rect: rectF(2, 2, 36, 20), Z: 0, Data: "AA\nBB"},
			},
			checks: []pixelCheck{
				// Line 0 'A' top row lights col3 -> screen x=5, y=2.
				{5, 2, 255, 255, 255, 255},
				// Line 1 'B' top row lights col2 -> screen x=4, y=12.
				{4, 12, 255, 255, 255, 255},
				// Gap between lines (y=10) stays transparent at a glyph column.
				{5, 10, 0, 0, 0, 0},
			},
		})
}

func TestGolden_RectWithBorder(t *testing.T) {
	runGolden(t,
		goldenTest{
			name:   "rect_with_top_border",
			width:  12,
			height: 12,
			registry: func() *styles.Registry {
				reg := styles.NewRegistry()
				reg.Register("box", styles.WithBackground(styles.NewColor(50, 50, 50, 255)))
				return reg
			},
			ops: []layout.DrawOp{
				{Kind: layout.DrawOpRect, Style: "box", Rect: rectF(1, 1, 10, 10), Z: 0},
				{Kind: layout.DrawOpBorder, Style: "box", Rect: rectF(1, 1, 10, 1), Z: 1, Data: layout.BorderDesc{Top: 1}},
			},
			checks: []pixelCheck{
				// Top border line (y=1)
				{5, 1, 50, 50, 50, 255},
				// Inside fill (y=6)
				{6, 6, 50, 50, 50, 255},
				// Outside rect (0,0) should be transparent
				{0, 0, 0, 0, 0, 0},
			},
		})
}

func TestGolden_ImageAtOrigin(t *testing.T) {
	pixels := []byte{
		255, 0, 0, 255, 0, 255, 0, 255,
		0, 0, 255, 255, 255, 255, 255, 255,
	}
	runGolden(t,
		goldenTest{
			name:   "image_2x2_at_origin_4x4",
			width:  4,
			height: 4,
			ops: []layout.DrawOp{
				{Kind: layout.DrawOpImage, Rect: rectF(0, 0, 4, 4), Z: 0, Data: layout.ImageData{Pixels: pixels, Width: 2, Height: 2}},
			},
			checks: []pixelCheck{
				// (0,0) maps to source (0,0) = red
				{0, 0, 255, 0, 0, 255},
				// (2,0) maps to source (1,0) = green
				{2, 0, 0, 255, 0, 255},
				// (0,2) maps to source (0,1) = blue
				{0, 2, 0, 0, 255, 255},
				// (2,2) maps to source (1,1) = white
				{2, 2, 255, 255, 255, 255},
			},
		})
}

func TestGolden_ClipRegion(t *testing.T) {
	runGolden(t,
		goldenTest{
			name:   "clip_region_fill",
			width:  10,
			height: 10,
			registry: func() *styles.Registry {
				reg := styles.NewRegistry()
				reg.Register("g", styles.WithBackground(styles.NewColor(0, 255, 0, 255)))
				return reg
			},
			ops: []layout.DrawOp{
				{Kind: layout.DrawOpClip, Rect: rectF(2, 2, 6, 6), Z: 0},
				{Kind: layout.DrawOpRect, Style: "g", Rect: rectF(0, 0, 10, 10), Z: 0},
			},
			checks: []pixelCheck{
				// Inside clip (5,5): green
				{5, 5, 0, 255, 0, 255},
				// Outside clip (0,0): transparent
				{0, 0, 0, 0, 0, 0},
				// Outside clip (9,9): transparent
				{9, 9, 0, 0, 0, 0},
				// On clip edge (2,2): green
				{2, 2, 0, 255, 0, 255},
			},
		})
}

func TestGolden_OverlappingTextOnRect(t *testing.T) {
	runGolden(t,
		goldenTest{
			name:   "text_over_rect",
			width:  16,
			height: 16,
			registry: func() *styles.Registry {
				reg := styles.NewRegistry()
				reg.Register("bg", styles.WithBackground(styles.NewColor(30, 30, 30, 255)))
				reg.Register("fg", styles.WithForeground(styles.NewColor(0, 255, 255, 255)))
				return reg
			},
			fontProv: font.BitmapProvider(),
			ops: []layout.DrawOp{
				{Kind: layout.DrawOpRect, Style: "bg", Rect: rectF(0, 0, 16, 16), Z: 0},
				{Kind: layout.DrawOpText, Style: "fg", Rect: rectF(4, 4, 10, 10), Z: 1, Data: "A"},
			},
			checks: []pixelCheck{
				// Background pixel
				{0, 0, 30, 30, 30, 255},
				// Text pixel (capital A at x=4,y=4 has filled pixels)
				// A glyph's first row: 0x38 = 00111000, so pixels 2,3,4 of row 0
				// Row 0 is y=4 (baseline-ascent=4-6=-2, but BearingY=6 so drawY=4+6-6=4)
				// Actually: baseline = y + Ascent = 4 + 6 = 10
				// drawY = baseline - BearingY = 10 - 6 = 4
				// drawX = x + BearingX = 4 + 0 = 4
				// pixel (6,4) should be filled since row 0 byte = 0x38, bit 2 (0x80>>2=0x20=00100000)
				// Actually 0x38 = 00111000, MSB first: pixel 0=0, pixel1=0, pixel2=1, pixel3=1, pixel4=1, pixel5=0, pixel6=0, pixel7=0
				{6, 4, 0, 255, 255, 255},
			},
		})
}

func TestGolden_EmptyFrame(t *testing.T) {
	runGolden(t,
		goldenTest{
			name:   "empty_no_ops",
			width:  5,
			height: 5,
			ops:    nil,
			checks: []pixelCheck{
				{0, 0, 0, 0, 0, 0},
				{4, 4, 0, 0, 0, 0},
			},
		})
}

func TestGolden_MultipleClips(t *testing.T) {
	runGolden(t,
		goldenTest{
			name:   "multiple_clips",
			width:  16,
			height: 16,
			registry: func() *styles.Registry {
				reg := styles.NewRegistry()
				reg.Register("b", styles.WithBackground(styles.NewColor(0, 0, 255, 255)))
				return reg
			},
			ops: []layout.DrawOp{
				{Kind: layout.DrawOpClip, Rect: rectF(0, 0, 10, 10), Z: 0},
				// inner clip tighter than outer
				{Kind: layout.DrawOpClip, Rect: rectF(5, 5, 5, 5), Z: 0},
				{Kind: layout.DrawOpRect, Style: "b", Rect: rectF(0, 0, 16, 16), Z: 0},
			},
			checks: []pixelCheck{
				{7, 7, 0, 0, 255, 255}, // inside both clips
				{2, 2, 0, 0, 0, 0},     // inside outer, outside inner
			},
		})
}

// ---------------------------------------------------------------------------
// PNG snapshot golden tests — render, encode to PNG, decode back, and
// compare pixel digests for deterministic consistency.
// ---------------------------------------------------------------------------

func TestGolden_PNGSnapshotSimple(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("red", styles.WithBackground(styles.NewColor(255, 0, 0, 255)))
	r := NewRasterizer(reg, nil)

	ops := []layout.DrawOp{
		{Kind: layout.DrawOpRect, Style: "red", Rect: rectF(0, 0, 8, 8), Z: 0},
	}
	buf := r.Snapshot(8, 8, ops)

	pngData, err := EncodePNG(buf)
	if err != nil {
		t.Fatalf("EncodePNG: %v", err)
	}

	decoded, err := DecodePNG(pngData)
	if err != nil {
		t.Fatalf("DecodePNG: %v", err)
	}

	digest := Digest(decoded)
	if digest == "" || digest == "nil" {
		t.Fatalf("unexpected digest: %s", digest)
	}

	// Round-trip through PNG must produce identical pixels.
	if !Equal(buf, decoded) {
		t.Error("PNG round-trip produces different pixels")
	}

	// Determinism: second encode gives same digest.
	pngData2, _ := EncodePNG(buf)
	decoded2, _ := DecodePNG(pngData2)
	digest2 := Digest(decoded2)
	if digest != digest2 {
		t.Error("PNG golden digest is not deterministic")
	}
}

func TestGolden_PNGSnapshotComposite(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("bg", styles.WithBackground(styles.NewColor(30, 30, 30, 255)))
	reg.Register("fg", styles.WithForeground(styles.NewColor(0, 255, 255, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())

	ops := []layout.DrawOp{
		{Kind: layout.DrawOpRect, Style: "bg", Rect: rectF(0, 0, 16, 16), Z: 0},
		{Kind: layout.DrawOpText, Style: "fg", Rect: rectF(4, 4, 10, 10), Z: 1, Data: "A"},
	}
	buf := r.Snapshot(16, 16, ops)

	pngData, err := EncodePNG(buf)
	if err != nil {
		t.Fatalf("EncodePNG: %v", err)
	}

	decoded, err := DecodePNG(pngData)
	if err != nil {
		t.Fatalf("DecodePNG: %v", err)
	}

	if !Equal(buf, decoded) {
		t.Error("composite PNG round-trip produces different pixels")
	}

	// Save to temp file and re-load for file-based golden path.
	dir := t.TempDir()
	path := dir + "/golden_composite.png"
	if err := SavePNG(buf, path); err != nil {
		t.Fatalf("SavePNG: %v", err)
	}

	loaded, err := LoadPNG(path)
	if err != nil {
		t.Fatalf("LoadPNG: %v", err)
	}

	if !Equal(buf, loaded) {
		t.Error("save/load golden file produces different pixels")
	}
}

func TestGolden_PNGSnapshotOverwrites(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("a", styles.WithBackground(styles.NewColor(100, 0, 0, 255)))
	r := NewRasterizer(reg, nil)

	opsA := []layout.DrawOp{
		{Kind: layout.DrawOpRect, Style: "a", Rect: rectF(0, 0, 4, 4), Z: 0},
	}
	bufA := r.Snapshot(4, 4, opsA)

	dir := t.TempDir()
	path := dir + "/golden_overwrite.png"

	// Write first snapshot.
	if err := SavePNG(bufA, path); err != nil {
		t.Fatalf("SavePNG first: %v", err)
	}

	// Write different snapshot over same path.
	reg2 := styles.NewRegistry()
	reg2.Register("b", styles.WithBackground(styles.NewColor(0, 100, 0, 255)))
	r2 := NewRasterizer(reg2, nil)
	opsB := []layout.DrawOp{
		{Kind: layout.DrawOpRect, Style: "b", Rect: rectF(0, 0, 4, 4), Z: 0},
	}
	bufB := r2.Snapshot(4, 4, opsB)
	if err := SavePNG(bufB, path); err != nil {
		t.Fatalf("SavePNG second: %v", err)
	}

	loaded, err := LoadPNG(path)
	if err != nil {
		t.Fatalf("LoadPNG: %v", err)
	}

	if !Equal(bufB, loaded) {
		t.Error("after overwrite, loaded file contains second snapshot pixels")
	}
	if Equal(bufA, loaded) {
		t.Error("after overwrite, loaded file should NOT match first snapshot")
	}
}

func runGolden(t *testing.T, gt goldenTest) {
	t.Helper()
	t.Run(gt.name, func(t *testing.T) {
		t.Helper()

		var reg *styles.Registry
		if gt.registry != nil {
			reg = gt.registry()
		}

		r := NewRasterizer(reg, gt.fontProv)
		buf := adapter.NewPixelBuffer(gt.width, gt.height)

		r.Rasterize(buf, gt.ops)

		for _, ch := range gt.checks {
			if ch.x < 0 || ch.x >= gt.width || ch.y < 0 || ch.y >= gt.height {
				t.Fatalf("check (%d,%d) out of bounds for %dx%d buffer", ch.x, ch.y, gt.width, gt.height)
			}
			idx := (ch.y*gt.width + ch.x) * 4
			gotR, gotG, gotB, gotA := buf.Pixels[idx+0], buf.Pixels[idx+1], buf.Pixels[idx+2], buf.Pixels[idx+3]
			if gotR != ch.r || gotG != ch.g || gotB != ch.b || gotA != ch.a {
				t.Errorf("pixel (%d,%d) = [%d,%d,%d,%d], want [%d,%d,%d,%d]",
					ch.x, ch.y, gotR, gotG, gotB, gotA, ch.r, ch.g, ch.b, ch.a)
			}
		}
	})
}
