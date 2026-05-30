package flex

import (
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
	name    string
	c       Container
	items   []Item
	measFn  func(int) IntrinsicMeasurement
	want    []Rect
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
	if err != ErrUnsupportedWritingMode {
		t.Errorf("got %v, want %v", err, ErrUnsupportedWritingMode)
	}
}

func TestErrUnsupportedTextDirection(t *testing.T) {
	err := ValidateTextDirection("rtl")
	if err == nil {
		t.Fatal("expected error for rtl")
	}
	if err != ErrUnsupportedTextDirection {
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
			Basis:    CSSLengthValue{Kind: CSSLengthPercent, Value: 50, Raw: "50%"},
			Padding:  [4]float64{8, 8, 8, 8},
			Border:   [4]float64{1, 1, 1, 1},
			Margin:   [4]float64{2, 2, 2, 2},
		},
		{
			Basis:    CSSLengthValue{Kind: CSSLengthPercent, Value: 25, Raw: "25%"},
			Padding:  [4]float64{4, 4, 4, 4},
			Border:   [4]float64{2, 2, 2, 2},
			Margin:   [4]float64{1, 1, 1, 1},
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
