package headless

import (
	"errors"
	"image"
	"testing"

	adapter "toolkit/adapter/headless"
	"toolkit/flex"
	"toolkit/font"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/styles"
)

// ---------------------------------------------------------------------------
// Rect fill tests
// ---------------------------------------------------------------------------

func TestRasterize_FillRect(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("red-box", styles.WithBackground(styles.NewColor(255, 0, 0, 255)))
	r := NewRasterizer(reg, nil)

	buf := adapter.NewPixelBuffer(10, 10)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpRect,
			Style: "red-box",
			Rect:  rectF(0, 0, 10, 10),
			Z:     0,
		},
	}
	r.Rasterize(buf, ops)

	// Every pixel should be fully red opaque.
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			idx := (y*10 + x) * 4
			if buf.Pixels[idx+0] != 255 || buf.Pixels[idx+1] != 0 || buf.Pixels[idx+2] != 0 || buf.Pixels[idx+3] != 255 {
				t.Errorf("pixel (%d,%d) = [%d,%d,%d,%d], want [255,0,0,255]",
					x, y, buf.Pixels[idx+0], buf.Pixels[idx+1], buf.Pixels[idx+2], buf.Pixels[idx+3])
				return
			}
		}
	}
}

func TestRasterize_PartialFillRect(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("blue", styles.WithBackground(styles.NewColor(0, 0, 255, 255)))
	r := NewRasterizer(reg, nil)

	buf := adapter.NewPixelBuffer(20, 20)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpRect,
			Style: "blue",
			Rect:  rectF(5, 5, 10, 10),
			Z:     0,
		},
	}
	r.Rasterize(buf, ops)

	// Center (10,10) should be blue.
	idx := (10*20 + 10) * 4
	if buf.Pixels[idx+0] != 0 || buf.Pixels[idx+1] != 0 || buf.Pixels[idx+2] != 255 || buf.Pixels[idx+3] != 255 {
		t.Errorf("center pixel = [%d,%d,%d,%d], want [0,0,255,255]",
			buf.Pixels[idx+0], buf.Pixels[idx+1], buf.Pixels[idx+2], buf.Pixels[idx+3])
	}
	// Corner (0,0) should be transparent (unchanged).
	if buf.Pixels[0] != 0 || buf.Pixels[1] != 0 || buf.Pixels[2] != 0 || buf.Pixels[3] != 0 {
		t.Errorf("corner pixel should be transparent, got [%d,%d,%d,%d]",
			buf.Pixels[0], buf.Pixels[1], buf.Pixels[2], buf.Pixels[3])
	}
}

func TestRasterize_RoundedGradientBorderAndShadow(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("polished",
		styles.WithVerticalGradient(styles.NewColor(60, 70, 80, 255), styles.NewColor(30, 40, 50, 255)),
		styles.WithRadius(4),
		styles.WithBorder(styles.NewColor(120, 200, 255, 255), 1),
		styles.WithShadow(1, 2, 4, styles.NewColor(0, 0, 0, 120)),
	)
	r := NewRasterizer(reg, nil)

	buf := adapter.NewPixelBuffer(20, 20)
	ops := []layout.DrawOp{{Kind: layout.DrawOpRect, Style: "polished", Rect: rectF(4, 4, 10, 8), Z: 0}}
	r.Rasterize(buf, ops)

	borderIdx := (4*20 + 8) * 4
	if buf.Pixels[borderIdx+0] != 120 || buf.Pixels[borderIdx+1] != 200 || buf.Pixels[borderIdx+2] != 255 || buf.Pixels[borderIdx+3] != 255 {
		t.Fatalf("border pixel = [%d,%d,%d,%d], want [120,200,255,255]", buf.Pixels[borderIdx], buf.Pixels[borderIdx+1], buf.Pixels[borderIdx+2], buf.Pixels[borderIdx+3])
	}
	topIdx := (6*20 + 8) * 4
	bottomIdx := (10*20 + 8) * 4
	if buf.Pixels[topIdx+0] <= buf.Pixels[bottomIdx+0] {
		t.Fatalf("gradient did not darken downward: top red=%d bottom red=%d", buf.Pixels[topIdx], buf.Pixels[bottomIdx])
	}
	shadowIdx := (13*20 + 8) * 4
	if buf.Pixels[shadowIdx+3] == 0 {
		t.Fatal("expected visible shadow alpha below rect")
	}
}

func TestRasterize_LinearGradientRightWithThreeStops(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("gradient",
		styles.WithLinearGradient(styles.GradientRight,
			styles.NewColor(10, 0, 0, 255),
			styles.NewColor(0, 20, 0, 255),
			styles.NewColor(0, 0, 30, 255),
		),
	)
	r := NewRasterizer(reg, nil)

	buf := adapter.NewPixelBuffer(5, 3)
	r.Rasterize(buf, []layout.DrawOp{{Kind: layout.DrawOpRect, Style: "gradient", Rect: rectF(0, 0, 5, 3), Z: 0}})

	leftIdx := (1*5 + 0) * 4
	midIdx := (1*5 + 2) * 4
	rightIdx := (1*5 + 4) * 4
	if buf.Pixels[leftIdx+0] != 10 || buf.Pixels[leftIdx+1] != 0 || buf.Pixels[leftIdx+2] != 0 {
		t.Fatalf("left pixel = [%d,%d,%d], want [10,0,0]", buf.Pixels[leftIdx], buf.Pixels[leftIdx+1], buf.Pixels[leftIdx+2])
	}
	if buf.Pixels[midIdx+0] != 0 || buf.Pixels[midIdx+1] != 20 || buf.Pixels[midIdx+2] != 0 {
		t.Fatalf("middle pixel = [%d,%d,%d], want [0,20,0]", buf.Pixels[midIdx], buf.Pixels[midIdx+1], buf.Pixels[midIdx+2])
	}
	if buf.Pixels[rightIdx+0] != 0 || buf.Pixels[rightIdx+1] != 0 || buf.Pixels[rightIdx+2] != 30 {
		t.Fatalf("right pixel = [%d,%d,%d], want [0,0,30]", buf.Pixels[rightIdx], buf.Pixels[rightIdx+1], buf.Pixels[rightIdx+2])
	}
}

func TestRasterize_RoundedRectCutsCorner(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("rounded", styles.WithBackground(styles.NewColor(255, 0, 0, 255)), styles.WithRadius(5))
	r := NewRasterizer(reg, nil)

	buf := adapter.NewPixelBuffer(12, 12)
	ops := []layout.DrawOp{{Kind: layout.DrawOpRect, Style: "rounded", Rect: rectF(1, 1, 10, 10), Z: 0}}
	r.Rasterize(buf, ops)

	cornerIdx := (1*12 + 1) * 4
	if buf.Pixels[cornerIdx+3] != 0 {
		t.Fatalf("rounded corner alpha = %d, want 0", buf.Pixels[cornerIdx+3])
	}
	centerIdx := (6*12 + 6) * 4
	if buf.Pixels[centerIdx] != 255 || buf.Pixels[centerIdx+3] != 255 {
		t.Fatalf("center pixel = [%d,%d,%d,%d], want red", buf.Pixels[centerIdx], buf.Pixels[centerIdx+1], buf.Pixels[centerIdx+2], buf.Pixels[centerIdx+3])
	}
}

func TestRasterize_RoundedRectAntialiasesCornerAndKeepsStraightEdgeCrisp(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("rounded", styles.WithBackground(styles.NewColor(255, 0, 0, 255)), styles.WithRadius(4))
	r := NewRasterizer(reg, nil)

	buf := adapter.NewPixelBuffer(10, 10)
	r.Rasterize(buf, []layout.DrawOp{{Kind: layout.DrawOpRect, Style: "rounded", Rect: rectF(1, 1, 8, 8), Z: 0}})

	if alpha := pixelAlpha(buf, 5, 1); alpha != 255 {
		t.Fatalf("top straight edge alpha = %d, want 255", alpha)
	}
	if !hasPartialAlpha(buf, image.Rect(1, 1, 5, 5)) {
		t.Fatal("rounded fill corner has no partial alpha pixels; want antialiased edge")
	}
}

func TestRasterize_RoundedBorderAntialiasesCornerAndKeepsStraightEdgeCrisp(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("rounded", styles.WithRadius(4), styles.WithBorder(styles.NewColor(255, 255, 255, 255), 1))
	r := NewRasterizer(reg, nil)

	buf := adapter.NewPixelBuffer(10, 10)
	r.Rasterize(buf, []layout.DrawOp{{Kind: layout.DrawOpRect, Style: "rounded", Rect: rectF(1, 1, 8, 8), Z: 0}})

	if alpha := pixelAlpha(buf, 5, 1); alpha != 255 {
		t.Fatalf("top border straight edge alpha = %d, want 255", alpha)
	}
	if !hasPartialAlpha(buf, image.Rect(1, 1, 5, 5)) {
		t.Fatal("rounded border corner has no partial alpha pixels; want antialiased edge")
	}
}

func TestRasterize_RoundedLayoutBorderKeepsCornerCut(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("rounded", styles.WithBackground(styles.NewColor(255, 0, 0, 255)), styles.WithRadius(5))
	r := NewRasterizer(reg, nil)

	ops := layout.BuildDrawOps([]layout.PositionedNode{
		{
			Node: render.RenderNode{Kind: render.KindView, Style: "rounded"},
			Rect: flex.Rect{X: 1, Y: 1, Width: 10, Height: 10},
			Z:    0,
		},
	})
	buf := adapter.NewPixelBuffer(12, 12)
	r.Rasterize(buf, ops)

	cornerIdx := (1*12 + 1) * 4
	if buf.Pixels[cornerIdx+3] != 0 {
		t.Fatalf("rounded layout border corner alpha = %d, want 0", buf.Pixels[cornerIdx+3])
	}
}

func TestRasterize_FillRectNoStyle(t *testing.T) {
	r := NewRasterizer(nil, nil)
	buf := adapter.NewPixelBuffer(10, 10)
	ops := []layout.DrawOp{
		{
			Kind: layout.DrawOpRect,
			Rect: rectF(0, 0, 10, 10),
			Z:    0,
		},
	}
	r.Rasterize(buf, ops)

	// No style — rect should not be drawn (all transparent).
	for i := 0; i < len(buf.Pixels); i++ {
		if buf.Pixels[i] != 0 {
			t.Errorf("pixel[%d] = %d, want 0 (transparent)", i, buf.Pixels[i])
			return
		}
	}
}

func TestRasterize_FillRectClipsToBuffer(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("green", styles.WithBackground(styles.NewColor(0, 255, 0, 255)))
	r := NewRasterizer(reg, nil)

	buf := adapter.NewPixelBuffer(5, 5)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpRect,
			Style: "green",
			Rect:  rectF(-5, -5, 20, 20), // extends beyond buffer
			Z:     0,
		},
	}
	r.Rasterize(buf, ops)

	// All pixels should be green (filled because clip to buffer).
	for y := 0; y < 5; y++ {
		for x := 0; x < 5; x++ {
			idx := (y*5 + x) * 4
			if buf.Pixels[idx+0] != 0 || buf.Pixels[idx+1] != 255 || buf.Pixels[idx+2] != 0 || buf.Pixels[idx+3] != 255 {
				t.Errorf("pixel (%d,%d) = [%d,%d,%d,%d], want [0,255,0,255]",
					x, y, buf.Pixels[idx+0], buf.Pixels[idx+1], buf.Pixels[idx+2], buf.Pixels[idx+3])
				return
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Border tests
// ---------------------------------------------------------------------------

func TestRasterize_Border(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("bordered", styles.WithBackground(styles.NewColor(100, 100, 100, 255)))
	r := NewRasterizer(reg, nil)

	buf := adapter.NewPixelBuffer(10, 10)
	// Simulate a top border: a 1px tall strip at y=0, width 10.
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpBorder,
			Style: "bordered",
			Rect:  rectF(0, 0, 10, 1),
			Z:     0,
			Data:  layout.BorderDesc{Top: 1},
		},
	}
	r.Rasterize(buf, ops)

	// The 1px top border should be filled with the style's background.
	for x := 0; x < 10; x++ {
		idx := x * 4 // row 0, col x
		if buf.Pixels[idx+0] != 100 || buf.Pixels[idx+1] != 100 || buf.Pixels[idx+2] != 100 || buf.Pixels[idx+3] != 255 {
			t.Errorf("border pixel at x=%d = [%d,%d,%d,%d], want [100,100,100,255]",
				x, buf.Pixels[idx+0], buf.Pixels[idx+1], buf.Pixels[idx+2], buf.Pixels[idx+3])
			return
		}
	}
}

func TestRasterize_BorderFallsBackToFG(t *testing.T) {
	reg := styles.NewRegistry()
	// Register a style with foreground but no background.
	reg.Register("fg-border", styles.WithForeground(styles.NewColor(200, 200, 0, 255)))
	r := NewRasterizer(reg, nil)

	buf := adapter.NewPixelBuffer(5, 5)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpBorder,
			Style: "fg-border",
			Rect:  rectF(0, 0, 5, 1),
			Z:     0,
		},
	}
	r.Rasterize(buf, ops)

	idx := 0 // first pixel
	if buf.Pixels[idx+0] != 200 || buf.Pixels[idx+1] != 200 || buf.Pixels[idx+2] != 0 || buf.Pixels[idx+3] != 255 {
		t.Errorf("border pixel = [%d,%d,%d,%d], want [200,200,0,255]",
			buf.Pixels[idx+0], buf.Pixels[idx+1], buf.Pixels[idx+2], buf.Pixels[idx+3])
	}
}

func TestRasterize_BorderDefaultColor(t *testing.T) {
	// No style registry at all — border should use default gray.
	r := NewRasterizer(nil, nil)
	buf := adapter.NewPixelBuffer(4, 4)
	ops := []layout.DrawOp{
		{
			Kind: layout.DrawOpBorder,
			Rect: rectF(0, 0, 4, 1),
			Z:    0,
		},
	}
	r.Rasterize(buf, ops)

	idx := 0
	if buf.Pixels[idx+0] != 128 || buf.Pixels[idx+1] != 128 || buf.Pixels[idx+2] != 128 || buf.Pixels[idx+3] != 255 {
		t.Errorf("border pixel = [%d,%d,%d,%d], want [128,128,128,255]",
			buf.Pixels[idx+0], buf.Pixels[idx+1], buf.Pixels[idx+2], buf.Pixels[idx+3])
	}
}

// ---------------------------------------------------------------------------
// Clip tests
// ---------------------------------------------------------------------------

func TestRasterize_ClipRect(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("red", styles.WithBackground(styles.NewColor(255, 0, 0, 255)))
	r := NewRasterizer(reg, nil)

	buf := adapter.NewPixelBuffer(10, 10)
	ops := []layout.DrawOp{
		// Push clip to top-left 5x5 quadrant.
		{Kind: layout.DrawOpClip, Rect: rectF(0, 0, 5, 5), Z: 0},
		// Fill entire buffer red — should only paint inside clip.
		{
			Kind:  layout.DrawOpRect,
			Style: "red",
			Rect:  rectF(0, 0, 10, 10),
			Z:     0,
		},
	}
	r.Rasterize(buf, ops)

	// (3,3) inside clip: should be red.
	idxIn := (3*10 + 3) * 4
	if buf.Pixels[idxIn+0] != 255 || buf.Pixels[idxIn+3] != 255 {
		t.Errorf("inside clip pixel = [%d,%d,%d,%d], want red opaque",
			buf.Pixels[idxIn+0], buf.Pixels[idxIn+1], buf.Pixels[idxIn+2], buf.Pixels[idxIn+3])
	}
	// (7,7) outside clip: should be transparent.
	idxOut := (7*10 + 7) * 4
	if buf.Pixels[idxOut+0] != 0 || buf.Pixels[idxOut+1] != 0 || buf.Pixels[idxOut+2] != 0 || buf.Pixels[idxOut+3] != 0 {
		t.Errorf("outside clip pixel = [%d,%d,%d,%d], want transparent",
			buf.Pixels[idxOut+0], buf.Pixels[idxOut+1], buf.Pixels[idxOut+2], buf.Pixels[idxOut+3])
	}
}

func TestRasterize_ClipNested(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("blue", styles.WithBackground(styles.NewColor(0, 0, 255, 255)))
	r := NewRasterizer(reg, nil)

	buf := adapter.NewPixelBuffer(20, 20)
	ops := []layout.DrawOp{
		{Kind: layout.DrawOpClip, Rect: rectF(0, 0, 15, 15), Z: 0},
		{Kind: layout.DrawOpClip, Rect: rectF(5, 5, 10, 10), Z: 0},
		// Fill whole buffer blue — should only fill intersection of clips.
		{
			Kind:  layout.DrawOpRect,
			Style: "blue",
			Rect:  rectF(0, 0, 20, 20),
			Z:     0,
		},
	}
	r.Rasterize(buf, ops)

	// (10,10) inside both clips: should be blue.
	idxIn := (10*20 + 10) * 4
	if buf.Pixels[idxIn+0] != 0 || buf.Pixels[idxIn+1] != 0 || buf.Pixels[idxIn+2] != 255 || buf.Pixels[idxIn+3] != 255 {
		t.Errorf("inside nested clip pixel = [%d,%d,%d,%d], want blue opaque",
			buf.Pixels[idxIn+0], buf.Pixels[idxIn+1], buf.Pixels[idxIn+2], buf.Pixels[idxIn+3])
	}
	// (2,2) inside outer clip but outside inner: should be transparent.
	idxOut := (2*20 + 2) * 4
	if buf.Pixels[idxOut+0] != 0 || buf.Pixels[idxOut+1] != 0 || buf.Pixels[idxOut+2] != 0 || buf.Pixels[idxOut+3] != 0 {
		t.Errorf("outside inner clip pixel = [%d,%d,%d,%d], want transparent",
			buf.Pixels[idxOut+0], buf.Pixels[idxOut+1], buf.Pixels[idxOut+2], buf.Pixels[idxOut+3])
	}
}

func TestRasterize_ClipPop(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("green", styles.WithBackground(styles.NewColor(0, 255, 0, 255)))
	r := NewRasterizer(reg, nil)

	buf := adapter.NewPixelBuffer(10, 10)
	ops := []layout.DrawOp{
		{Kind: layout.DrawOpClip, Rect: rectF(0, 0, 3, 3), Z: 0},
		// Fill inside clip
		{
			Kind:  layout.DrawOpRect,
			Style: "green",
			Rect:  rectF(0, 0, 10, 10),
			Z:     0,
		},
		{Kind: layout.DrawOpClipPop, Z: 0},
		// Fill entire buffer — should fill everything after clip is popped.
		{
			Kind:  layout.DrawOpRect,
			Style: "green",
			Rect:  rectF(0, 0, 10, 10),
			Z:     0,
		},
	}
	r.Rasterize(buf, ops)

	// All pixels should now be green.
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			idx := (y*10 + x) * 4
			if buf.Pixels[idx+0] != 0 || buf.Pixels[idx+1] != 255 || buf.Pixels[idx+2] != 0 || buf.Pixels[idx+3] != 255 {
				t.Errorf("pixel (%d,%d) after clip pop = [%d,%d,%d,%d], want green opaque",
					x, y, buf.Pixels[idx+0], buf.Pixels[idx+1], buf.Pixels[idx+2], buf.Pixels[idx+3])
				return
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Bitmap text tests
// ---------------------------------------------------------------------------

func TestRasterize_Text(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("text", styles.WithForeground(styles.NewColor(0, 255, 0, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())

	buf := adapter.NewPixelBuffer(20, 20)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "text",
			Rect:  rectF(2, 4, 50, 12),
			Z:     0,
			Data:  "A", // capital A should have non-zero pixels
		},
	}
	r.Rasterize(buf, ops)

	// Capital A has a filled pixel pattern. Check that at least some
	// pixels in the glyph area are green.
	found := false
	for y := 4; y < 4+8 && y < buf.Height; y++ {
		for x := 2; x < 2+8 && x < buf.Width; x++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+1] == 255 { // green channel
				found = true
				break
			}
		}
	}
	if !found {
		t.Error("no green text pixels found — glyph 'A' should have filled pixels")
	}
}

type aliasedFontProvider struct{}

type flappingFontProvider struct {
	calls int
}

func (p *flappingFontProvider) Available() []string {
	p.calls++
	if p.calls%2 == 0 {
		return []string{"zeta", "alpha"}
	}
	return []string{"alpha", "zeta"}
}

func (p *flappingFontProvider) Face(string, float64) (font.Face, error) {
	return font.BitmapProvider().Face("bitmap", 12)
}

func (aliasedFontProvider) Available() []string {
	return []string{"dejavu sans"}
}

func (aliasedFontProvider) Face(name string, size float64) (font.Face, error) {
	if name != "dejavu sans" {
		return nil, errors.New("unexpected font family")
	}
	return font.BitmapProvider().Face("bitmap", size)
}

func TestResolveFontUsesStableFallbackOrder(t *testing.T) {
	provider := &flappingFontProvider{}
	r := NewRasterizer(nil, provider)

	for i := 0; i < 4; i++ {
		family, _ := r.resolveFont("")
		if family != "alpha" {
			t.Fatalf("fallback family = %q, want alpha", family)
		}
	}
}

func TestRasterize_TextFallsBackToAvailableProviderFont(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("text", styles.WithForeground(styles.NewColor(0, 255, 0, 255)))
	r := NewRasterizer(reg, aliasedFontProvider{})

	buf := adapter.NewPixelBuffer(20, 20)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "text",
			Rect:  rectF(2, 4, 50, 12),
			Z:     0,
			Data:  "A",
		},
	}
	r.Rasterize(buf, ops)

	found := false
	for _, v := range buf.Pixels {
		if v == 255 {
			found = true
			break
		}
	}
	if !found {
		t.Error("no text pixels found with provider font fallback")
	}
}

func TestRasterize_TextEmptyString(t *testing.T) {
	r := NewRasterizer(nil, font.BitmapProvider())
	buf := adapter.NewPixelBuffer(10, 10)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "",
			Rect:  rectF(0, 0, 10, 10),
			Z:     0,
			Data:  "",
		},
	}
	r.Rasterize(buf, ops)

	// Should not panic, buffer should remain transparent.
	for _, v := range buf.Pixels {
		if v != 0 {
			t.Errorf("pixel = %d, want 0", v)
			return
		}
	}
}

func TestRasterize_TextVerticallyCentersInTallRect(t *testing.T) {
	r := NewRasterizer(nil, font.BitmapProvider())
	buf := adapter.NewPixelBuffer(20, 20)
	ops := []layout.DrawOp{
		{
			Kind: layout.DrawOpText,
			Rect: rectF(0, 0, 20, 16),
			Z:    0,
			Data: "A",
		},
	}
	r.Rasterize(buf, ops)

	if alpha := pixelAlpha(buf, 2, 0); alpha != 0 {
		t.Fatalf("top text pixel alpha = %d, want 0", alpha)
	}
	if alpha := pixelAlpha(buf, 2, 3); alpha != 255 {
		t.Fatalf("centered text pixel alpha = %d, want 255", alpha)
	}
}

func TestRasterize_TextKeepsTopOriginWhenRectMatchesLineHeight(t *testing.T) {
	r := NewRasterizer(nil, font.BitmapProvider())
	buf := adapter.NewPixelBuffer(20, 20)
	ops := []layout.DrawOp{
		{
			Kind: layout.DrawOpText,
			Rect: rectF(0, 0, 20, 10),
			Z:    0,
			Data: "A",
		},
	}
	r.Rasterize(buf, ops)

	if alpha := pixelAlpha(buf, 2, 0); alpha != 255 {
		t.Fatalf("top-origin text pixel alpha = %d, want 255", alpha)
	}
}

func TestRasterize_TextDefaultDoesNotWrap(t *testing.T) {
	r := NewRasterizer(nil, font.BitmapProvider())
	buf := adapter.NewPixelBuffer(20, 24)
	r.Rasterize(buf, []layout.DrawOp{{
		Kind: layout.DrawOpText,
		Rect: rectF(0, 0, 4, 10),
		Z:    0,
		Data: "AB",
	}})

	if hasAlphaInYRange(buf, 10, 20) {
		t.Fatal("default text rendered a second line; nowrap must remain default")
	}
}

func TestRasterize_TextWrapStyleWrapsWithinWidth(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("wrap",
		styles.WithForeground(styles.NewColor(255, 255, 255, 255)),
		styles.WithTextWrap(styles.TextWrapWrap),
	)
	r := NewRasterizer(reg, font.BitmapProvider())
	buf := adapter.NewPixelBuffer(20, 24)
	r.Rasterize(buf, []layout.DrawOp{{
		Kind:  layout.DrawOpText,
		Style: "wrap",
		Rect:  rectF(0, 0, 4, 20),
		Z:     0,
		Data:  "AB",
	}})

	if !hasAlphaInYRange(buf, 10, 20) {
		t.Fatal("wrapped text did not render a second line")
	}
}

func TestWrapTextLinesBreaksLongWordsAndPreservesParagraphs(t *testing.T) {
	face, err := font.BitmapProvider().Face("bitmap", 12)
	if err != nil {
		t.Fatalf("bitmap face: %v", err)
	}
	lines := wrapTextLines(face, "AB\nCD", 4)
	want := []string{"A", "B", "C", "D"}
	if len(lines) != len(want) {
		t.Fatalf("lines = %#v, want %#v", lines, want)
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Fatalf("lines = %#v, want %#v", lines, want)
		}
	}
}

func TestRasterize_TextDefaultFG(t *testing.T) {
	// No style registry — text should use default white foreground.
	r := NewRasterizer(nil, font.BitmapProvider())
	buf := adapter.NewPixelBuffer(20, 10)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "",
			Rect:  rectF(0, 0, 20, 10),
			Z:     0,
			Data:  "A",
		},
	}
	r.Rasterize(buf, ops)

	// Capital A has some filled pixels.
	found := false
	for _, v := range buf.Pixels {
		if v == 255 {
			found = true
			break
		}
	}
	if !found {
		t.Error("no white text pixels found")
	}
}

func TestRasterize_TextWithAlphaFG(t *testing.T) {
	reg := styles.NewRegistry()
	// Semi-transparent blue foreground.
	reg.Register("alpha-text", styles.WithForeground(styles.NewColor(0, 0, 255, 128)))
	r := NewRasterizer(reg, font.BitmapProvider())

	buf := adapter.NewPixelBuffer(20, 10)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "alpha-text",
			Rect:  rectF(0, 0, 20, 10),
			Z:     0,
			Data:  "A",
		},
	}
	r.Rasterize(buf, ops)

	// Check that some pixels have alpha blend (not fully opaque).
	foundNonOpaque := false
	for y := 0; y < buf.Height; y++ {
		for x := 0; x < buf.Width; x++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+3] != 0 && buf.Pixels[idx+3] != 255 {
				foundNonOpaque = true
				break
			}
		}
	}
	if !foundNonOpaque {
		t.Error("expected some alpha-blended pixels for semi-transparent text")
	}
}

// ---------------------------------------------------------------------------
// Image tests
// ---------------------------------------------------------------------------

func TestRasterize_Image(t *testing.T) {
	// Create a 4x4 checkerboard image.
	pixels := make([]byte, 4*4*4)
	// (0,0) = red
	pixels[0] = 255
	pixels[1] = 0
	pixels[2] = 0
	pixels[3] = 255
	// (2,2) = blue
	idx := (2*4 + 2) * 4
	pixels[idx+0] = 0
	pixels[idx+1] = 0
	pixels[idx+2] = 255
	pixels[idx+3] = 255

	r := NewRasterizer(nil, nil)
	buf := adapter.NewPixelBuffer(8, 8)
	ops := []layout.DrawOp{
		{
			Kind: layout.DrawOpImage,
			Rect: rectF(0, 0, 8, 8),
			Z:    0,
			Data: layout.ImageData{Pixels: pixels, Width: 4, Height: 4},
		},
	}
	r.Rasterize(buf, ops)

	// (0,0) should be red.
	idx00 := 0
	if buf.Pixels[idx00+0] != 255 || buf.Pixels[idx00+1] != 0 || buf.Pixels[idx00+2] != 0 || buf.Pixels[idx00+3] != 255 {
		t.Errorf("pixel (0,0) = [%d,%d,%d,%d], want [255,0,0,255]",
			buf.Pixels[idx00+0], buf.Pixels[idx00+1], buf.Pixels[idx00+2], buf.Pixels[idx00+3])
	}
	// Center pixel should be blue (from source (2,2) mapped to (4,4) in 8x8).
	idxCenter := (4*8 + 4) * 4
	if buf.Pixels[idxCenter+0] != 0 || buf.Pixels[idxCenter+1] != 0 || buf.Pixels[idxCenter+2] != 255 || buf.Pixels[idxCenter+3] != 255 {
		t.Errorf("pixel (4,4) = [%d,%d,%d,%d], want [0,0,255,255]",
			buf.Pixels[idxCenter+0], buf.Pixels[idxCenter+1], buf.Pixels[idxCenter+2], buf.Pixels[idxCenter+3])
	}
}

func TestRasterize_ImageAlphaBlendsOverExistingPixels(t *testing.T) {
	pixels := []byte{
		0, 0, 0, 0,
		255, 255, 255, 255,
	}

	r := NewRasterizer(nil, nil)
	buf := adapter.NewPixelBuffer(2, 1)
	buf.Pixels[0] = 10
	buf.Pixels[1] = 20
	buf.Pixels[2] = 30
	buf.Pixels[3] = 255
	buf.Pixels[4] = 10
	buf.Pixels[5] = 20
	buf.Pixels[6] = 30
	buf.Pixels[7] = 255
	r.Rasterize(buf, []layout.DrawOp{{
		Kind: layout.DrawOpImage,
		Rect: rectF(0, 0, 2, 1),
		Data: layout.ImageData{Pixels: pixels, Width: 2, Height: 1},
	}})

	if got := buf.Pixels[:4]; got[0] != 10 || got[1] != 20 || got[2] != 30 || got[3] != 255 {
		t.Fatalf("transparent image pixel = [%d,%d,%d,%d], want existing [10,20,30,255]", got[0], got[1], got[2], got[3])
	}
	if got := buf.Pixels[4:8]; got[0] != 255 || got[1] != 255 || got[2] != 255 || got[3] != 255 {
		t.Fatalf("opaque image pixel = [%d,%d,%d,%d], want [255,255,255,255]", got[0], got[1], got[2], got[3])
	}
}

func TestRasterize_ImageMissingData(t *testing.T) {
	r := NewRasterizer(nil, nil)
	buf := adapter.NewPixelBuffer(4, 4)
	ops := []layout.DrawOp{
		{
			Kind: layout.DrawOpImage,
			Rect: rectF(0, 0, 4, 4),
			Z:    0,
			Data: "not-image-data", // wrong type
		},
	}
	r.Rasterize(buf, ops)

	for _, v := range buf.Pixels {
		if v != 0 {
			t.Errorf("pixel = %d, want 0 (transparent)", v)
			return
		}
	}
}

func TestRasterize_ImageEmptyPixels(t *testing.T) {
	r := NewRasterizer(nil, nil)
	buf := adapter.NewPixelBuffer(4, 4)
	ops := []layout.DrawOp{
		{
			Kind: layout.DrawOpImage,
			Rect: rectF(0, 0, 4, 4),
			Z:    0,
			Data: layout.ImageData{},
		},
	}
	r.Rasterize(buf, ops)
	// Should not panic.
}

func TestRasterize_ImageScaledClipped(t *testing.T) {
	pixels := make([]byte, 2*2*4)
	for i := range pixels {
		pixels[i] = 255
	}

	r := NewRasterizer(nil, nil)
	buf := adapter.NewPixelBuffer(4, 4)
	ops := []layout.DrawOp{
		{
			Kind: layout.DrawOpImage,
			Rect: rectF(-2, -2, 8, 8),
			Z:    0,
			Data: layout.ImageData{Pixels: pixels, Width: 2, Height: 2},
		},
	}
	r.Rasterize(buf, ops)

	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			idx := (y*4 + x) * 4
			if buf.Pixels[idx+0] != 255 || buf.Pixels[idx+1] != 255 || buf.Pixels[idx+2] != 255 || buf.Pixels[idx+3] != 255 {
				t.Errorf("pixel (%d,%d) = [%d,%d,%d,%d], want [255,255,255,255]",
					x, y, buf.Pixels[idx+0], buf.Pixels[idx+1], buf.Pixels[idx+2], buf.Pixels[idx+3])
				return
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Integration test: composite scene
// ---------------------------------------------------------------------------

func TestRasterize_CompositeScene(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("bg", styles.WithBackground(styles.NewColor(40, 40, 40, 255)))
	reg.Register("panel", styles.WithBackground(styles.NewColor(200, 200, 200, 255)))
	reg.Register("title", styles.WithForeground(styles.NewColor(255, 255, 255, 255)))
	reg.Register("button", styles.WithBackground(styles.NewColor(0, 120, 200, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())

	buf := adapter.NewPixelBuffer(100, 60)

	ops := []layout.DrawOp{
		// Background fill
		{Kind: layout.DrawOpRect, Style: "bg", Rect: rectF(0, 0, 100, 60), Z: 0},

		// Panel fill
		{Kind: layout.DrawOpRect, Style: "panel", Rect: rectF(10, 10, 80, 40), Z: 1},

		// Title text "Hello"
		{Kind: layout.DrawOpText, Style: "title", Rect: rectF(15, 15, 70, 12), Z: 2, Data: "Hello"},

		// Button fill
		{Kind: layout.DrawOpRect, Style: "button", Rect: rectF(30, 35, 40, 12), Z: 3},

		// Button border top
		{Kind: layout.DrawOpBorder, Style: "button", Rect: rectF(30, 35, 40, 1), Z: 4, Data: layout.BorderDesc{Top: 1}},
	}
	r.Rasterize(buf, ops)

	// (50,30) is inside the panel area, should be panel-colored (200,200,200).
	idxPanel := (30*100 + 50) * 4
	if buf.Pixels[idxPanel+0] != 200 || buf.Pixels[idxPanel+1] != 200 || buf.Pixels[idxPanel+2] != 200 || buf.Pixels[idxPanel+3] != 255 {
		t.Errorf("panel pixel = [%d,%d,%d,%d], want [200,200,200,255]",
			buf.Pixels[idxPanel+0], buf.Pixels[idxPanel+1], buf.Pixels[idxPanel+2], buf.Pixels[idxPanel+3])
	}

	// (50,40) is inside the button area, should be blue-ish (0,120,200).
	idxBtn := (40*100 + 50) * 4
	if buf.Pixels[idxBtn+0] != 0 || buf.Pixels[idxBtn+1] != 120 || buf.Pixels[idxBtn+2] != 200 || buf.Pixels[idxBtn+3] != 255 {
		t.Errorf("button pixel = [%d,%d,%d,%d], want [0,120,200,255]",
			buf.Pixels[idxBtn+0], buf.Pixels[idxBtn+1], buf.Pixels[idxBtn+2], buf.Pixels[idxBtn+3])
	}

	// (0,0) is corner, should be background (40,40,40).
	idxBg := 0
	if buf.Pixels[idxBg+0] != 40 || buf.Pixels[idxBg+1] != 40 || buf.Pixels[idxBg+2] != 40 || buf.Pixels[idxBg+3] != 255 {
		t.Errorf("background pixel = [%d,%d,%d,%d], want [40,40,40,255]",
			buf.Pixels[idxBg+0], buf.Pixels[idxBg+1], buf.Pixels[idxBg+2], buf.Pixels[idxBg+3])
	}

	// Text should have rendered some white pixels.
	textFound := false
	for y := 15; y < 30 && y < buf.Height; y++ {
		for x := 15; x < 85 && x < buf.Width; x++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+0] == 255 && buf.Pixels[idx+1] == 255 && buf.Pixels[idx+2] == 255 {
				textFound = true
				break
			}
		}
	}
	if !textFound {
		t.Error("no white text pixels found in composite scene")
	}
}

// ---------------------------------------------------------------------------
// Determinism test
// ---------------------------------------------------------------------------

func TestRasterize_Deterministic(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("fill", styles.WithBackground(styles.NewColor(100, 100, 100, 200)))
	r := NewRasterizer(reg, font.BitmapProvider())

	ops := []layout.DrawOp{
		{Kind: layout.DrawOpRect, Style: "fill", Rect: rectF(0, 0, 10, 10), Z: 0},
		{Kind: layout.DrawOpText, Style: "", Rect: rectF(1, 1, 8, 8), Z: 1, Data: "X"},
	}

	// Rasterize twice and compare.
	buf1 := adapter.NewPixelBuffer(10, 10)
	r.Rasterize(buf1, ops)

	buf2 := adapter.NewPixelBuffer(10, 10)
	r.Rasterize(buf2, ops)

	if len(buf1.Pixels) != len(buf2.Pixels) {
		t.Fatalf("pixel lengths differ: %d vs %d", len(buf1.Pixels), len(buf2.Pixels))
	}
	for i := range buf1.Pixels {
		if buf1.Pixels[i] != buf2.Pixels[i] {
			t.Errorf("pixel[%d] differs: %d vs %d", i, buf1.Pixels[i], buf2.Pixels[i])
			return
		}
	}
}

// ---------------------------------------------------------------------------
// Nil/edge cases
// ---------------------------------------------------------------------------

func TestRasterize_NilBuffer(t *testing.T) {
	r := NewRasterizer(nil, nil)
	// Should not panic.
	r.Rasterize(nil, nil)
}

func TestRasterize_EmptyOps(t *testing.T) {
	r := NewRasterizer(nil, nil)
	buf := adapter.NewPixelBuffer(5, 5)
	r.Rasterize(buf, nil)
	r.Rasterize(buf, []layout.DrawOp{})
	// Buffer should remain untouched.
	for _, v := range buf.Pixels {
		if v != 0 {
			t.Errorf("pixel = %d, want 0 after empty ops", v)
			return
		}
	}
}

func TestRasterize_OverlappingRects(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("a", styles.WithBackground(styles.NewColor(255, 0, 0, 255))) // red
	reg.Register("b", styles.WithBackground(styles.NewColor(0, 0, 255, 128))) // semi-transparent blue
	r := NewRasterizer(reg, nil)

	buf := adapter.NewPixelBuffer(10, 10)
	ops := []layout.DrawOp{
		{Kind: layout.DrawOpRect, Style: "a", Rect: rectF(0, 0, 10, 10), Z: 0},
		{Kind: layout.DrawOpRect, Style: "b", Rect: rectF(0, 0, 10, 10), Z: 1},
	}
	r.Rasterize(buf, ops)

	// Blue drawn over red. Since blue is semi-transparent, pixel should
	// be a blend: (255*128 + 255*127)/255 = 255, g=0, b=(0*128+255*127)/255 = 127
	// Actually let's check: alpha blend:
	// src=(0,0,255,128), dst=(255,0,0,255)
	// sa=128, da=255
	// oa = 255 - (255-sa)*(255-da)/255 = 255 - 127*0/255 = 255
	// R = (0*128 + 255*127)/255 = 127
	// G = (0*128 + 0*127)/255 = 0
	// B = (255*128 + 0*127)/255 = 128
	idx := 0
	if buf.Pixels[idx+0] != 127 || buf.Pixels[idx+1] != 0 || buf.Pixels[idx+2] != 128 || buf.Pixels[idx+3] != 255 {
		t.Errorf("overlap pixel = [%d,%d,%d,%d], want [127,0,128,255]",
			buf.Pixels[idx+0], buf.Pixels[idx+1], buf.Pixels[idx+2], buf.Pixels[idx+3])
	}
}

func TestRasterize_ClipOnlyNoDraw(t *testing.T) {
	// Clip ops without any draw ops should not panic.
	r := NewRasterizer(nil, nil)
	buf := adapter.NewPixelBuffer(5, 5)
	ops := []layout.DrawOp{
		{Kind: layout.DrawOpClip, Rect: rectF(0, 0, 2, 2), Z: 0},
		{Kind: layout.DrawOpClipPop, Z: 0},
	}
	r.Rasterize(buf, ops)
	// All transparent.
	for _, v := range buf.Pixels {
		if v != 0 {
			t.Errorf("pixel = %d, want 0", v)
			return
		}
	}
}

func TestRasterize_ClipPopOnEmptyStack(t *testing.T) {
	// Pop when clip stack is empty should be a no-op.
	r := NewRasterizer(nil, nil)
	buf := adapter.NewPixelBuffer(5, 5)
	ops := []layout.DrawOp{
		{Kind: layout.DrawOpClipPop, Z: 0},
	}
	r.Rasterize(buf, ops)
	// Should not panic.
}

func TestRasterize_NonStringData(t *testing.T) {
	// Text op with non-string Data should not panic.
	r := NewRasterizer(nil, font.BitmapProvider())
	buf := adapter.NewPixelBuffer(5, 5)
	ops := []layout.DrawOp{
		{
			Kind: layout.DrawOpText,
			Rect: rectF(0, 0, 5, 5),
			Z:    0,
			Data: 42, // int, not string
		},
	}
	r.Rasterize(buf, ops)
}

// ---------------------------------------------------------------------------
// Snapshot convenience test
// ---------------------------------------------------------------------------

func TestSnapshot_ReturnsFilledBuffer(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("green", styles.WithBackground(styles.NewColor(0, 255, 0, 255)))
	r := NewRasterizer(reg, nil)

	ops := []layout.DrawOp{
		{Kind: layout.DrawOpRect, Style: "green", Rect: rectF(0, 0, 5, 5), Z: 0},
	}
	buf := r.Snapshot(5, 5, ops)
	if buf == nil {
		t.Fatal("Snapshot returned nil")
	}
	if buf.Width != 5 || buf.Height != 5 {
		t.Fatalf("Snapshot size: got %dx%d, want 5x5", buf.Width, buf.Height)
	}
	for y := 0; y < 5; y++ {
		for x := 0; x < 5; x++ {
			idx := (y*5 + x) * 4
			if buf.Pixels[idx+0] != 0 || buf.Pixels[idx+1] != 255 || buf.Pixels[idx+2] != 0 || buf.Pixels[idx+3] != 255 {
				t.Errorf("Snapshot pixel (%d,%d) = [%d,%d,%d,%d], want [0,255,0,255]",
					x, y, buf.Pixels[idx+0], buf.Pixels[idx+1], buf.Pixels[idx+2], buf.Pixels[idx+3])
				return
			}
		}
	}
}

func TestSnapshot_CanEncodeToPNG(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("blue", styles.WithBackground(styles.NewColor(0, 0, 255, 255)))
	r := NewRasterizer(reg, nil)

	ops := []layout.DrawOp{
		{Kind: layout.DrawOpRect, Style: "blue", Rect: rectF(0, 0, 10, 10), Z: 0},
	}
	buf := r.Snapshot(10, 10, ops)

	data, err := EncodePNG(buf)
	if err != nil {
		t.Fatalf("EncodePNG from Snapshot: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("EncodePNG returned empty data")
	}

	decoded, err := DecodePNG(data)
	if err != nil {
		t.Fatalf("DecodePNG: %v", err)
	}
	if !Equal(buf, decoded) {
		t.Error("Snapshot -> EncodePNG -> DecodePNG round-trip differs")
	}
}

func TestSnapshot_EmptyOps(t *testing.T) {
	r := NewRasterizer(nil, nil)
	buf := r.Snapshot(5, 5, nil)
	if buf == nil {
		t.Fatal("Snapshot with nil ops returned nil")
	}
	for _, v := range buf.Pixels {
		if v != 0 {
			t.Errorf("pixel = %d, want 0 (transparent)", v)
			return
		}
	}
}

// ---------------------------------------------------------------------------
// Input field tests: placeholder, cursor, selection
// ---------------------------------------------------------------------------

func TestRasterize_InputFieldPlaceholder(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("input", styles.WithForeground(styles.NewColor(200, 200, 200, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())

	buf := adapter.NewPixelBuffer(60, 20)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "input",
			Rect:  rectF(2, 2, 56, 16),
			Z:     0,
			Data: layout.InputFieldData{
				Text:        "",
				Placeholder: "type here",
				HasFocus:    false,
			},
		},
	}
	r.Rasterize(buf, ops)

	// Placeholder should be rendered dimmed (alpha < 255).
	dimmed := false
	for y := 2; y < 18 && y < buf.Height; y++ {
		for x := 2; x < 58 && x < buf.Width; x++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+3] > 0 && buf.Pixels[idx+3] < 255 {
				dimmed = true
				break
			}
		}
		if dimmed {
			break
		}
	}
	if !dimmed {
		t.Error("placeholder text should be dimmed (alpha < 255), but no dimmed pixels found")
	}

	// No cursor bar when not focused (no vertical 1px line).
	// Check that no single-pixel-thin vertical line of full field height is drawn.
	// Allow the glyph pixels to exist, just no cursor bar.
	cursorFound := false
	for x := 2; x < 58; x++ {
		// Check if column x has a vertical line.
		hitCount := 0
		for y := 2; y < 18 && y < buf.Height; y++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+3] > 100 {
				hitCount++
			}
		}
		if hitCount >= 8 {
			cursorFound = true
			break
		}
	}
	if cursorFound {
		t.Error("cursor bar found when HasFocus is false")
	}
}

func TestRasterize_InputFieldCursor(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("input", styles.WithForeground(styles.NewColor(0, 255, 0, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())

	buf := adapter.NewPixelBuffer(80, 20)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "input",
			Rect:  rectF(2, 2, 76, 16),
			Z:     0,
			Data: layout.InputFieldData{
				Text:      "AB",
				CursorPos: 1, // cursor after 'A'
				HasFocus:  true,
			},
		},
	}
	r.Rasterize(buf, ops)

	// Cursor bar should be a thin vertical line somewhere after the 'A' glyph.
	// The exact pixel position depends on glyph advance of 'A' in the bitmap font.
	// We verify at least one non-zero pixel column has continuous vertical fill.
	cursorFound := false
	for x := 2; x < 78; x++ {
		hitCount := 0
		for y := 2; y < 18 && y < buf.Height; y++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+1] == 255 && buf.Pixels[idx+3] == 255 {
				hitCount++
			}
		}
		if hitCount >= 8 {
			cursorFound = true
			break
		}
	}
	if !cursorFound {
		t.Error("cursor bar not found (no vertical line of green pixels)")
	}
}

func TestRasterize_InputFieldSelection(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("input", styles.WithForeground(styles.NewColor(255, 255, 255, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())

	buf := adapter.NewPixelBuffer(80, 20)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "input",
			Rect:  rectF(2, 2, 76, 16),
			Z:     0,
			Data: layout.InputFieldData{
				Text:           "ABCD",
				CursorPos:      4,
				SelectionStart: 1,
				SelectionEnd:   3, // selects "BC"
			},
		},
	}
	r.Rasterize(buf, ops)

	// Selection highlight should be a blue-ish filled rect behind "BC".
	// The highlight color is SelectionHighlightColor (59,130,246,80) - semi-transparent.
	// Check that some pixels in the selection region have the highlight color.
	highlightFound := false
	for y := 2; y < 18 && y < buf.Height; y++ {
		for x := 2; x < 78 && x < buf.Width; x++ {
			idx := (y*buf.Width + x) * 4
			// Check for blue-ish semi-transparent pixels (highlight color blended on background).
			if buf.Pixels[idx+2] > 100 && buf.Pixels[idx+3] > 0 && buf.Pixels[idx+3] < 255 {
				highlightFound = true
				break
			}
		}
		if highlightFound {
			break
		}
	}
	if !highlightFound {
		t.Error("selection highlight not found")
	}

	// Also verify no text draw ops outside selection had the wrong approach.
	// At minimum, ensure some white text pixels exist.
	textFound := false
	for y := 2; y < 18 && y < buf.Height; y++ {
		for x := 2; x < 78 && x < buf.Width; x++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+0] == 255 && buf.Pixels[idx+1] == 255 && buf.Pixels[idx+2] == 255 && buf.Pixels[idx+3] == 255 {
				textFound = true
				break
			}
		}
		if textFound {
			break
		}
	}
	if !textFound {
		t.Error("no white text pixels found in selection test")
	}
}

func TestRasterize_InputFieldNoSelectionWhenEqual(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("input", styles.WithForeground(styles.NewColor(255, 255, 255, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())

	buf := adapter.NewPixelBuffer(60, 20)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "input",
			Rect:  rectF(2, 2, 56, 16),
			Z:     0,
			Data: layout.InputFieldData{
				Text:           "hello",
				CursorPos:      3,
				SelectionStart: 3,
				SelectionEnd:   3, // empty selection, start == end
			},
		},
	}
	r.Rasterize(buf, ops)

	// No selection highlight should be drawn.
	highlightFound := false
	for y := 0; y < buf.Height; y++ {
		for x := 0; x < buf.Width; x++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+2] > 100 && buf.Pixels[idx+3] > 0 && buf.Pixels[idx+3] < 255 {
				highlightFound = true
				break
			}
		}
		if highlightFound {
			break
		}
	}
	if highlightFound {
		t.Error("selection highlight found when start==end")
	}
}

func TestRasterize_InputFieldEmptyFocusedShowsCursor(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("input", styles.WithForeground(styles.NewColor(255, 255, 255, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())

	buf := adapter.NewPixelBuffer(60, 20)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "input",
			Rect:  rectF(2, 2, 56, 16),
			Z:     0,
			Data: layout.InputFieldData{
				Text:        "",
				Placeholder: "type here",
				CursorPos:   0,
				HasFocus:    true,
			},
		},
	}
	r.Rasterize(buf, ops)

	// Cursor bar should appear at origin, even with empty text.
	cursorFound := false
	for x := 2; x < 10; x++ {
		hitCount := 0
		for y := 2; y < 18 && y < buf.Height; y++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+3] == 255 {
				hitCount++
			}
		}
		if hitCount >= 8 {
			cursorFound = true
			break
		}
	}
	if !cursorFound {
		t.Error("cursor bar not found in empty focused field")
	}
}

func TestRasterize_InputFieldClampedCursor(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("input", styles.WithForeground(styles.NewColor(0, 255, 0, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())

	buf := adapter.NewPixelBuffer(80, 20)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "input",
			Rect:  rectF(2, 2, 76, 16),
			Z:     0,
			Data: layout.InputFieldData{
				Text:      "A",
				CursorPos: 99, // beyond text length
				HasFocus:  true,
			},
		},
	}
	r.Rasterize(buf, ops)

	// Should not panic. Cursor should be drawn after the single glyph.
	cursorFound := false
	for x := 2; x < 78; x++ {
		hitCount := 0
		for y := 2; y < 18 && y < buf.Height; y++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+1] == 255 && buf.Pixels[idx+3] == 255 {
				hitCount++
			}
		}
		if hitCount >= 8 {
			cursorFound = true
			break
		}
	}
	if !cursorFound {
		t.Error("cursor bar not found (clamped cursor)")
	}
}

// ---------------------------------------------------------------------------
// Conditional style tests: D003 priority (error > focused > hover > base)
// ---------------------------------------------------------------------------

func TestRasterize_ConditionalStyleErrorWins(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("base", styles.WithForeground(styles.NewColor(255, 255, 255, 255)))
	reg.Register("error-style", styles.WithForeground(styles.NewColor(255, 0, 0, 255)))
	reg.Register("focused-style", styles.WithForeground(styles.NewColor(0, 255, 0, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())

	buf := adapter.NewPixelBuffer(60, 20)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "base",
			Rect:  rectF(2, 2, 56, 16),
			Z:     0,
			Data: layout.InputFieldData{
				Text:         "hello",
				HasFocus:     true,
				HasError:     true,
				StyleError:   "error-style",
				StyleFocused: "focused-style",
			},
		},
	}
	r.Rasterize(buf, ops)

	// Text should be red (error-style foreground), not green (focused-style).
	redFound := false
	greenFound := false
	for y := 2; y < 18 && y < buf.Height; y++ {
		for x := 2; x < 58 && x < buf.Width; x++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+0] == 255 && buf.Pixels[idx+1] == 0 && buf.Pixels[idx+2] == 0 && buf.Pixels[idx+3] == 255 {
				redFound = true
			}
			if buf.Pixels[idx+0] == 0 && buf.Pixels[idx+1] == 255 && buf.Pixels[idx+2] == 0 && buf.Pixels[idx+3] == 255 {
				greenFound = true
			}
		}
	}
	if !redFound {
		t.Error("error style not applied (no red pixels)")
	}
	if greenFound {
		t.Error("focused style incorrectly applied (green pixels when error should win)")
	}
}

func TestRasterize_ConditionalStyleFocusedWins(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("base", styles.WithForeground(styles.NewColor(255, 255, 255, 255)))
	reg.Register("focused-style", styles.WithForeground(styles.NewColor(0, 255, 0, 255)))
	reg.Register("hover-style", styles.WithForeground(styles.NewColor(0, 0, 255, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())

	buf := adapter.NewPixelBuffer(60, 20)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "base",
			Rect:  rectF(2, 2, 56, 16),
			Z:     0,
			Data: layout.InputFieldData{
				Text:         "hello",
				HasFocus:     true,
				Hovered:      true,
				StyleFocused: "focused-style",
				StyleHover:   "hover-style",
			},
		},
	}
	r.Rasterize(buf, ops)

	greenFound := false
	blueFound := false
	for y := 2; y < 18 && y < buf.Height; y++ {
		for x := 2; x < 58 && x < buf.Width; x++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+0] == 0 && buf.Pixels[idx+1] == 255 && buf.Pixels[idx+2] == 0 && buf.Pixels[idx+3] == 255 {
				greenFound = true
			}
			if buf.Pixels[idx+0] == 0 && buf.Pixels[idx+1] == 0 && buf.Pixels[idx+2] == 255 && buf.Pixels[idx+3] == 255 {
				blueFound = true
			}
		}
	}
	if !greenFound {
		t.Error("focused style not applied (no green pixels)")
	}
	if blueFound {
		t.Error("hover style incorrectly applied (blue pixels when focused should win)")
	}
}

func TestRasterize_ConditionalStyleHoverWins(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("base", styles.WithForeground(styles.NewColor(255, 255, 255, 255)))
	reg.Register("hover-style", styles.WithForeground(styles.NewColor(0, 0, 255, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())

	buf := adapter.NewPixelBuffer(60, 20)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "base",
			Rect:  rectF(2, 2, 56, 16),
			Z:     0,
			Data: layout.InputFieldData{
				Text:       "hello",
				Hovered:    true,
				StyleHover: "hover-style",
			},
		},
	}
	r.Rasterize(buf, ops)

	blueFound := false
	for y := 2; y < 18 && y < buf.Height; y++ {
		for x := 2; x < 58 && x < buf.Width; x++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+0] == 0 && buf.Pixels[idx+1] == 0 && buf.Pixels[idx+2] == 255 && buf.Pixels[idx+3] == 255 {
				blueFound = true
				break
			}
		}
	}
	if !blueFound {
		t.Error("hover style not applied (no blue pixels)")
	}
}

func TestResolveConditionalStyleFromOp_PressedWinsOverHover(t *testing.T) {
	r := NewRasterizer(styles.NewRegistry(), font.BitmapProvider())
	op := layout.DrawOp{
		Style:        "base",
		NodeStatus:   render.StatusPressed | render.StatusHovered,
		StylePressed: "pressed-style",
		StyleHover:   "hover-style",
	}
	if got := r.resolveConditionalStyleFromOp(&op); got != "pressed-style" {
		t.Errorf("style = %q, want pressed-style", got)
	}
}

func TestResolveConditionalStyleFromOp_FocusWinsOverPressed(t *testing.T) {
	r := NewRasterizer(styles.NewRegistry(), font.BitmapProvider())
	op := layout.DrawOp{
		Style:        "base",
		NodeStatus:   render.StatusFocused | render.StatusPressed,
		StyleFocused: "focused-style",
		StylePressed: "pressed-style",
	}
	if got := r.resolveConditionalStyleFromOp(&op); got != "focused-style" {
		t.Errorf("style = %q, want focused-style", got)
	}
}

func TestRasterize_ConditionalStyleBaseFallback(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("base", styles.WithForeground(styles.NewColor(200, 200, 200, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())

	buf := adapter.NewPixelBuffer(60, 20)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "base",
			Rect:  rectF(2, 2, 56, 16),
			Z:     0,
			Data: layout.InputFieldData{
				Text:     "hello",
				HasFocus: true,
				// No FocusedStyle set — should fall back to base
			},
		},
	}
	r.Rasterize(buf, ops)

	grayFound := false
	for y := 2; y < 18 && y < buf.Height; y++ {
		for x := 2; x < 58 && x < buf.Width; x++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+0] == 200 && buf.Pixels[idx+1] == 200 && buf.Pixels[idx+2] == 200 && buf.Pixels[idx+3] == 255 {
				grayFound = true
				break
			}
		}
	}
	if !grayFound {
		t.Error("base style not applied when no conditional style is defined")
	}
}

// ---------------------------------------------------------------------------
// Cursor blink tests
// ---------------------------------------------------------------------------

func TestRasterize_CursorBlinkHiddenNoCursor(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("input", styles.WithForeground(styles.NewColor(0, 255, 0, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())
	r.SetCursorBlinkVisible(false)

	buf := adapter.NewPixelBuffer(60, 20)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "input",
			Rect:  rectF(2, 2, 56, 16),
			Z:     0,
			Data: layout.InputFieldData{
				Text:      "AB",
				CursorPos: 2,
				HasFocus:  true,
			},
		},
	}
	r.Rasterize(buf, ops)

	// No cursor bar should be drawn when blink is off.
	// A cursor is a vertical line of at least 8 contiguous pixels in one column.
	cursorFound := false
	for x := 2; x < 58; x++ {
		hitCount := 0
		for y := 2; y < 18 && y < buf.Height; y++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+1] == 255 && buf.Pixels[idx+3] == 255 {
				hitCount++
			}
		}
		if hitCount >= 8 {
			cursorFound = true
			break
		}
	}
	if cursorFound {
		t.Error("cursor bar found when blink is hidden")
	}

	// But text pixels should still exist.
	textFound := false
	for y := 2; y < 18 && y < buf.Height; y++ {
		for x := 2; x < 58 && x < buf.Width; x++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+1] == 255 && buf.Pixels[idx+3] == 255 {
				textFound = true
				break
			}
		}
		if textFound {
			break
		}
	}
	if !textFound {
		t.Error("text pixels missing when cursor blink is hidden")
	}
}

func TestRasterize_CursorBlinkVisibleShowsCursor(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("input", styles.WithForeground(styles.NewColor(0, 255, 0, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())
	r.SetCursorBlinkVisible(true) // default is true, explicit for clarity

	buf := adapter.NewPixelBuffer(60, 20)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "input",
			Rect:  rectF(2, 2, 56, 16),
			Z:     0,
			Data: layout.InputFieldData{
				Text:      "AB",
				CursorPos: 2,
				HasFocus:  true,
			},
		},
	}
	r.Rasterize(buf, ops)

	// Cursor bar should appear when blink is visible.
	cursorFound := false
	for x := 2; x < 58; x++ {
		hitCount := 0
		for y := 2; y < 18 && y < buf.Height; y++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+1] == 255 && buf.Pixels[idx+3] == 255 {
				hitCount++
			}
		}
		if hitCount >= 8 {
			cursorFound = true
			break
		}
	}
	if !cursorFound {
		t.Error("cursor bar not found when blink is visible")
	}
}

func TestRasterize_CursorBlinkNoFocusNoCursor(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("input", styles.WithForeground(styles.NewColor(0, 255, 0, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())
	r.SetCursorBlinkVisible(true)

	buf := adapter.NewPixelBuffer(60, 20)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "input",
			Rect:  rectF(2, 2, 56, 16),
			Z:     0,
			Data: layout.InputFieldData{
				Text:      "AB",
				CursorPos: 2,
				HasFocus:  false, // not focused
			},
		},
	}
	r.Rasterize(buf, ops)

	// No cursor when not focused, even with blink visible.
	cursorFound := false
	for x := 2; x < 58; x++ {
		hitCount := 0
		for y := 2; y < 18 && y < buf.Height; y++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+1] == 255 && buf.Pixels[idx+3] == 255 {
				hitCount++
			}
		}
		if hitCount >= 8 {
			cursorFound = true
			break
		}
	}
	if cursorFound {
		t.Error("cursor bar found when field is not focused")
	}
}

// ---------------------------------------------------------------------------
// Input field clipping, overflow scroll, vertical centering tests (TASK-BROWSE-RENDER)
// ---------------------------------------------------------------------------

func TestRasterize_InputFieldClipsOverflow(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("input", styles.WithForeground(styles.NewColor(255, 255, 255, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())

	// Input field is 30px wide (from x=3 to x=33). Long text should be clipped.
	buf := adapter.NewPixelBuffer(60, 20)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "input",
			Rect:  rectF(3, 2, 30, 16),
			Z:     0,
			Data: layout.InputFieldData{
				Text:      "ABCDEFGHIJKLMNOP", // long text
				CursorPos: 0,
				HasFocus:  true,
			},
		},
	}
	r.Rasterize(buf, ops)

	// No non-zero pixels should exist outside the input width (x >= 33).
	// Allow some tolerance for glyph bearing/advance that may extend slightly.
	foundOutside := false
	for y := 0; y < buf.Height; y++ {
		for x := 34; x < buf.Width; x++ { // well past input rect
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+3] > 0 {
				foundOutside = true
				t.Logf("pixel at (%d,%d) has alpha=%d", x, y, buf.Pixels[idx+3])
				break
			}
		}
		if foundOutside {
			break
		}
	}
	if foundOutside {
		t.Error("text pixels found outside input field rect (expected clipping)")
	}

	// But pixels inside the input rect should exist.
	foundInside := false
	for y := 2; y < 18 && y < buf.Height; y++ {
		for x := 3; x < 33 && x < buf.Width; x++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+3] > 0 {
				foundInside = true
				break
			}
		}
	}
	if !foundInside {
		t.Error("no text pixels found inside input field rect")
	}
}

func TestRasterize_InputFieldClipsOverflowNoTextOutsideRect(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("input", styles.WithForeground(styles.NewColor(0, 255, 0, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())

	// Small input (20px wide). Text is "Hello World" which is longer.
	buf := adapter.NewPixelBuffer(40, 20)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "input",
			Rect:  rectF(5, 4, 20, 12),
			Z:     0,
			Data: layout.InputFieldData{
				Text:      "Hello World",
				CursorPos: 0,
				HasFocus:  true,
			},
		},
	}
	r.Rasterize(buf, ops)

	// No green pixels (0,255,0,255) should exist to the right of the input rect (x>=25).
	for y := 0; y < buf.Height; y++ {
		for x := 26; x < buf.Width; x++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+0] == 0 && buf.Pixels[idx+1] == 255 && buf.Pixels[idx+2] == 0 && buf.Pixels[idx+3] == 255 {
				t.Errorf("green text pixel found at (%d,%d) outside input rect", x, y)
				return
			}
		}
	}
}

func TestRasterize_InputFieldVerticalCentering(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("input", styles.WithForeground(styles.NewColor(255, 255, 255, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())

	// Input is 40px tall. Text should be vertically centered.
	// The old behavior put text at rect.Y. New behavior centers it.
	buf := adapter.NewPixelBuffer(100, 50)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "input",
			Rect:  rectF(5, 5, 90, 40),
			Z:     0,
			Data: layout.InputFieldData{
				Text:      "ABC",
				CursorPos: 3,
				HasFocus:  true,
			},
		},
	}
	r.Rasterize(buf, ops)

	// Text should not be at the very top (y=5). It should be vertically centered.
	// With 40px height and ~12px line height, text starts around y=5+(40-12)/2 ≈ 19.
	// Check that there are no text pixels at y=5 (rect top).
	textAtTop := false
	for x := 5; x < 95; x++ {
		idx := (5*buf.Width + x) * 4
		if buf.Pixels[idx+3] > 0 {
			textAtTop = true
			break
		}
	}
	if textAtTop {
		t.Error("text pixels found at rect top (expected vertical centering)")
	}

	// But text should exist somewhere in the rect.
	textFound := false
	for y := 6; y < 44; y++ {
		for x := 5; x < 95; x++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+3] > 0 {
				textFound = true
				break
			}
		}
	}
	if !textFound {
		t.Error("no text pixels found at all")
	}
}

func TestRasterize_InputFieldCursorCentered(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("input", styles.WithForeground(styles.NewColor(0, 255, 0, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())

	// Tall input: 40px. Empty text, cursor should be vertically centered.
	buf := adapter.NewPixelBuffer(40, 50)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "input",
			Rect:  rectF(5, 5, 30, 40),
			Z:     0,
			Data: layout.InputFieldData{
				Text:        "",
				Placeholder: "Enter...",
				CursorPos:   0,
				HasFocus:    true,
			},
		},
	}
	r.Rasterize(buf, ops)

	// Cursor bar should be vertically centered within the rect.
	// It should NOT start at rect.Y=5. Should be around y=5+(40-12)/2 ≈ 19.
	cursorAtTop := false
	for x := 5; x < 10; x++ {
		idx := (5*buf.Width + x) * 4
		if buf.Pixels[idx+3] == 255 && buf.Pixels[idx+1] == 255 {
			cursorAtTop = true
			break
		}
	}
	if cursorAtTop {
		t.Error("cursor found at rect top (expected vertical centering)")
	}

	// But cursor should exist somewhere (visible and focused).
	cursorFound := false
	for y := 0; y < buf.Height; y++ {
		for x := 5; x < 10; x++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+3] == 255 && buf.Pixels[idx+1] == 255 {
				cursorFound = true
				break
			}
		}
	}
	if !cursorFound {
		t.Error("cursor bar not found at all")
	}
}

func TestRasterize_InputFieldScrollToCaret(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("input", styles.WithForeground(styles.NewColor(255, 255, 255, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())

	// Narrow input (30px). Cursor at end of long text. Should scroll to show cursor.
	buf := adapter.NewPixelBuffer(60, 20)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "input",
			Rect:  rectF(3, 2, 30, 16),
			Z:     0,
			Data: layout.InputFieldData{
				Text:      "ABCDEFGHIJKLMNOP",
				CursorPos: 16, // at end
				HasFocus:  true,
			},
		},
	}
	r.Rasterize(buf, ops)

	// With cursor at end and scrolling active, the cursor bar should be visible
	// somewhere near the right edge of the input rect (not hidden past it).
	// Check that a cursor exists somewhere in the input rect.
	cursorFound := false
	for x := 3; x < 33; x++ {
		hitCount := 0
		for y := 2; y < 18 && y < buf.Height; y++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+3] == 255 {
				hitCount++
			}
		}
		if hitCount >= 6 {
			cursorFound = true
			break
		}
	}
	if !cursorFound {
		t.Error("cursor bar not found for cursor at end of long text (expected scroll-to-caret)")
	}
}

func TestRasterize_InputFieldCaretVisibleWhenTextExactlyFits(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("input", styles.WithForeground(styles.NewColor(255, 255, 255, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())

	buf := adapter.NewPixelBuffer(30, 20)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "input",
			Rect:  rectF(3, 2, 16, 16),
			Z:     0,
			Data: layout.InputFieldData{
				Text:      "AA",
				CursorPos: 2,
				HasFocus:  true,
			},
		},
	}
	r.Rasterize(buf, ops)

	cursorFound := false
	for x := 3; x < 19; x++ {
		hitCount := 0
		for y := 2; y < 18 && y < buf.Height; y++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+3] == 255 {
				hitCount++
			}
		}
		if hitCount >= 6 {
			cursorFound = true
			break
		}
	}
	if !cursorFound {
		t.Error("cursor bar not found when text exactly fits viewport")
	}
}

func TestRasterize_InputFieldScrollToCaretMiddle(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("input", styles.WithForeground(styles.NewColor(255, 255, 255, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())

	// Narrow input, cursor at position 8 (middle).
	buf := adapter.NewPixelBuffer(60, 20)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "input",
			Rect:  rectF(3, 2, 30, 16),
			Z:     0,
			Data: layout.InputFieldData{
				Text:      "ABCDEFGHIJKLMNOP",
				CursorPos: 8,
				HasFocus:  true,
			},
		},
	}
	r.Rasterize(buf, ops)

	// Cursor should be visible.
	cursorFound := false
	for x := 3; x < 33; x++ {
		hitCount := 0
		for y := 2; y < 18 && y < buf.Height; y++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+3] == 255 {
				hitCount++
			}
		}
		if hitCount >= 6 {
			cursorFound = true
			break
		}
	}
	if !cursorFound {
		t.Error("cursor bar not found (expected scroll-to-caret)")
	}
}

func TestRasterize_InputFieldShortTextNoScroll(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("input", styles.WithForeground(styles.NewColor(255, 255, 255, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())

	// Wide input, short text. No scrolling needed.
	buf := adapter.NewPixelBuffer(100, 20)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "input",
			Rect:  rectF(5, 4, 90, 12),
			Z:     0,
			Data: layout.InputFieldData{
				Text:      "AB",
				CursorPos: 1,
				HasFocus:  true,
			},
		},
	}
	r.Rasterize(buf, ops)

	// Text should start near the left edge with no scroll offset.
	// Cursor should also be visible.
	cursorFound := false
	for x := 5; x < 95; x++ {
		hitCount := 0
		for y := 4; y < 16 && y < buf.Height; y++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+3] == 255 {
				hitCount++
			}
		}
		if hitCount >= 6 {
			cursorFound = true
			break
		}
	}
	if !cursorFound {
		t.Error("cursor bar not found (no scroll expected)")
	}
}

func TestRasterize_InputFieldPlainTextNotClipped(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("text-style", styles.WithForeground(styles.NewColor(0, 255, 0, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())

	// Plain text op (not InputFieldData) should NOT get input-local clipping.
	buf := adapter.NewPixelBuffer(100, 20)
	ops := []layout.DrawOp{
		{
			Kind:  layout.DrawOpText,
			Style: "text-style",
			Rect:  rectF(5, 4, 10, 12),
			Z:     0,
			Data:  "Hello", // plain string, NOT InputFieldData
		},
	}
	r.Rasterize(buf, ops)

	// Plain text should work (not panic). Text may render beyond the op rect.
	// Just verify some green pixels exist.
	found := false
	for y := 0; y < buf.Height; y++ {
		for x := 0; x < buf.Width; x++ {
			idx := (y*buf.Width + x) * 4
			if buf.Pixels[idx+0] == 0 && buf.Pixels[idx+1] == 255 && buf.Pixels[idx+2] == 0 && buf.Pixels[idx+3] == 255 {
				found = true
				break
			}
		}
	}
	if !found {
		t.Error("no green text pixels found for plain text op")
	}
}

func pixelAlpha(buf *adapter.PixelBuffer, x, y int) uint8 {
	if buf == nil || x < 0 || x >= buf.Width || y < 0 || y >= buf.Height {
		return 0
	}
	return buf.Pixels[(y*buf.Width+x)*4+3]
}

func hasAlphaInYRange(buf *adapter.PixelBuffer, minY, maxY int) bool {
	if buf == nil {
		return false
	}
	for y := max(0, minY); y < min(buf.Height, maxY); y++ {
		for x := 0; x < buf.Width; x++ {
			if pixelAlpha(buf, x, y) > 0 {
				return true
			}
		}
	}
	return false
}

func hasPartialAlpha(buf *adapter.PixelBuffer, rr image.Rectangle) bool {
	if buf == nil {
		return false
	}
	for y := max(0, rr.Min.Y); y < min(buf.Height, rr.Max.Y); y++ {
		for x := max(0, rr.Min.X); x < min(buf.Width, rr.Max.X); x++ {
			alpha := pixelAlpha(buf, x, y)
			if alpha > 0 && alpha < 255 {
				return true
			}
		}
	}
	return false
}

// rectF is a convenience to create a flex.Rect from x,y,w,h.
func rectF(x, y, w, h float64) flex.Rect {
	return flex.Rect{X: x, Y: y, Width: w, Height: h}
}
