package cursor

import "testing"

func TestShapeString(t *testing.T) {
	tests := []struct {
		shape Shape
		want  string
	}{
		{Arrow, "arrow"},
		{Text, "text"},
		{Hand, "hand"},
		{Crosshair, "crosshair"},
		{Pointer, "pointer"},
		{Wait, "wait"},
		{ResizeNS, "resize-ns"},
		{ResizeEW, "resize-ew"},
		{NotAllowed, "not-allowed"},
	}

	for _, tt := range tests {
		got := tt.shape.String()
		if got != tt.want {
			t.Errorf("Shape(%d).String() = %q, want %q", tt.shape, got, tt.want)
		}
	}
}

func TestShapeUnknownDefaultsToArrow(t *testing.T) {
	var s Shape = 99
	if got := s.String(); got != "arrow" {
		t.Errorf("unknown Shape.String(): want %q, got %q", "arrow", got)
	}
}

func TestShapeZeroValue(t *testing.T) {
	var s Shape
	if s != Arrow {
		t.Errorf("zero value Shape = %d, want %d (Arrow)", s, Arrow)
	}
	if got := s.String(); got != "arrow" {
		t.Errorf("zero Shape.String() = %q, want %q", got, "arrow")
	}
}
