package styles

import "testing"

func TestColor_String(t *testing.T) {
	tests := []struct {
		c    Color
		want string
	}{
		{NewColor(255, 0, 0, 255), "rgba(255,0,0,255)"},
		{NewColor(0, 255, 0, 128), "rgba(0,255,0,128)"},
		{NewColor(0, 0, 255, 255), "rgba(0,0,255,255)"},
		{NewColor(0, 0, 0, 0), "rgba(0,0,0,0)"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := tt.c.String()
			if got != tt.want {
				t.Errorf("Color.String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestColor_RGBA(t *testing.T) {
	r, g, b, a := uint8(10), uint8(20), uint8(30), uint8(40)
	c := NewColor(r, g, b, a)
	cr, cg, cb, ca := c.RGBA()
	if cr != r || cg != g || cb != b || ca != a {
		t.Errorf("RGBA() = (%d,%d,%d,%d), want (%d,%d,%d,%d)", cr, cg, cb, ca, r, g, b, a)
	}
}

func TestStyleBuilder(t *testing.T) {
	d := New(
		WithBackground(NewColor(255, 0, 0, 255)),
		WithForeground(NewColor(0, 0, 0, 255)),
		WithOpacity(0.5),
		WithSize(100, 200),
		WithPadding(8),
		WithMargin(4),
		WithBorder(NewColor(10, 20, 30, 255), 1),
		WithRadius(7),
		WithVerticalGradient(NewColor(30, 40, 50, 255), NewColor(20, 30, 40, 255)),
		WithShadow(0, 4, 8, NewColor(0, 0, 0, 96)),
	)
	if d.Background.String() != "rgba(255,0,0,255)" {
		t.Error("WithBackground not applied")
	}
	if d.Foreground.String() != "rgba(0,0,0,255)" {
		t.Error("WithForeground not applied")
	}
	if d.Opacity != 0.5 {
		t.Error("WithOpacity not applied")
	}
	if d.Width != 100 || d.Height != 200 {
		t.Error("WithSize not applied")
	}
	if d.Padding != [4]float64{8, 8, 8, 8} {
		t.Error("WithPadding not applied")
	}
	if d.Margin != [4]float64{4, 4, 4, 4} {
		t.Error("WithMargin not applied")
	}
	if d.Border.Width != 1 || d.Border.Color.String() != "rgba(10,20,30,255)" {
		t.Error("WithBorder not applied")
	}
	if d.Radius != 7 {
		t.Error("WithRadius not applied")
	}
	if !d.Gradient.Enabled || d.Gradient.From.String() != "rgba(30,40,50,255)" || d.Gradient.To.String() != "rgba(20,30,40,255)" {
		t.Error("WithVerticalGradient not applied")
	}
	if d.Gradient.Direction != GradientDown || len(d.Gradient.Stops) != 2 {
		t.Error("WithVerticalGradient did not create down linear stops")
	}
	if d.Shadow.OffsetY != 4 || d.Shadow.Blur != 8 || d.Shadow.Color.String() != "rgba(0,0,0,96)" {
		t.Error("WithShadow not applied")
	}
}

func TestStyleBuilderDefaults(t *testing.T) {
	d := New()
	if d.Opacity != 1.0 {
		t.Errorf("default Opacity = %v, want 1.0", d.Opacity)
	}
	if d.TextWrap != TextWrapInherit {
		t.Errorf("default TextWrap = %v, want TextWrapInherit", d.TextWrap)
	}
}

func TestStyleBuilderTextWrap(t *testing.T) {
	d := New(WithTextWrap(TextWrapWrap))
	if d.TextWrap != TextWrapWrap {
		t.Fatalf("TextWrap = %v, want TextWrapWrap", d.TextWrap)
	}
}

func TestWithLinearGradientBuildsDirectionalStops(t *testing.T) {
	left := NewColor(10, 20, 30, 255)
	mid := NewColor(40, 50, 60, 255)
	right := NewColor(70, 80, 90, 255)
	d := New(WithLinearGradient(GradientRight, left, mid, right))

	if !d.Gradient.Enabled {
		t.Fatal("linear gradient disabled")
	}
	if d.Gradient.Direction != GradientRight {
		t.Fatalf("direction = %v, want GradientRight", d.Gradient.Direction)
	}
	if len(d.Gradient.Stops) != 3 {
		t.Fatalf("stops = %d, want 3", len(d.Gradient.Stops))
	}
	if d.Gradient.Stops[1].Color != mid || d.Gradient.Stops[1].Offset != 0.5 {
		t.Fatalf("middle stop = %+v, want color %v at 0.5", d.Gradient.Stops[1], mid)
	}
}

func TestRegistryResolveInheritsVisualFields(t *testing.T) {
	r := NewRegistry()
	r.Register("parent",
		WithBorder(NewColor(10, 20, 30, 255), 2),
		WithRadius(8),
		WithVerticalGradient(NewColor(30, 40, 50, 255), NewColor(20, 30, 40, 255)),
		WithShadow(0, 5, 10, NewColor(0, 0, 0, 80)),
		WithTextWrap(TextWrapWrap),
	)
	r.Register("child", WithParent("parent"), WithForeground(NewColor(255, 255, 255, 255)))

	rs, ok := r.Resolve("child")
	if !ok {
		t.Fatal("Resolve(child) failed")
	}
	if rs.Border.Width != 2 || rs.Radius != 8 || !rs.Gradient.Enabled || rs.Shadow.Blur != 10 {
		t.Fatalf("visual fields not inherited: %+v", rs.Descriptor)
	}
	if rs.TextWrap != TextWrapWrap {
		t.Fatalf("TextWrap = %v, want TextWrapWrap", rs.TextWrap)
	}
}
