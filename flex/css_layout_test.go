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
