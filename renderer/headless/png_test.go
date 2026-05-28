package headless

import (
	"os"
	"path/filepath"
	"testing"

	adapter "toolkit/adapter/headless"
	"toolkit/flex"
	"toolkit/font"
	"toolkit/layout"
	"toolkit/styles"
)

// ---------------------------------------------------------------------------
// Round-trip: EncodePNG then DecodePNG produces identical pixels.
// ---------------------------------------------------------------------------

func TestPNG_RoundTrip_SimpleRect(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("red", styles.WithBackground(styles.NewColor(255, 0, 0, 255)))
	r := NewRasterizer(reg, nil)

	buf := adapter.NewPixelBuffer(8, 8)
	ops := []layout.DrawOp{
		{Kind: layout.DrawOpRect, Style: "red", Rect: flex.Rect{X: 0, Y: 0, Width: 8, Height: 8}, Z: 0},
	}
	r.Rasterize(buf, ops, nil)

	data, err := EncodePNG(buf)
	if err != nil {
		t.Fatalf("EncodePNG: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("EncodePNG returned empty data")
	}

	decoded, err := DecodePNG(data)
	if err != nil {
		t.Fatalf("DecodePNG: %v", err)
	}

	if decoded.Width != buf.Width || decoded.Height != buf.Height {
		t.Errorf("dimensions: got %dx%d, want %dx%d", decoded.Width, decoded.Height, buf.Width, buf.Height)
	}
	if !Equal(buf, decoded) {
		t.Error("decoded pixels differ from original")
	}
}

func TestPNG_RoundTrip_CompositeScene(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("bg", styles.WithBackground(styles.NewColor(40, 40, 40, 255)))
	reg.Register("panel", styles.WithBackground(styles.NewColor(200, 200, 200, 255)))
	reg.Register("title", styles.WithForeground(styles.NewColor(255, 255, 255, 255)))
	reg.Register("btn", styles.WithBackground(styles.NewColor(0, 120, 200, 255)))
	r := NewRasterizer(reg, font.BitmapProvider())

	buf := adapter.NewPixelBuffer(32, 24)
	ops := []layout.DrawOp{
		{Kind: layout.DrawOpRect, Style: "bg", Rect: flex.Rect{X: 0, Y: 0, Width: 32, Height: 24}, Z: 0},
		{Kind: layout.DrawOpRect, Style: "panel", Rect: flex.Rect{X: 4, Y: 4, Width: 24, Height: 16}, Z: 1},
		{Kind: layout.DrawOpText, Style: "title", Rect: flex.Rect{X: 6, Y: 6, Width: 20, Height: 10}, Z: 2, Data: "Hi"},
		{Kind: layout.DrawOpRect, Style: "btn", Rect: flex.Rect{X: 8, Y: 14, Width: 16, Height: 5}, Z: 3},
	}
	r.Rasterize(buf, ops, nil)

	data, err := EncodePNG(buf)
	if err != nil {
		t.Fatalf("EncodePNG: %v", err)
	}

	decoded, err := DecodePNG(data)
	if err != nil {
		t.Fatalf("DecodePNG: %v", err)
	}

	if !Equal(buf, decoded) {
		t.Error("composite scene PNG round-trip differs")
	}
}

func TestPNG_RoundTrip_Transparent(t *testing.T) {
	buf := adapter.NewPixelBuffer(4, 4)

	data, err := EncodePNG(buf)
	if err != nil {
		t.Fatalf("EncodePNG: %v", err)
	}
	decoded, err := DecodePNG(data)
	if err != nil {
		t.Fatalf("DecodePNG: %v", err)
	}
	if !Equal(buf, decoded) {
		t.Error("transparent buffer round-trip differs")
	}
}

func TestPNG_RoundTrip_NonSquare(t *testing.T) {
	buf := adapter.NewPixelBuffer(16, 5)
	for y := 0; y < 5; y++ {
		for x := 0; x < 16; x++ {
			idx := (y*16 + x) * 4
			buf.Pixels[idx+0] = uint8(x * 16)
			buf.Pixels[idx+1] = uint8(y * 50)
			buf.Pixels[idx+2] = 128
			buf.Pixels[idx+3] = 200
		}
	}

	data, err := EncodePNG(buf)
	if err != nil {
		t.Fatalf("EncodePNG: %v", err)
	}
	decoded, err := DecodePNG(data)
	if err != nil {
		t.Fatalf("DecodePNG: %v", err)
	}
	if decoded.Width != 16 || decoded.Height != 5 {
		t.Errorf("dimensions: got %dx%d, want 16x5", decoded.Width, decoded.Height)
	}
	if !Equal(buf, decoded) {
		t.Error("non-square gradient round-trip differs")
	}
}

// ---------------------------------------------------------------------------
// Save / Load round-trip via temp file.
// ---------------------------------------------------------------------------

func TestPNG_SaveLoadRoundTrip(t *testing.T) {
	reg := styles.NewRegistry()
	reg.Register("blue", styles.WithBackground(styles.NewColor(0, 0, 255, 255)))
	r := NewRasterizer(reg, nil)

	buf := adapter.NewPixelBuffer(10, 10)
	ops := []layout.DrawOp{
		{Kind: layout.DrawOpRect, Style: "blue", Rect: flex.Rect{X: 0, Y: 0, Width: 10, Height: 10}, Z: 0},
	}
	r.Rasterize(buf, ops, nil)

	dir := t.TempDir()
	path := filepath.Join(dir, "test.png")

	if err := SavePNG(buf, path); err != nil {
		t.Fatalf("SavePNG: %v", err)
	}

	loaded, err := LoadPNG(path)
	if err != nil {
		t.Fatalf("LoadPNG: %v", err)
	}
	if !Equal(buf, loaded) {
		t.Error("save/load round-trip differs")
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if info.Size() == 0 {
		t.Error("saved PNG file is empty")
	}
}

// ---------------------------------------------------------------------------
// SavePNG overwrites existing file deterministically.
// ---------------------------------------------------------------------------

func TestPNG_SaveOverwritesExisting(t *testing.T) {
	buf1 := adapter.NewPixelBuffer(2, 2)
	buf1.Pixels[0] = 255

	buf2 := adapter.NewPixelBuffer(2, 2)
	buf2.Pixels[4] = 255

	dir := t.TempDir()
	path := filepath.Join(dir, "overwrite.png")

	if err := SavePNG(buf1, path); err != nil {
		t.Fatalf("SavePNG buf1: %v", err)
	}
	if err := SavePNG(buf2, path); err != nil {
		t.Fatalf("SavePNG buf2: %v", err)
	}

	loaded, err := LoadPNG(path)
	if err != nil {
		t.Fatalf("LoadPNG: %v", err)
	}
	if !Equal(buf2, loaded) {
		t.Error("after overwrite, loaded file contains buf2 pixels")
	}
}

// ---------------------------------------------------------------------------
// DecodePNG with invalid data returns error.
// ---------------------------------------------------------------------------

func TestPNG_DecodeInvalidData(t *testing.T) {
	_, err := DecodePNG([]byte("not a png file"))
	if err == nil {
		t.Error("expected error for invalid PNG data")
	}
}

func TestPNG_DecodeEmptyData(t *testing.T) {
	_, err := DecodePNG(nil)
	if err == nil {
		t.Error("expected error for nil data")
	}
}

func TestPNG_EncodeNilBuffer(t *testing.T) {
	data, err := EncodePNG(nil)
	if err != nil {
		t.Fatalf("EncodePNG(nil): %v", err)
	}
	if data != nil {
		t.Error("expected nil output for nil buffer")
	}
}

func TestPNG_LoadNonExistentFile(t *testing.T) {
	_, err := LoadPNG("/nonexistent/path.png")
	if err == nil {
		t.Error("expected error for non-existent file")
	}
}

// ---------------------------------------------------------------------------
// Determinism: same buffer produces same PNG bytes.
// ---------------------------------------------------------------------------

func TestPNG_DeterministicEncode(t *testing.T) {
	buf := adapter.NewPixelBuffer(4, 4)
	for i := 0; i < len(buf.Pixels); i++ {
		buf.Pixels[i] = byte(i*37 + 13)
	}

	data1, err := EncodePNG(buf)
	if err != nil {
		t.Fatalf("EncodePNG first: %v", err)
	}
	data2, err := EncodePNG(buf)
	if err != nil {
		t.Fatalf("EncodePNG second: %v", err)
	}

	if len(data1) != len(data2) {
		t.Fatalf("encoded sizes differ: %d vs %d", len(data1), len(data2))
	}
	for i := range data1 {
		if data1[i] != data2[i] {
			t.Errorf("byte[%d] differs: %d vs %d", i, data1[i], data2[i])
			return
		}
	}
}
