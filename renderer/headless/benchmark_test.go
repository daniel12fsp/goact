package headless

import (
	"testing"

	adapter "toolkit/adapter/headless"
	"toolkit/font"
	"toolkit/layout"
	"toolkit/styles"
)

// ---------------------------------------------------------------------------
// Rect fill benchmarks
// ---------------------------------------------------------------------------

func BenchmarkFillRect(b *testing.B) {
	reg := styles.NewRegistry()
	reg.Register("fill", styles.WithBackground(styles.NewColor(128, 128, 128, 255)))
	r := NewRasterizer(reg, nil)
	buf := adapter.NewPixelBuffer(100, 100)
	ops := []layout.DrawOp{
		{Kind: layout.DrawOpRect, Style: "fill", Rect: rectF(0, 0, 100, 100), Z: 0},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Rasterize(buf, ops)
	}
}

func BenchmarkFillRectLarge(b *testing.B) {
	reg := styles.NewRegistry()
	reg.Register("fill", styles.WithBackground(styles.NewColor(128, 128, 128, 255)))
	r := NewRasterizer(reg, nil)
	buf := adapter.NewPixelBuffer(800, 600)
	ops := []layout.DrawOp{
		{Kind: layout.DrawOpRect, Style: "fill", Rect: rectF(0, 0, 800, 600), Z: 0},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Rasterize(buf, ops)
	}
}

func BenchmarkFillRectPartial(b *testing.B) {
	reg := styles.NewRegistry()
	reg.Register("fill", styles.WithBackground(styles.NewColor(128, 128, 128, 255)))
	r := NewRasterizer(reg, nil)
	buf := adapter.NewPixelBuffer(200, 200)
	ops := []layout.DrawOp{
		{Kind: layout.DrawOpRect, Style: "fill", Rect: rectF(50, 50, 100, 100), Z: 0},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Rasterize(buf, ops)
	}
}

// ---------------------------------------------------------------------------
// Text rendering benchmarks
// ---------------------------------------------------------------------------

func BenchmarkTextRendering(b *testing.B) {
	reg := styles.NewRegistry()
	reg.Register("txt", styles.WithForeground(styles.NewColor(255, 255, 255, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())
	buf := adapter.NewPixelBuffer(200, 40)
	ops := []layout.DrawOp{
		{Kind: layout.DrawOpText, Style: "txt", Rect: rectF(2, 4, 100, 12), Z: 0, Data: "Hello World!"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Rasterize(buf, ops)
	}
}

func BenchmarkTextRenderingLong(b *testing.B) {
	reg := styles.NewRegistry()
	reg.Register("txt", styles.WithForeground(styles.NewColor(255, 255, 255, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())
	buf := adapter.NewPixelBuffer(600, 40)
	text := "The quick brown fox jumps over the lazy dog 1234567890"
	ops := []layout.DrawOp{
		{Kind: layout.DrawOpText, Style: "txt", Rect: rectF(2, 4, 500, 12), Z: 0, Data: text},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Rasterize(buf, ops)
	}
}

// ---------------------------------------------------------------------------
// Image rendering benchmarks
// ---------------------------------------------------------------------------

func BenchmarkImageRendering(b *testing.B) {
	pixels := make([]byte, 16*16*4)
	for i := range pixels {
		pixels[i] = 128
	}
	r := NewRasterizer(nil, nil)
	buf := adapter.NewPixelBuffer(200, 200)
	ops := []layout.DrawOp{
		{Kind: layout.DrawOpImage, Rect: rectF(0, 0, 200, 200), Z: 0, Data: layout.ImageData{Pixels: pixels, Width: 16, Height: 16}},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Rasterize(buf, ops)
	}
}

func BenchmarkImageRenderingSmall(b *testing.B) {
	pixels := make([]byte, 4*4*4)
	for i := range pixels {
		pixels[i] = 200
	}
	r := NewRasterizer(nil, nil)
	buf := adapter.NewPixelBuffer(32, 32)
	ops := []layout.DrawOp{
		{Kind: layout.DrawOpImage, Rect: rectF(0, 0, 32, 32), Z: 0, Data: layout.ImageData{Pixels: pixels, Width: 4, Height: 4}},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Rasterize(buf, ops)
	}
}

// ---------------------------------------------------------------------------
// Border benchmarks
// ---------------------------------------------------------------------------

func BenchmarkBorder(b *testing.B) {
	reg := styles.NewRegistry()
	reg.Register("brd", styles.WithBackground(styles.NewColor(200, 200, 200, 255)))
	r := NewRasterizer(reg, nil)
	buf := adapter.NewPixelBuffer(100, 100)
	ops := []layout.DrawOp{
		{Kind: layout.DrawOpBorder, Style: "brd", Rect: rectF(0, 0, 100, 1), Z: 0, Data: layout.BorderDesc{Top: 1}},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Rasterize(buf, ops)
	}
}

// ---------------------------------------------------------------------------
// Composite scene benchmark (multi-op scene)
// ---------------------------------------------------------------------------

func BenchmarkCompositeScene(b *testing.B) {
	reg := styles.NewRegistry()
	reg.Register("bg", styles.WithBackground(styles.NewColor(40, 40, 40, 255)))
	reg.Register("panel", styles.WithBackground(styles.NewColor(200, 200, 200, 255)))
	reg.Register("title", styles.WithForeground(styles.NewColor(255, 255, 255, 255)))
	reg.Register("btn", styles.WithBackground(styles.NewColor(0, 120, 200, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())
	buf := adapter.NewPixelBuffer(400, 300)

	ops := []layout.DrawOp{
		{Kind: layout.DrawOpRect, Style: "bg", Rect: rectF(0, 0, 400, 300), Z: 0},
		{Kind: layout.DrawOpRect, Style: "panel", Rect: rectF(20, 20, 360, 260), Z: 1},
		{Kind: layout.DrawOpText, Style: "title", Rect: rectF(30, 30, 200, 12), Z: 2, Data: "Composite Scene Benchmark"},
		{Kind: layout.DrawOpClip, Rect: rectF(40, 60, 200, 100), Z: 3},
		{Kind: layout.DrawOpRect, Style: "btn", Rect: rectF(40, 60, 200, 100), Z: 4},
		{Kind: layout.DrawOpBorder, Style: "btn", Rect: rectF(40, 60, 200, 1), Z: 5, Data: layout.BorderDesc{Top: 1}},
		{Kind: layout.DrawOpClipPop, Z: 6},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Rasterize(buf, ops)
	}
}

// ---------------------------------------------------------------------------
// Empty / no-op frame benchmarks (verifying no unnecessary work)
// ---------------------------------------------------------------------------

func BenchmarkEmptyOps(b *testing.B) {
	r := NewRasterizer(nil, nil)
	buf := adapter.NewPixelBuffer(100, 100)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Rasterize(buf, nil)
	}
}

func BenchmarkNilBuffer(b *testing.B) {
	r := NewRasterizer(nil, nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Rasterize(nil, nil)
	}
}

func BenchmarkNoOpRects(b *testing.B) {
	// No style registry → rect ops should be no-ops.
	r := NewRasterizer(nil, nil)
	buf := adapter.NewPixelBuffer(100, 100)
	ops := []layout.DrawOp{
		{Kind: layout.DrawOpRect, Style: "missing", Rect: rectF(0, 0, 100, 100), Z: 0},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Rasterize(buf, ops)
	}
}

func BenchmarkNoOpTextNoFont(b *testing.B) {
	// No font provider → text ops should be no-ops.
	reg := styles.NewRegistry()
	reg.Register("txt", styles.WithForeground(styles.NewColor(255, 255, 255, 255)))
	r := NewRasterizer(reg, nil)
	buf := adapter.NewPixelBuffer(100, 20)
	ops := []layout.DrawOp{
		{Kind: layout.DrawOpText, Style: "txt", Rect: rectF(0, 0, 100, 12), Z: 0, Data: "Hello"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Rasterize(buf, ops)
	}
}

// ---------------------------------------------------------------------------
// Determinism benchmarks (same op set, repeated runs)
// ---------------------------------------------------------------------------

func BenchmarkDeterministicSameOps(b *testing.B) {
	reg := styles.NewRegistry()
	reg.Register("a", styles.WithBackground(styles.NewColor(100, 100, 100, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())
	buf := adapter.NewPixelBuffer(50, 50)
	ops := []layout.DrawOp{
		{Kind: layout.DrawOpRect, Style: "a", Rect: rectF(0, 0, 50, 50), Z: 0},
		{Kind: layout.DrawOpText, Style: "", Rect: rectF(5, 10, 40, 10), Z: 1, Data: "ABC"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Rasterize(buf, ops)
	}
}

// ---------------------------------------------------------------------------
// PNG encoding benchmarks
// ---------------------------------------------------------------------------

func BenchmarkPNGEncodeSmall(b *testing.B) {
	buf := adapter.NewPixelBuffer(32, 32)
	for i := 0; i < len(buf.Pixels); i++ {
		buf.Pixels[i] = byte(i * 7)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = EncodePNG(buf)
	}
}

func BenchmarkPNGEncodeLarge(b *testing.B) {
	buf := adapter.NewPixelBuffer(800, 600)
	for i := 0; i < len(buf.Pixels); i++ {
		buf.Pixels[i] = byte(i * 13)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = EncodePNG(buf)
	}
}

func BenchmarkPNGDecodeSmall(b *testing.B) {
	buf := adapter.NewPixelBuffer(32, 32)
	data, _ := EncodePNG(buf)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = DecodePNG(data)
	}
}

func BenchmarkPNGDecodeLarge(b *testing.B) {
	buf := adapter.NewPixelBuffer(800, 600)
	data, _ := EncodePNG(buf)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = DecodePNG(data)
	}
}

func BenchmarkDigestSmall(b *testing.B) {
	buf := adapter.NewPixelBuffer(32, 32)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Digest(buf)
	}
}

func BenchmarkDigestLarge(b *testing.B) {
	buf := adapter.NewPixelBuffer(800, 600)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Digest(buf)
	}
}

func BenchmarkPNGSaveSmall(b *testing.B) {
	buf := adapter.NewPixelBuffer(32, 32)
	dir := b.TempDir()
	path := dir + "/bench_save.png"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = SavePNG(buf, path)
	}
}
