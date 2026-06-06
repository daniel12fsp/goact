package core

import (
	"testing"
)

func TestSizeExprValid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		expr SizeExpr
		want bool
	}{
		{ParseSizeExpr("", AxisWidth), false},
		{ParseSizeExpr("  ", AxisWidth), false},
		{ParseSizeExpr("32", AxisWidth), true},
		{ParseSizeExpr("32px", AxisWidth), true},
		{ParseSizeExpr("100%", AxisWidth), true},
		{ParseSizeExpr("50%", AxisHeight), true},
	}
	for _, tt := range tests {
		got := tt.expr.Valid()
		if got != tt.want {
			t.Errorf("SizeExpr(%q).Valid() = %v, want %v", tt.expr.Raw, got, tt.want)
		}
	}
}

func TestSizeExprIsPercentage(t *testing.T) {
	t.Parallel()
	tests := []struct {
		raw  string
		want bool
	}{
		{"32", false},
		{"32px", false},
		{"100%", true},
		{"50%", true},
		{"0%", true},
	}
	for _, tt := range tests {
		expr := ParseSizeExpr(tt.raw, AxisWidth)
		got := expr.IsPercentage()
		if got != tt.want {
			t.Errorf("IsPercentage(%q) = %v, want %v", tt.raw, got, tt.want)
		}
	}
}

func TestSizeExprIsPixels(t *testing.T) {
	t.Parallel()
	tests := []struct {
		raw  string
		want bool
	}{
		{"32", true},
		{"32px", true},
		{"100%", false},
		{"abc", false},
	}
	for _, tt := range tests {
		expr := ParseSizeExpr(tt.raw, AxisWidth)
		got := expr.IsPixels()
		if got != tt.want {
			t.Errorf("IsPixels(%q) = %v, want %v", tt.raw, got, tt.want)
		}
	}
}

func TestSizeExprResolvePixels(t *testing.T) {
	t.Parallel()
	tests := []struct {
		raw    string
		base   int
		want   int
		errMsg string // empty means expect success
	}{
		{"32", 0, 32, ""},
		{"32px", 0, 32, ""},
		{"1", 0, 1, ""},
		{"0", 0, 0, "must be >= 1"},
		{"-5", 0, 0, "must be >= 1"},
		{"abc", 0, 0, "invalid pixel expression"},
		{"", 0, 0, "empty expression"},
	}
	for _, tt := range tests {
		expr := ParseSizeExpr(tt.raw, AxisWidth)
		got, err := expr.Resolve(tt.base)
		if tt.errMsg != "" {
			if err == nil {
				t.Errorf("Resolve(%q) expected error containing %q", tt.raw, tt.errMsg)
			} else if !contains(err.Error(), tt.errMsg) {
				t.Errorf("Resolve(%q) error = %v, want containing %q", tt.raw, err, tt.errMsg)
			}
		} else {
			if err != nil {
				t.Errorf("Resolve(%q) unexpected error: %v", tt.raw, err)
			}
			if got != tt.want {
				t.Errorf("Resolve(%q) = %d, want %d", tt.raw, got, tt.want)
			}
		}
	}
}

func TestSizeExprResolvePercentages(t *testing.T) {
	t.Parallel()
	tests := []struct {
		raw    string
		base   int
		want   int
		errMsg string
	}{
		{"50%", 1000, 500, ""},
		{"100%", 800, 800, ""},
		{"25%", 200, 50, ""},
		{"1%", 100, 1, ""},
		{"0%", 100, 0, "out of range"},
		{"101%", 100, 0, "out of range"},
		{"-10%", 100, 0, "out of range"},
		{"50%", -1, 0, "without positive base size"},
		{"50%", 0, 0, "without positive base size"},
	}
	for _, tt := range tests {
		expr := ParseSizeExpr(tt.raw, AxisWidth)
		got, err := expr.Resolve(tt.base)
		if tt.errMsg != "" {
			if err == nil {
				t.Errorf("Resolve(%q) expected error containing %q", tt.raw, tt.errMsg)
			} else if !contains(err.Error(), tt.errMsg) {
				t.Errorf("Resolve(%q) error = %v, want containing %q", tt.raw, err, tt.errMsg)
			}
		} else {
			if err != nil {
				t.Errorf("Resolve(%q) unexpected error: %v", tt.raw, err)
			}
			if got != tt.want {
				t.Errorf("Resolve(%q base=%d) = %d, want %d", tt.raw, tt.base, got, tt.want)
			}
		}
	}
}

func TestSizeExprResolveClampMinimum(t *testing.T) {
	t.Parallel()
	// 1% of 50 = 0.5 floor → 0, but clamped to 1.
	expr := ParseSizeExpr("1%", AxisWidth)
	got, err := expr.Resolve(50)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got < 1 {
		t.Errorf("resolved value %d should be clamped to minimum 1", got)
	}
}

func TestResolveSizeExprConvenience(t *testing.T) {
	t.Parallel()
	expr, err := ResolveSizeExpr("640", AxisWidth, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if expr.ResolvedPixels != 640 {
		t.Errorf("ResolvedPixels = %d, want %d", expr.ResolvedPixels, 640)
	}
	if expr.Axis != AxisWidth {
		t.Errorf("Axis = %v, want %v", expr.Axis, AxisWidth)
	}
}

func TestResolveSizeExprError(t *testing.T) {
	t.Parallel()
	_, err := ResolveSizeExpr("", AxisWidth, 0)
	if err == nil {
		t.Fatal("expected error for empty expression")
	}
}

func TestSizeExprPixelSizePanicsBeforeResolve(t *testing.T) {
	t.Parallel()
	expr := ParseSizeExpr("32", AxisWidth)
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic from PixelSize() on unresolved expr")
		}
	}()
	// This should panic.
	_ = expr.PixelSize()
}

func TestSizeExprPixelSizeAfterResolve(t *testing.T) {
	t.Parallel()
	expr, err := ResolveSizeExpr("32", AxisWidth, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := expr.PixelSize()
	if got != 32 {
		t.Errorf("PixelSize() = %d, want %d", got, 32)
	}
}

func TestAxisString(t *testing.T) {
	t.Parallel()
	if AxisWidth.String() != "width" {
		t.Errorf("AxisWidth.String() = %q, want %q", AxisWidth.String(), "width")
	}
	if AxisHeight.String() != "height" {
		t.Errorf("AxisHeight.String() = %q, want %q", AxisHeight.String(), "height")
	}
	if Axis(99).String() != "unknown" {
		t.Errorf("Axis(99).String() = %q, want %q", Axis(99).String(), "unknown")
	}
}

func TestErrInvalidConfig(t *testing.T) {
	t.Parallel()
	err := ErrInvalidConfig("test error")
	if err.Error() != "core: config [test error]" {
		t.Errorf("ErrInvalidConfig.Error() = %q, want %q", err.Error(), "core: config [test error]")
	}
}

func TestErrInvalidTransition(t *testing.T) {
	t.Parallel()
	err := ErrInvalidTransition("bad transition")
	if err.Error() != "core: transition [bad transition]" {
		t.Errorf("ErrInvalidTransition.Error() = %q, want %q", err.Error(), "core: transition [bad transition]")
	}
}

// contains reports whether substr is in s.
func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

// searchString is a simple substring search without importing strings.
func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
