package x11

import (
	"testing"

	"toolkit/core"
)

// ---------------------------------------------------------------------------
// Seams – default implementations
// ---------------------------------------------------------------------------

func TestDefaultSeamsNormalizeConfig(t *testing.T) {
	s := DefaultSeams()

	t.Run("fills zero values", func(t *testing.T) {
		cfg := core.WindowConfig{}
		s.NormalizeConfig(&cfg)
		if cfg.Width != core.DefaultWindowWidth {
			t.Errorf("Width = %d, want %d", cfg.Width, core.DefaultWindowWidth)
		}
		if cfg.Height != core.DefaultWindowHeight {
			t.Errorf("Height = %d, want %d", cfg.Height, core.DefaultWindowHeight)
		}
		if cfg.Title != core.DefaultWindowTitle {
			t.Errorf("Title = %q, want %q", cfg.Title, core.DefaultWindowTitle)
		}
	})

	t.Run("preserves explicit values", func(t *testing.T) {
		cfg := core.WindowConfig{Width: 1920, Height: 1080, Title: "My App"}
		s.NormalizeConfig(&cfg)
		if cfg.Width != 1920 {
			t.Errorf("Width = %d, want 1920", cfg.Width)
		}
		if cfg.Height != 1080 {
			t.Errorf("Height = %d, want 1080", cfg.Height)
		}
		if cfg.Title != "My App" {
			t.Errorf("Title = %q, want %q", cfg.Title, "My App")
		}
	})

	t.Run("clamps to MinWidth/MinHeight", func(t *testing.T) {
		cfg := core.WindowConfig{Width: 100, Height: 100, MinWidth: 800, MinHeight: 600}
		s.NormalizeConfig(&cfg)
		if cfg.Width < 800 {
			t.Errorf("Width = %d, want >= 800", cfg.Width)
		}
		if cfg.Height < 600 {
			t.Errorf("Height = %d, want >= 600", cfg.Height)
		}
	})

	t.Run("clamps to MaxWidth/MaxHeight", func(t *testing.T) {
		cfg := core.WindowConfig{Width: 4000, Height: 4000, MaxWidth: 1920, MaxHeight: 1080}
		s.NormalizeConfig(&cfg)
		if cfg.Width > 1920 {
			t.Errorf("Width = %d, want <= 1920", cfg.Width)
		}
		if cfg.Height > 1080 {
			t.Errorf("Height = %d, want <= 1080", cfg.Height)
		}
	})
}

func TestDefaultSeamsGetDPI(t *testing.T) {
	s := DefaultSeams()
	dpi := s.GetDPI()
	if dpi.X != DefaultDPI {
		t.Errorf("DPI.X = %f, want %f", dpi.X, DefaultDPI)
	}
	if dpi.Y != DefaultDPI {
		t.Errorf("DPI.Y = %f, want %f", dpi.Y, DefaultDPI)
	}
}

func TestDefaultSeamsMapCursor(t *testing.T) {
	s := DefaultSeams()
	tests := []struct {
		shape core.CursorShape
		want  string
	}{
		{core.CursorArrow, XCursorArrow},
		{core.CursorText, XCursorText},
		{core.CursorHand, XCursorHand},
		{core.CursorCrosshair, XCursorCrosshair},
		{core.CursorPointer, XCursorPointer},
		{core.CursorWait, XCursorWait},
		{core.CursorResizeNS, XCursorResizeNS},
		{core.CursorResizeEW, XCursorResizeEW},
		{core.CursorNotAllowed, XCursorNotAllowed},
	}
	for _, tt := range tests {
		got := s.MapCursor(tt.shape)
		if got != tt.want {
			t.Errorf("MapCursor(%v) = %q, want %q", tt.shape, got, tt.want)
		}
	}

	t.Run("unknown shape defaults to arrow", func(t *testing.T) {
		var unknown core.CursorShape = 99
		got := s.MapCursor(unknown)
		if got != XCursorArrowDefault {
			t.Errorf("MapCursor(unknown) = %q, want %q", got, XCursorArrowDefault)
		}
	})
}

func TestDefaultSeamsNormalizeEvent(t *testing.T) {
	s := DefaultSeams()
	// Smoke test: NormalizeEvent is wired (full coverage in events_test.go).
	ne := s.NormalizeEvent(X11Event{Type: KeyPress, Keycode: 38})
	if ne.EventType != core.EventKeyDown {
		t.Errorf("EventType = %q, want %q", ne.EventType, core.EventKeyDown)
	}
	if ne.Keycode != 38 {
		t.Errorf("Keycode = %d, want 38", ne.Keycode)
	}
	if !ne.SourceX11 {
		t.Errorf("SourceX11 = false, want true")
	}
}

// ---------------------------------------------------------------------------
// Seam injection (fake-adapter pattern)
// ---------------------------------------------------------------------------

func TestSeamsAreReplaceable(t *testing.T) {
	// Replace every seam with a fake and verify the fakes are called.
	normalizeCalled := false
	dpiCalled := false
	cursorCalled := false
	eventCalled := false

	s := Seams{
		NormalizeConfig: func(cfg *core.WindowConfig) {
			normalizeCalled = true
			// Custom: always set to 320x200.
			cfg.Width = 320
			cfg.Height = 200
		},
		GetDPI: func() DPIConfig {
			dpiCalled = true
			return DPIConfig{X: 144, Y: 144}
		},
		MapCursor: func(shape core.CursorShape) string {
			cursorCalled = true
			return "fancy_cursor"
		},
		NormalizeEvent: func(ev X11Event) NormalizedEvent {
			eventCalled = true
			return NormalizedEvent{EventType: core.EventClick, SourceX11: true}
		},
	}

	// Verify NormalizeConfig fake.
	cfg := core.WindowConfig{Width: 999, Height: 999}
	s.NormalizeConfig(&cfg)
	if !normalizeCalled {
		t.Error("NormalizeConfig fake was not called")
	}
	if cfg.Width != 320 || cfg.Height != 200 {
		t.Errorf("NormalizeConfig produced (%d, %d), want (320, 200)", cfg.Width, cfg.Height)
	}

	// Verify GetDPI fake.
	dpi := s.GetDPI()
	if !dpiCalled {
		t.Error("GetDPI fake was not called")
	}
	if dpi.X != 144 || dpi.Y != 144 {
		t.Errorf("GetDPI = (%f, %f), want (144, 144)", dpi.X, dpi.Y)
	}

	// Verify MapCursor fake.
	got := s.MapCursor(core.CursorHand)
	if !cursorCalled {
		t.Error("MapCursor fake was not called")
	}
	if got != "fancy_cursor" {
		t.Errorf("MapCursor = %q, want %q", got, "fancy_cursor")
	}

	// Verify NormalizeEvent fake.
	ne := s.NormalizeEvent(X11Event{})
	if !eventCalled {
		t.Error("NormalizeEvent fake was not called")
	}
	if ne.EventType != core.EventClick {
		t.Errorf("NormalizeEvent type = %q, want %q", ne.EventType, core.EventClick)
	}
}

// ---------------------------------------------------------------------------
// DPIConfig normalization
// ---------------------------------------------------------------------------

func TestNormalizeDPIConfig(t *testing.T) {
	t.Run("zero values become default", func(t *testing.T) {
		dpi := DPIConfig{}
		NormalizeDPIConfig(&dpi)
		if dpi.X != DefaultDPI {
			t.Errorf("X = %f, want %f", dpi.X, DefaultDPI)
		}
		if dpi.Y != DefaultDPI {
			t.Errorf("Y = %f, want %f", dpi.Y, DefaultDPI)
		}
	})

	t.Run("negative values become default", func(t *testing.T) {
		dpi := DPIConfig{X: -1, Y: -72}
		NormalizeDPIConfig(&dpi)
		if dpi.X != DefaultDPI {
			t.Errorf("X = %f, want %f", dpi.X, DefaultDPI)
		}
		if dpi.Y != DefaultDPI {
			t.Errorf("Y = %f, want %f", dpi.Y, DefaultDPI)
		}
	})

	t.Run("valid values preserved", func(t *testing.T) {
		dpi := DPIConfig{X: 144, Y: 120}
		NormalizeDPIConfig(&dpi)
		if dpi.X != 144 {
			t.Errorf("X = %f, want 144", dpi.X)
		}
		if dpi.Y != 120 {
			t.Errorf("Y = %f, want 120", dpi.Y)
		}
	})

	t.Run("mixed valid and zero", func(t *testing.T) {
		dpi := DPIConfig{X: 144, Y: 0}
		NormalizeDPIConfig(&dpi)
		if dpi.X != 144 {
			t.Errorf("X = %f, want 144", dpi.X)
		}
		if dpi.Y != DefaultDPI {
			t.Errorf("Y = %f, want %f", dpi.Y, DefaultDPI)
		}
	})
}

// ---------------------------------------------------------------------------
// Cursor mapping (direct function)
// ---------------------------------------------------------------------------

func TestMapCursor(t *testing.T) {
	tests := []struct {
		shape core.CursorShape
		want  string
	}{
		{core.CursorArrow, XCursorArrow},
		{core.CursorText, XCursorText},
		{core.CursorHand, XCursorHand},
		{core.CursorCrosshair, XCursorCrosshair},
		{core.CursorPointer, XCursorPointer},
		{core.CursorWait, XCursorWait},
		{core.CursorResizeNS, XCursorResizeNS},
		{core.CursorResizeEW, XCursorResizeEW},
		{core.CursorNotAllowed, XCursorNotAllowed},
	}
	for _, tt := range tests {
		got := MapCursor(tt.shape)
		if got != tt.want {
			t.Errorf("MapCursor(%v) = %q, want %q", tt.shape, got, tt.want)
		}
	}
}

func TestMapCursorUnknown(t *testing.T) {
	var unknown core.CursorShape = 99
	got := MapCursor(unknown)
	if got != XCursorArrowDefault {
		t.Errorf("MapCursor(%d) = %q, want %q", unknown, got, XCursorArrowDefault)
	}
}
