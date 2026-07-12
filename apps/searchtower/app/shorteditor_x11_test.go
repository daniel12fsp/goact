//go:build !nox11

package app

import (
	"errors"
	"testing"

	x11driver "toolkit/adapter/x11"
	automation "toolkit/automation/v2"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/testkit"
)

func TestShortEditorTwoColumnSurvivesX11Framebuffer(t *testing.T) {
	xh := testkit.NewXvfbHarness(testkit.XvfbPolicyAuto)
	if err := xh.Start(); err != nil {
		if errors.Is(err, testkit.ErrXvfbUnavailable) {
			t.Skip("Xvfb not available on PATH; skipping X11 framebuffer visibility test")
		}
		t.Fatalf("XvfbHarness.Start: %v", err)
	}
	defer xh.Close()
	t.Setenv("DISPLAY", xh.Display())

	app := newShortEditorGoldenApp(t)
	s := newShortEditorAutomationSession(t, automation.BackendHeadless)
	defer finishShortEditorAutomationV2(t, s)
	want := s.Snapshot()

	d := x11driver.NewDriver()
	if err := d.Init(core.WindowConfig{Width: 640, Height: 480, Title: "short-editor-x11-visibility"}); err != nil {
		if errors.Is(err, x11driver.ErrX11Unavailable) {
			t.Skip("X11 unavailable; skipping X11 framebuffer visibility test")
		}
		t.Fatalf("x11 init: %v", err)
	}
	defer d.Close()

	if err := d.DrawFrameBuffer(core.FrameBuffer{Width: want.Width, Height: want.Height, Pixels: want.Pixels}); err != nil {
		t.Fatalf("x11 draw framebuffer: %v", err)
	}
	if err := d.Present(); err != nil {
		t.Fatalf("x11 present: %v", err)
	}

	got, err := d.CaptureWindow()
	if err != nil {
		t.Fatalf("x11 capture window: %v", err)
	}
	if got.Width != want.Width || got.Height != want.Height {
		t.Fatalf("x11 capture size = %dx%d, want %dx%d", got.Width, got.Height, want.Width, want.Height)
	}

	ops := shortEditorDrawOps(t, app, flex.Rect{Width: 640, Height: 480})
	for _, tc := range []struct {
		name string
		flag string
	}{
		{name: "format", flag: "--format"},
		{name: "utc", flag: "--utc"},
		{name: "when", flag: "--when"},
		{name: "dry-run", flag: "--dry-run"},
	} {
		label, ok := findShortTextOp(ops, tc.name)
		if !ok {
			t.Fatalf("missing rendered parameter name %q", tc.name)
		}
		input, ok := findShortInputOp(ops, tc.flag)
		if !ok {
			t.Fatalf("missing rendered input with placeholder %q", tc.flag)
		}
		if maxLuma(got.Pixels, got.Width, got.Height, label.Rect) < 20 {
			t.Fatalf("x11 label %q is not visibly rendered in rect %+v", tc.name, label.Rect)
		}
		if maxLuma(got.Pixels, got.Width, got.Height, input.Rect) < 20 {
			t.Fatalf("x11 input %q is not visibly rendered in rect %+v", tc.flag, input.Rect)
		}
	}
}

func maxLuma(pixels []byte, width, height int, r flex.Rect) int {
	x0 := max(0, int(r.X))
	y0 := max(0, int(r.Y))
	x1 := min(width, int(r.X+r.Width))
	y1 := min(height, int(r.Y+r.Height))
	maxSeen := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			idx := (y*width + x) * 4
			luma := (int(pixels[idx])*299 + int(pixels[idx+1])*587 + int(pixels[idx+2])*114) / 1000
			if luma > maxSeen {
				maxSeen = luma
			}
		}
	}
	return maxSeen
}
