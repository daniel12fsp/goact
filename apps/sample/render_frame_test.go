package main

import (
	"testing"

	headless "toolkit/adapter/headless"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/font"
	"toolkit/layout"
	renderhless "toolkit/renderer/headless"
	"toolkit/styles"
)

func TestDrawFrameWritesHeadlessBackBuffer(t *testing.T) {
	styles.DefaultRegistry().Register("sample-test-red", styles.WithBackground(styles.NewColor(255, 0, 0, 255)))
	driver := headless.NewDriver(4, 4)
	if _, err := driver.Init(core.WindowConfig{Width: 4, Height: 4}); err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer driver.Close()

	ops := []layout.DrawOp{{
		Kind:  layout.DrawOpRect,
		Style: "sample-test-red",
		Rect:  flex.Rect{Width: 4, Height: 4},
	}}
	rast := renderhless.NewRasterizer(styles.DefaultRegistry(), font.BitmapProvider())
	if err := drawFrame(rast, driver, 4, 4, ops); err != nil {
		t.Fatalf("drawFrame: %v", err)
	}
	if err := driver.Present(); err != nil {
		t.Fatalf("Present: %v", err)
	}
	_, _, pixels := driver.Image()
	if len(pixels) < 4 {
		t.Fatalf("pixels len = %d, want >= 4", len(pixels))
	}
	if pixels[0] != 255 || pixels[1] != 0 || pixels[2] != 0 || pixels[3] != 255 {
		t.Fatalf("first pixel = [%d,%d,%d,%d], want red", pixels[0], pixels[1], pixels[2], pixels[3])
	}
}
