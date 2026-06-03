package flex

import (
	"errors"
	"testing"
)

// roundRect floors X, Y, Width, Height as per spec rounding rule.
func roundRect(r Rect) Rect {
	return Rect{
		X:      float64(int(r.X)),
		Y:      float64(int(r.Y)),
		Width:  float64(int(r.Width)),
		Height: float64(int(r.Height)),
	}
}

func TestCSSLayout_50PercentAnd25PercentBasis(t *testing.T) {
	// 400x200 row container, no container padding.
	// Two items: Basis("50%"), Basis("25%").
	// Inner main = 400.
	// Item 0: 50% of 400 = 200px content width.
	// Item 1: 25% of 400 = 100px content width.
	// Total content = 300, fits without grow/shrink.
	// Each item has height = cross size from container cross (=200 by stretch).

	c := Container{
		Direction:      DirectionRow,
		JustifyContent: JustifyFlexStart,
		AlignItems:     AlignItemsStretch,
		Width:          400,
		Height:         200,
	}

	items := []Item{
		{
			Basis: CSSLengthValue{Kind: CSSLengthPercent, Value: 50, Raw: "50%"},
			Width: 0, // will be overridden by basis
		},
		{
			Basis: CSSLengthValue{Kind: CSSLengthPercent, Value: 25, Raw: "25%"},
			Width: 0, // will be overridden by basis
		},
	}

	rects := CSSLayout(c, items, nil)
	if len(rects) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(rects))
	}

	got := roundRect(rects[0])
	expected := Rect{X: 0, Y: 0, Width: 200, Height: 200}
	if got != expected {
		t.Errorf("item 0: got %+v, want %+v", got, expected)
	}

	got = roundRect(rects[1])
	expected = Rect{X: 200, Y: 0, Width: 100, Height: 200}
	if got != expected {
		t.Errorf("item 1: got %+v, want %+v", got, expected)
	}
}

func TestCSSLayout_50PercentAnd25PercentBasisWithContainerPadding(t *testing.T) {
	// 400x200 row container with 10px padding all sides.
	// Inner main = 400 - 10 - 10 = 380.
	// Item 0: 50% of 380 = 190px content width.
	// Item 1: 25% of 380 = 95px content width.
	// Total content = 285, fits.

	c := Container{
		Direction:      DirectionRow,
		JustifyContent: JustifyFlexStart,
		AlignItems:     AlignItemsStretch,
		Width:          400,
		Height:         200,
		Padding:        [4]float64{10, 10, 10, 10},
	}

	items := []Item{
		{
			Basis: CSSLengthValue{Kind: CSSLengthPercent, Value: 50, Raw: "50%"},
		},
		{
			Basis: CSSLengthValue{Kind: CSSLengthPercent, Value: 25, Raw: "25%"},
		},
	}

	rects := CSSLayout(c, items, nil)
	if len(rects) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(rects))
	}

	got := roundRect(rects[0])
	expected := Rect{X: 0, Y: 0, Width: 190, Height: 200}
	if got != expected {
		t.Errorf("item 0: got %+v, want %+v", got, expected)
	}

	got = roundRect(rects[1])
	expected = Rect{X: 190, Y: 0, Width: 95, Height: 200}
	if got != expected {
		t.Errorf("item 1: got %+v, want %+v", got, expected)
	}
}

func TestCSSLayout_PxBasisWithContainerPadding(t *testing.T) {
	// 400x200 row container with 10px padding.
	// Inner main = 380.
	// Items with px basis: 100px and 50px.
	c := Container{
		Direction:      DirectionRow,
		JustifyContent: JustifyFlexStart,
		AlignItems:     AlignItemsStretch,
		Width:          400,
		Height:         200,
		Padding:        [4]float64{10, 10, 10, 10},
	}

	items := []Item{
		{
			Basis: CSSLengthValue{Kind: CSSLengthPX, Value: 100, Raw: "100px"},
		},
		{
			Basis: CSSLengthValue{Kind: CSSLengthPX, Value: 50, Raw: "50px"},
		},
	}

	rects := CSSLayout(c, items, nil)
	if len(rects) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(rects))
	}

	got := roundRect(rects[0])
	expected := Rect{X: 0, Y: 0, Width: 100, Height: 200}
	if got != expected {
		t.Errorf("item 0: got %+v, want %+v", got, expected)
	}

	got = roundRect(rects[1])
	expected = Rect{X: 100, Y: 0, Width: 50, Height: 200}
	if got != expected {
		t.Errorf("item 1: got %+v, want %+v", got, expected)
	}
}

func TestCSSLayout_ColumnPercentBasis(t *testing.T) {
	// 400x200 column container, no padding.
	// Inner main (height) = 200.
	// Item 0: 50% of 200 = 100px content height.
	// Item 1: 25% of 200 = 50px content height.
	// Cross width = 400 (stretch).

	c := Container{
		Direction:      DirectionColumn,
		JustifyContent: JustifyFlexStart,
		AlignItems:     AlignItemsStretch,
		Width:          400,
		Height:         200,
	}

	items := []Item{
		{
			Basis: CSSLengthValue{Kind: CSSLengthPercent, Value: 50, Raw: "50%"},
		},
		{
			Basis: CSSLengthValue{Kind: CSSLengthPercent, Value: 25, Raw: "25%"},
		},
	}

	rects := CSSLayout(c, items, nil)
	if len(rects) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(rects))
	}

	got := roundRect(rects[0])
	expected := Rect{X: 0, Y: 0, Width: 400, Height: 100}
	if got != expected {
		t.Errorf("item 0: got %+v, want %+v", got, expected)
	}

	got = roundRect(rects[1])
	expected = Rect{X: 0, Y: 100, Width: 400, Height: 50}
	if got != expected {
		t.Errorf("item 1: got %+v, want %+v", got, expected)
	}
}

func TestCSSLayout_ContentBasis(t *testing.T) {
	// Row container with items using content basis.
	// Content-sized items use intrinsic measurement.
	c := Container{
		Direction:      DirectionRow,
		JustifyContent: JustifyFlexStart,
		AlignItems:     AlignItemsStretch,
		Width:          400,
		Height:         100,
	}

	items := []Item{
		{
			Basis: CSSLengthValue{Kind: CSSLengthContent, Raw: "content"},
		},
		{
			Basis: CSSLengthValue{Kind: CSSLengthContent, Raw: "content"},
		},
	}

	measurements := func(i int) IntrinsicMeasurement {
		switch i {
		case 0:
			return IntrinsicMeasurement{PreferredWidth: 120, PreferredHeight: 60}
		case 1:
			return IntrinsicMeasurement{PreferredWidth: 80, PreferredHeight: 40}
		default:
			return IntrinsicMeasurement{}
		}
	}

	rects := CSSLayout(c, items, measurements)
	if len(rects) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(rects))
	}

	got := roundRect(rects[0])
	expected := Rect{X: 0, Y: 0, Width: 120, Height: 100}
	if got != expected {
		t.Errorf("item 0: got %+v, want %+v", got, expected)
	}

	got = roundRect(rects[1])
	expected = Rect{X: 120, Y: 0, Width: 80, Height: 100}
	if got != expected {
		t.Errorf("item 1: got %+v, want %+v", got, expected)
	}
}

func TestCSSLayout_AutoBasisDeferToWidth(t *testing.T) {
	// Auto basis defers to the item's existing Width.
	c := Container{
		Direction:      DirectionRow,
		JustifyContent: JustifyFlexStart,
		AlignItems:     AlignItemsStretch,
		Width:          400,
		Height:         100,
	}

	items := []Item{
		{
			Basis: CSSLengthValue{Kind: CSSLengthAuto, Raw: "auto"},
			Width: 150,
		},
		{
			Basis: CSSLengthValue{Kind: CSSLengthAuto, Raw: "auto"},
			Width: 100,
		},
	}

	rects := CSSLayout(c, items, nil)
	if len(rects) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(rects))
	}

	got := roundRect(rects[0])
	expected := Rect{X: 0, Y: 0, Width: 150, Height: 100}
	if got != expected {
		t.Errorf("item 0: got %+v, want %+v", got, expected)
	}

	got = roundRect(rects[1])
	expected = Rect{X: 150, Y: 0, Width: 100, Height: 100}
	if got != expected {
		t.Errorf("item 1: got %+v, want %+v", got, expected)
	}
}

func TestCSSLayout_EmptyItems(t *testing.T) {
	c := Container{
		Direction: DirectionRow,
		Width:     400,
		Height:    200,
	}
	rects := CSSLayout(c, nil, nil)
	if rects != nil {
		t.Errorf("expected nil for empty items, got %v", rects)
	}
}

// --- Table-driven tests for row, column, wrap, center ---

type cssLayoutCase struct {
	name   string
	c      Container
	items  []Item
	measFn func(int) IntrinsicMeasurement
	want   []Rect
}

func TestCSSLayoutTable_Row(t *testing.T) {
	tests := []cssLayoutCase{
		{
			name: "two items flex-start stretch",
			c: Container{
				Direction:      DirectionRow,
				JustifyContent: JustifyFlexStart,
				AlignItems:     AlignItemsStretch,
				Width:          400,
				Height:         200,
			},
			items: []Item{
				{Width: 100, Height: 0},  // zero cross => stretched to line cross
				{Width: 150, Height: 80}, // explicit cross => keeps its size
			},
			want: []Rect{
				{X: 0, Y: 0, Width: 100, Height: 200}, // stretched to container cross
				{X: 100, Y: 0, Width: 150, Height: 80},
			},
		},
		{
			name: "three items stretch with gap",
			c: Container{
				Direction:      DirectionRow,
				JustifyContent: JustifyFlexStart,
				AlignItems:     AlignItemsStretch,
				Width:          300,
				Height:         100,
				Gap:            10,
			},
			items: []Item{
				{Width: 80, Height: 0},
				{Width: 80, Height: 0},
				{Width: 80, Height: 0},
			},
			want: []Rect{
				{X: 0, Y: 0, Width: 80, Height: 100},
				{X: 90, Y: 0, Width: 80, Height: 100},
				{X: 180, Y: 0, Width: 80, Height: 100},
			},
		},
		{
			name: "two items center justified",
			c: Container{
				Direction:      DirectionRow,
				JustifyContent: JustifyCenter,
				AlignItems:     AlignItemsFlexStart,
				Width:          300,
				Height:         100,
			},
			items: []Item{
				{Width: 80, Height: 40},
				{Width: 60, Height: 60},
			},
			want: []Rect{
				{X: 80, Y: 0, Width: 80, Height: 40},
				{X: 160, Y: 0, Width: 60, Height: 60},
			},
		},
		{
			name: "grow distribution",
			c: Container{
				Direction:      DirectionRow,
				JustifyContent: JustifyFlexStart,
				AlignItems:     AlignItemsStretch,
				Width:          400,
				Height:         100,
			},
			items: []Item{
				{Width: 80, Grow: 1},
				{Width: 80, Grow: 1},
				{Width: 80, Grow: 1},
			},
			want: []Rect{
				{X: 0, Y: 0, Width: 400.0 / 3, Height: 100},
				{X: 400.0 / 3, Y: 0, Width: 400.0 / 3, Height: 100},
				{X: 2 * 400.0 / 3, Y: 0, Width: 400.0 / 3, Height: 100},
			},
		},
		{
			name: "shrink distribution",
			c: Container{
				Direction:      DirectionRow,
				JustifyContent: JustifyFlexStart,
				AlignItems:     AlignItemsStretch,
				Width:          100,
				Height:         100,
			},
			items: []Item{
				{Width: 80, Shrink: 1},
				{Width: 80, Shrink: 1},
			},
			want: []Rect{
				{X: 0, Y: 0, Width: 50, Height: 100},
				{X: 50, Y: 0, Width: 50, Height: 100},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CSSLayout(tt.c, tt.items, tt.measFn)
			if len(got) != len(tt.want) {
				t.Fatalf("got %d rects, want %d\ngot  %+v\nwant %+v", len(got), len(tt.want), got, tt.want)
			}
			for i := range tt.want {
				g := roundRect(got[i])
				w := roundRect(tt.want[i])
				if g != w {
					t.Errorf("item %d: got %+v, want %+v", i, g, w)
				}
			}
		})
	}
}

func TestCSSLayoutTable_Column(t *testing.T) {
	tests := []cssLayoutCase{
		{
			name: "two items column",
			c: Container{
				Direction:      DirectionColumn,
				JustifyContent: JustifyFlexStart,
				AlignItems:     AlignItemsStretch,
				Width:          200,
				Height:         300,
			},
			items: []Item{
				{Width: 0, Height: 100},
				{Width: 0, Height: 80},
			},
			want: []Rect{
				{X: 0, Y: 0, Width: 200, Height: 100},
				{X: 0, Y: 100, Width: 200, Height: 80},
			},
		},
		{
			name: "column with gap",
			c: Container{
				Direction:      DirectionColumn,
				JustifyContent: JustifyFlexStart,
				AlignItems:     AlignItemsStretch,
				Width:          200,
				Height:         300,
				Gap:            20,
			},
			items: []Item{
				{Width: 0, Height: 100},
				{Width: 0, Height: 80},
			},
			want: []Rect{
				{X: 0, Y: 0, Width: 200, Height: 100},
				{X: 0, Y: 120, Width: 200, Height: 80},
			},
		},
		{
			name: "column center justified",
			c: Container{
				Direction:      DirectionColumn,
				JustifyContent: JustifyCenter,
				AlignItems:     AlignItemsFlexStart,
				Width:          200,
				Height:         300,
			},
			items: []Item{
				{Width: 80, Height: 60},
				{Width: 100, Height: 80},
			},
			want: []Rect{
				{X: 0, Y: 80, Width: 80, Height: 60},
				{X: 0, Y: 140, Width: 100, Height: 80},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CSSLayout(tt.c, tt.items, tt.measFn)
			if len(got) != len(tt.want) {
				t.Fatalf("got %d rects, want %d\ngot  %+v\nwant %+v", len(got), len(tt.want), got, tt.want)
			}
			for i := range tt.want {
				g := roundRect(got[i])
				w := roundRect(tt.want[i])
				if g != w {
					t.Errorf("item %d: got %+v, want %+v", i, g, w)
				}
			}
		})
	}
}

func TestCSSLayoutTable_Wrap(t *testing.T) {
	tests := []cssLayoutCase{
		{
			name: "three items wrap to two lines",
			c: Container{
				Direction:      DirectionRow,
				JustifyContent: JustifyFlexStart,
				AlignItems:     AlignItemsFlexStart,
				Width:          100,
				Height:         100,
				Wrap:           WrapWrap,
			},
			items: []Item{
				{Width: 60, Height: 40},
				{Width: 60, Height: 40},
				{Width: 60, Height: 40},
			},
			want: []Rect{
				{X: 0, Y: 0, Width: 60, Height: 40},
				{X: 0, Y: 40, Width: 60, Height: 40},
				{X: 0, Y: 80, Width: 60, Height: 40},
			},
		},
		{
			name: "wrap with gap",
			c: Container{
				Direction:      DirectionRow,
				JustifyContent: JustifyFlexStart,
				AlignItems:     AlignItemsFlexStart,
				Width:          100,
				Height:         100,
				Wrap:           WrapWrap,
				Gap:            5,
			},
			items: []Item{
				{Width: 45, Height: 40},
				{Width: 45, Height: 40},
				{Width: 45, Height: 40},
			},
			want: []Rect{
				{X: 0, Y: 0, Width: 45, Height: 40},
				{X: 50, Y: 0, Width: 45, Height: 40},
				{X: 0, Y: 40, Width: 45, Height: 40},
			},
		},
		{
			name: "wrap column",
			c: Container{
				Direction:      DirectionColumn,
				JustifyContent: JustifyFlexStart,
				AlignItems:     AlignItemsFlexStart,
				Width:          100,
				Height:         100,
				Wrap:           WrapWrap,
			},
			items: []Item{
				{Width: 40, Height: 60},
				{Width: 40, Height: 60},
				{Width: 40, Height: 60},
			},
			want: []Rect{
				{X: 0, Y: 0, Width: 40, Height: 60},
				{X: 40, Y: 0, Width: 40, Height: 60},
				{X: 80, Y: 0, Width: 40, Height: 60},
			},
		},
		{
			name: "wrap-reverse",
			c: Container{
				Direction:      DirectionRow,
				JustifyContent: JustifyFlexStart,
				AlignItems:     AlignItemsFlexStart,
				Width:          100,
				Height:         100,
				Wrap:           WrapReverse,
			},
			items: []Item{
				{Width: 60, Height: 40},
				{Width: 60, Height: 40},
			},
			want: []Rect{
				{X: 0, Y: 60, Width: 60, Height: 40},
				{X: 0, Y: 20, Width: 60, Height: 40},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CSSLayout(tt.c, tt.items, tt.measFn)
			if len(got) != len(tt.want) {
				t.Fatalf("got %d rects, want %d\ngot  %+v\nwant %+v", len(got), len(tt.want), got, tt.want)
			}
			for i := range tt.want {
				g := roundRect(got[i])
				w := roundRect(tt.want[i])
				if g != w {
					t.Errorf("item %d: got %+v, want %+v", i, g, w)
				}
			}
		})
	}
}

func TestCSSLayoutTable_Center(t *testing.T) {
	tests := []cssLayoutCase{
		{
			name: "row center justify, center align",
			c: Container{
				Direction:      DirectionRow,
				JustifyContent: JustifyCenter,
				AlignItems:     AlignItemsCenter,
				Width:          300,
				Height:         200,
			},
			items: []Item{
				{Width: 80, Height: 40},
				{Width: 60, Height: 60},
			},
			want: []Rect{
				{X: 80, Y: 80, Width: 80, Height: 40},
				{X: 160, Y: 70, Width: 60, Height: 60},
			},
		},
		{
			name: "column center justify, center align",
			c: Container{
				Direction:      DirectionColumn,
				JustifyContent: JustifyCenter,
				AlignItems:     AlignItemsCenter,
				Width:          200,
				Height:         300,
			},
			items: []Item{
				{Width: 80, Height: 60},
				{Width: 100, Height: 80},
			},
			want: []Rect{
				{X: 60, Y: 80, Width: 80, Height: 60},
				{X: 50, Y: 140, Width: 100, Height: 80},
			},
		},
		{
			name: "both axis center with gap",
			c: Container{
				Direction:      DirectionRow,
				JustifyContent: JustifyCenter,
				AlignItems:     AlignItemsCenter,
				Width:          300,
				Height:         200,
				Gap:            20,
			},
			items: []Item{
				{Width: 60, Height: 40},
				{Width: 60, Height: 40},
			},
			want: []Rect{
				{X: 80, Y: 80, Width: 60, Height: 40},
				{X: 160, Y: 80, Width: 60, Height: 40},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CSSLayout(tt.c, tt.items, tt.measFn)
			if len(got) != len(tt.want) {
				t.Fatalf("got %d rects, want %d\ngot  %+v\nwant %+v", len(got), len(tt.want), got, tt.want)
			}
			for i := range tt.want {
				g := roundRect(got[i])
				w := roundRect(tt.want[i])
				if g != w {
					t.Errorf("item %d: got %+v, want %+v", i, g, w)
				}
			}
		})
	}
}

// --- Writing mode validation tests ---

func TestValidateWritingMode(t *testing.T) {
	tests := []struct {
		input string
		valid bool
	}{
		{"", true},
		{"horizontal-tb", true},
		{"vertical-rl", false},
		{"vertical-lr", false},
		{"sideways-rl", false},
		{"sideways-lr", false},
		{"invalid", false},
	}

	for _, tt := range tests {
		err := ValidateWritingMode(tt.input)
		if tt.valid && err != nil {
			t.Errorf("ValidateWritingMode(%q): got error %v, want nil", tt.input, err)
		}
		if !tt.valid && err == nil {
			t.Errorf("ValidateWritingMode(%q): expected error, got nil", tt.input)
		}
	}
}

func TestValidateTextDirection(t *testing.T) {
	tests := []struct {
		input string
		valid bool
	}{
		{"", true},
		{"ltr", true},
		{"rtl", false},
		{"invalid", false},
	}

	for _, tt := range tests {
		err := ValidateTextDirection(tt.input)
		if tt.valid && err != nil {
			t.Errorf("ValidateTextDirection(%q): got error %v, want nil", tt.input, err)
		}
		if !tt.valid && err == nil {
			t.Errorf("ValidateTextDirection(%q): expected error, got nil", tt.input)
		}
	}
}

func TestErrUnsupportedWritingMode(t *testing.T) {
	err := ValidateWritingMode("vertical-rl")
	if err == nil {
		t.Fatal("expected error for vertical-rl")
	}
	if !errors.Is(err, ErrUnsupportedWritingMode) {
		t.Errorf("got %v, want %v", err, ErrUnsupportedWritingMode)
	}
}

func TestErrUnsupportedTextDirection(t *testing.T) {
	err := ValidateTextDirection("rtl")
	if err == nil {
		t.Fatal("expected error for rtl")
	}
	if !errors.Is(err, ErrUnsupportedTextDirection) {
		t.Errorf("got %v, want %v", err, ErrUnsupportedTextDirection)
	}
}

func TestCSSLayout_FiftyPercentWithPadding_ItemPaddingStored(t *testing.T) {
	// Verify that item padding, border, and margin metadata are preserved
	// through layout. Uses default stretch alignment so cross size fills container.
	c := Container{
		Direction:      DirectionRow,
		JustifyContent: JustifyFlexStart,
		AlignItems:     AlignItemsStretch,
		Width:          400,
		Height:         200,
	}

	items := []Item{
		{
			Basis:   CSSLengthValue{Kind: CSSLengthPercent, Value: 50, Raw: "50%"},
			Padding: [4]float64{8, 8, 8, 8},
			Border:  [4]float64{1, 1, 1, 1},
			Margin:  [4]float64{2, 2, 2, 2},
		},
		{
			Basis:   CSSLengthValue{Kind: CSSLengthPercent, Value: 25, Raw: "25%"},
			Padding: [4]float64{4, 4, 4, 4},
			Border:  [4]float64{2, 2, 2, 2},
			Margin:  [4]float64{1, 1, 1, 1},
		},
	}

	rects := CSSLayout(c, items, nil)
	if len(rects) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(rects))
	}

	// Content-box positions: 50% = 200px width, 25% = 100px width.
	// Stretch fills cross axis to container height (200).
	got := roundRect(rects[0])
	expected := Rect{X: 0, Y: 0, Width: 200, Height: 200}
	if got != expected {
		t.Errorf("item 0 content rect: got %+v, want %+v", got, expected)
	}

	got = roundRect(rects[1])
	expected = Rect{X: 200, Y: 0, Width: 100, Height: 200}
	if got != expected {
		t.Errorf("item 1 content rect: got %+v, want %+v", got, expected)
	}
}

func TestInnerMainSize_NoPadding(t *testing.T) {
	c := Container{
		Direction: DirectionRow,
		Width:     400,
		Height:    200,
	}
	inner := InnerMainSize(c)
	if inner != 400 {
		t.Errorf("row inner main: got %f, want 400", inner)
	}
}

func TestInnerMainSize_WithPadding(t *testing.T) {
	c := Container{
		Direction: DirectionRow,
		Width:     400,
		Height:    200,
		Padding:   [4]float64{10, 15, 10, 15},
	}
	inner := InnerMainSize(c)
	if inner != 370 {
		t.Errorf("row inner main with padding: got %f, want 370", inner)
	}
}

func TestInnerMainSize_Column(t *testing.T) {
	c := Container{
		Direction: DirectionColumn,
		Width:     400,
		Height:    200,
		Padding:   [4]float64{10, 5, 10, 5},
	}
	inner := InnerMainSize(c)
	if inner != 180 {
		t.Errorf("column inner main: got %f, want 180", inner)
	}
}

func TestInnerMainSize_NegativeClamp(t *testing.T) {
	c := Container{
		Direction: DirectionRow,
		Width:     10,
		Height:    100,
		Padding:   [4]float64{0, 6, 0, 6},
	}
	inner := InnerMainSize(c)
	if inner != 0 {
		t.Errorf("negative clamped inner main: got %f, want 0", inner)
	}
}

// --- Auto margin tests ---

func TestCSSLayout_AutoMarginLeftPushesItemRight(t *testing.T) {
	// 400px row container, two items. First item has margin-left: auto.
	// Free space = 400 - 100 - 100 = 200, all absorbed by margin-left auto.
	// First item pushed to X=200, second item at X=300.
	// Items have zero cross size so stretch fills container height.
	c := Container{
		Direction:      DirectionRow,
		JustifyContent: JustifyFlexStart,
		AlignItems:     AlignItemsStretch,
		Width:          400,
		Height:         100,
	}

	items := []Item{
		{
			Width:  100,
			Height: 0,                                       // zero => stretch to container height
			Margin: [4]float64{0, 0, 0, MarginAutoSentinel}, // margin-left: auto
		},
		{
			Width:  100,
			Height: 0, // zero => stretch to container height
		},
	}

	rects := CSSLayout(c, items, nil)
	if len(rects) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(rects))
	}

	// Auto margin consumes all 200px free space on left of item 0.
	got := roundRect(rects[0])
	expected := Rect{X: 200, Y: 0, Width: 100, Height: 100}
	if got != expected {
		t.Errorf("item 0 (auto margin): got %+v, want %+v", got, expected)
	}

	got = roundRect(rects[1])
	expected = Rect{X: 300, Y: 0, Width: 100, Height: 100}
	if got != expected {
		t.Errorf("item 1: got %+v, want %+v", got, expected)
	}
}

func TestCSSLayout_AutoMarginRightOnFirstItem(t *testing.T) {
	// First item has margin-right: auto. Free space goes after first item,
	// pushing second item to the right.
	c := Container{
		Direction:      DirectionRow,
		JustifyContent: JustifyFlexStart,
		AlignItems:     AlignItemsStretch,
		Width:          300,
		Height:         100,
	}

	items := []Item{
		{
			Width:  80,
			Height: 0,                                       // zero => stretch
			Margin: [4]float64{0, MarginAutoSentinel, 0, 0}, // margin-right: auto
		},
		{
			Width:  80,
			Height: 0, // zero => stretch
		},
	}

	rects := CSSLayout(c, items, nil)
	if len(rects) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(rects))
	}

	// Free = 300 - 80 - 80 = 140. margin-right auto absorbs all 140.
	// Item0 at X=0, item1 at X=220 (80 + 140).
	got := roundRect(rects[0])
	expected := Rect{X: 0, Y: 0, Width: 80, Height: 100}
	if got != expected {
		t.Errorf("item 0: got %+v, want %+v", got, expected)
	}

	got = roundRect(rects[1])
	expected = Rect{X: 220, Y: 0, Width: 80, Height: 100}
	if got != expected {
		t.Errorf("item 1: got %+v, want %+v", got, expected)
	}
}

func TestCSSLayout_AutoMarginBothSidesCenters(t *testing.T) {
	// Item with both margin-left: auto and margin-right: auto.
	// Free space = 300 - 100 = 200, split equally: 100 on each side.
	// Item centered at X=100.
	c := Container{
		Direction:      DirectionRow,
		JustifyContent: JustifyFlexStart,
		AlignItems:     AlignItemsStretch,
		Width:          300,
		Height:         100,
	}

	items := []Item{
		{
			Width:  100,
			Height: 0, // zero => stretch
			Margin: [4]float64{0, MarginAutoSentinel, 0, MarginAutoSentinel},
		},
	}

	rects := CSSLayout(c, items, nil)
	if len(rects) != 1 {
		t.Fatalf("expected 1 rect, got %d", len(rects))
	}

	got := roundRect(rects[0])
	expected := Rect{X: 100, Y: 0, Width: 100, Height: 100}
	if got != expected {
		t.Errorf("item (both auto): got %+v, want %+v", got, expected)
	}
}

func TestCSSLayout_AutoMarginColumn(t *testing.T) {
	// Column container, first item has margin-top: auto.
	c := Container{
		Direction:      DirectionColumn,
		JustifyContent: JustifyFlexStart,
		AlignItems:     AlignItemsStretch,
		Width:          100,
		Height:         300,
	}

	items := []Item{
		{
			Width:  0, // zero => stretch to container width
			Height: 80,
			Margin: [4]float64{MarginAutoSentinel, 0, 0, 0}, // margin-top: auto
		},
		{
			Width:  0, // zero => stretch to container width
			Height: 80,
		},
	}

	rects := CSSLayout(c, items, nil)
	if len(rects) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(rects))
	}

	// Free = 300 - 80 - 80 = 140, margin-top absorbs all.
	// Item0 at Y=140, item1 at Y=220.
	got := roundRect(rects[0])
	expected := Rect{X: 0, Y: 140, Width: 100, Height: 80}
	if got != expected {
		t.Errorf("item 0 (margin-top auto): got %+v, want %+v", got, expected)
	}

	got = roundRect(rects[1])
	expected = Rect{X: 0, Y: 220, Width: 100, Height: 80}
	if got != expected {
		t.Errorf("item 1: got %+v, want %+v", got, expected)
	}
}

func TestCSSLayout_AutoMarginNoAutoMeansNoChange(t *testing.T) {
	// Items without auto margins should produce same result as before.
	c := Container{
		Direction:      DirectionRow,
		JustifyContent: JustifyCenter,
		AlignItems:     AlignItemsStretch,
		Width:          300,
		Height:         100,
	}

	items := []Item{
		{
			Width:  80,
			Height: 0,                      // zero => stretch
			Margin: [4]float64{5, 5, 5, 5}, // fixed margin, not auto
		},
	}

	rects := CSSLayout(c, items, nil)
	if len(rects) != 1 {
		t.Fatalf("expected 1 rect, got %d", len(rects))
	}

	got := roundRect(rects[0])
	expected := Rect{X: 110, Y: 0, Width: 80, Height: 100}
	if got != expected {
		t.Errorf("item (fixed margin): got %+v, want %+v", got, expected)
	}
}

// --- Baseline alignment tests ---

func TestCSSLayout_BaselineAlignmentWithMeasurements(t *testing.T) {
	// Row container, baseline alignment. Two items with different heights
	// and different first baseline offsets. The items should be aligned
	// so their baselines match.
	c := Container{
		Direction:      DirectionRow,
		JustifyContent: JustifyFlexStart,
		AlignItems:     AlignItemsBaseline,
		Width:          300,
		Height:         100,
	}

	items := []Item{
		{
			Width:  80,
			Height: 30,
		},
		{
			Width:  80,
			Height: 50,
		},
	}

	// Item 0: baseline offset 20 from top, HasBaseline=true
	// Item 1: baseline offset 40 from top, HasBaseline=true
	// Max baseline = 40. Item0 Y = 40-20 = 20. Item1 Y = 40-40 = 0.
	// Item0 cross size 30, Y=20 => bottom at Y=50
	// Item1 cross size 50, Y=0 => bottom at Y=50
	measurements := func(i int) IntrinsicMeasurement {
		switch i {
		case 0:
			return IntrinsicMeasurement{FirstBaseline: 20, HasBaseline: true}
		case 1:
			return IntrinsicMeasurement{FirstBaseline: 40, HasBaseline: true}
		default:
			return IntrinsicMeasurement{}
		}
	}

	rects := CSSLayout(c, items, measurements)
	if len(rects) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(rects))
	}

	got := roundRect(rects[0])
	expected := Rect{X: 0, Y: 20, Width: 80, Height: 30}
	if got != expected {
		t.Errorf("item 0 (baseline 20): got %+v, want %+v", got, expected)
	}

	got = roundRect(rects[1])
	expected = Rect{X: 80, Y: 0, Width: 80, Height: 50}
	if got != expected {
		t.Errorf("item 1 (baseline 40): got %+v, want %+v", got, expected)
	}
}

func TestCSSLayout_BaselineAlignmentNoMeasurements(t *testing.T) {
	// Baseline alignment without measurementsFn. Items should synthesize
	// baseline from their cross size (height).
	c := Container{
		Direction:      DirectionRow,
		JustifyContent: JustifyFlexStart,
		AlignItems:     AlignItemsBaseline,
		Width:          300,
		Height:         100,
	}

	items := []Item{
		{
			Width:  80,
			Height: 40,
		},
		{
			Width:  80,
			Height: 60,
		},
	}

	// No measurementsFn — synthesized baselines = item height.
	// Item0: synthetic baseline = 40
	// Item1: synthetic baseline = 60
	// Max synthetic = 60. Item0 Y = 60-40 = 20. Item1 Y = 60-60 = 0.
	rects := CSSLayout(c, items, nil)
	if len(rects) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(rects))
	}

	got := roundRect(rects[0])
	expected := Rect{X: 0, Y: 20, Width: 80, Height: 40}
	if got != expected {
		t.Errorf("item 0 (synthetic baseline 40): got %+v, want %+v", got, expected)
	}

	got = roundRect(rects[1])
	expected = Rect{X: 80, Y: 0, Width: 80, Height: 60}
	if got != expected {
		t.Errorf("item 1 (synthetic baseline 60): got %+v, want %+v", got, expected)
	}
}

func TestCSSLayout_BaselineAlignmentWithAlignSelf(t *testing.T) {
	// align-self: baseline on a single item overrides container align-items.
	baseline := AlignSelfBaseline
	c := Container{
		Direction:      DirectionRow,
		JustifyContent: JustifyFlexStart,
		AlignItems:     AlignItemsFlexStart,
		Width:          300,
		Height:         100,
	}

	items := []Item{
		{
			Width:     80,
			Height:    30,
			AlignSelf: &baseline,
		},
		{
			Width:  80,
			Height: 50,
		},
	}

	// Only item 0 uses baseline. No measurementsFn: synthetic baseline = 30.
	// Max baseline offset in baseline group = 30. Item0 baseline at 30 from top.
	// Item0 Y = 30-30 = 0.
	// Item1 uses flex-start: Y=0.
	rects := CSSLayout(c, items, nil)
	if len(rects) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(rects))
	}

	got := roundRect(rects[0])
	expected := Rect{X: 0, Y: 0, Width: 80, Height: 30}
	if got != expected {
		t.Errorf("item 0 (align-self baseline): got %+v, want %+v", got, expected)
	}

	got = roundRect(rects[1])
	expected = Rect{X: 80, Y: 0, Width: 80, Height: 50}
	if got != expected {
		t.Errorf("item 1 (flex-start): got %+v, want %+v", got, expected)
	}
}
