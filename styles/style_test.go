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
}

func TestStyleBuilderDefaults(t *testing.T) {
	d := New()
	if d.Opacity != 1.0 {
		t.Errorf("default Opacity = %v, want 1.0", d.Opacity)
	}
}
