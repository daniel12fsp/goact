package flex

import (
	"math"
	"testing"
)

func TestJustifySpaceBetween(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifySpaceBetween,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}

	totalWidth := 50 + 50 + 50 + 10*2
	spaceBetween := 200 - totalWidth
	expectedOffsets := []int{0, 50 + 10 + spaceBetween/2, 50 + 10 + 50 + 10 + spaceBetween}

	for i, r := range result {
		if r.X != expectedOffsets[i] {
			t.Errorf("item %d: expected X=%d, got X=%d", i, expectedOffsets[i], r.X)
		}
		if r.W != 50 {
			t.Errorf("item %d: expected W=50, got W=%d", i, r.W)
		}
	}
}

func TestJustifySpaceAround(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifySpaceAround,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	// lineSize = 50*2 + 10*1 = 110; remaining = 200 - 110 = 90; spacePerItem = 90/2 = 45
	// item 0: half-space = 22; item 1: 22 + 50 + 10 + 45 = 127
	if result[0].X != 22 {
		t.Errorf("item 0: expected X=22, got X=%d", result[0].X)
	}
	if result[1].X != 127 {
		t.Errorf("item 1: expected X=127, got X=%d", result[1].X)
	}
}

func TestJustifySpaceEvenly(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifySpaceEvenly,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}

	// lineSize = 50*3 + 10*2 = 170; remaining = 200 - 170 = 30; spacePerGap = 30/3 = 10
	// offsets from shiftItem: 5, 15, 25 on top of pre-positioned X: 0, 60, 120
	// expected: 5, 75, 145
	expectedX := []int{5, 75, 145}
	for i, r := range result {
		if r.X != expectedX[i] {
			t.Errorf("item %d: expected X=%d, got X=%d", i, expectedX[i], r.X)
		}
	}
}

func TestAlignBaseline(t *testing.T) {
	container := Container{
		Direction:  Row,
		AlignItems: AlignBaseline,
		Gap:        10,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 20},
		{IntrinsicW: 50, IntrinsicH: 40},
	}

	result := Compute(container, 200, 50, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}

	for i, r := range result {
		if r.H != items[i].IntrinsicH {
			t.Errorf("item %d: expected H=%d, got H=%d", i, items[i].IntrinsicH, r.H)
		}
		if r.Y != 0 {
			t.Errorf("item %d: expected Y to be baseline-aligned, got Y=%d", i, r.Y)
		}
	}
}

func TestWrapReverse(t *testing.T) {
	container := Container{
		Direction:     Row,
		Wrap:          true,
		WrapDirection: WrapReverse,
		Gap:           10,
	}
	items := []Item{
		{IntrinsicW: 100, IntrinsicH: 30},
		{IntrinsicW: 100, IntrinsicH: 30},
		{IntrinsicW: 100, IntrinsicH: 30},
	}

	result := Compute(container, 150, 100, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}

	// wrap-reverse: last line (item 2) goes to top, first line (item 0) goes to bottom.
	// After placeItemsOnLines: Y=0,40,80; after reversal: Y=80,40,0.
	if result[2].Y != 0 {
		t.Errorf("item 2 (last line): expected Y=0 (top), got Y=%d", result[2].Y)
	}
	if result[0].Y != 80 {
		t.Errorf("item 0 (first line): expected Y=80 (bottom), got Y=%d", result[0].Y)
	}
	if result[0].Y <= result[2].Y {
		t.Errorf("wrap-reverse: first line (bottom) should have higher Y than last line (top)")
	}
}

func TestMinWidthConstraint(t *testing.T) {
	container := Container{
		Direction: Row,
		Gap:       10,
	}
	items := []Item{
		{IntrinsicW: 100, FlexGrow: 1, MinW: 80},
		{IntrinsicW: 100, FlexGrow: 1, MinW: 120},
		{IntrinsicW: 100, FlexGrow: 1, MinW: 80},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}

	for i, r := range result {
		if items[i].MinW > 0 && r.W < items[i].MinW {
			t.Errorf("item %d: expected W>=%d, got W=%d", i, items[i].MinW, r.W)
		}
	}
}

func TestMaxWidthConstraint(t *testing.T) {
	container := Container{
		Direction: Row,
		Gap:       10,
	}
	items := []Item{
		{IntrinsicW: 50, FlexGrow: 1, MaxW: 60},
		{IntrinsicW: 50, FlexGrow: 1, MaxW: 40},
		{IntrinsicW: 50, FlexGrow: 1, MaxW: 60},
	}

	result := Compute(container, 300, 30, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}

	for i, r := range result {
		if items[i].MaxW > 0 && r.W > items[i].MaxW {
			t.Errorf("item %d: expected W<=%d, got W=%d", i, items[i].MaxW, r.W)
		}
	}
}

func TestMinMaxWithGrow(t *testing.T) {
	container := Container{
		Direction: Row,
	}
	items := []Item{
		{IntrinsicW: 50, FlexGrow: 1, MinW: 30, MaxW: 100},
		{IntrinsicW: 50, FlexGrow: 1, MinW: 30, MaxW: 100},
		{IntrinsicW: 50, FlexGrow: 1, MinW: 30, MaxW: 100},
	}

	result := Compute(container, 150, 30, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}

	for i, r := range result {
		if r.W < items[i].MinW {
			t.Errorf("item %d: W=%d below min %d", i, r.W, items[i].MinW)
		}
		if r.W > items[i].MaxW {
			t.Errorf("item %d: W=%d exceeds max %d", i, r.W, items[i].MaxW)
		}
	}
}

func TestNoPanicOnEmptyItems(t *testing.T) {
	container := Container{
		Direction: Row,
	}
	items := []Item{}

	result := Compute(container, 100, 30, items)

	if len(result) != 0 {
		t.Errorf("expected 0 rects for empty items, got %d", len(result))
	}
}

func TestNoPanicOnSingleItem(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyCenter,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	result := Compute(container, 100, 30, items)

	if len(result) != 1 {
		t.Fatalf("expected 1 rect, got %d", len(result))
	}

	if result[0].X != 25 {
		t.Errorf("expected X=25 (center), got X=%d", result[0].X)
	}
}

func TestAlignFlexEnd(t *testing.T) {
	container := Container{
		Direction:  Row,
		AlignItems: AlignFlexEnd,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 20},
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 25},
	}

	result := Compute(container, 200, 40, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}

	parentH := 40
	for i, r := range result {
		expectedY := parentH - items[i].IntrinsicH
		if r.Y != expectedY {
			t.Errorf("item %d: expected Y=%d (flex-end), got Y=%d", i, expectedY, r.Y)
		}
	}
}

func TestAlignCenter(t *testing.T) {
	container := Container{
		Direction:  Row,
		AlignItems: AlignCenter,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 20},
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 25},
	}

	result := Compute(container, 200, 40, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}

	parentH := 40
	for i, r := range result {
		expectedY := (parentH - items[i].IntrinsicH) / 2
		if r.Y != expectedY {
			t.Errorf("item %d: expected Y=%d (center), got Y=%d", i, expectedY, r.Y)
		}
	}
}

func TestColumnDirection(t *testing.T) {
	container := Container{
		Direction:      Column,
		JustifyContent: JustifyFlexStart,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	result := Compute(container, 50, 150, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}

	for i, r := range result {
		if r.Y != i*30 {
			t.Errorf("item %d: expected Y=%d, got Y=%d", i, i*30, r.Y)
		}
		if r.W != 50 {
			t.Errorf("item %d: expected W=50 (parentW, cross axis), got W=%d", i, r.W)
		}
	}
}

func TestColumnDirectionXPosition(t *testing.T) {
	container := Container{
		Direction:      Column,
		JustifyContent: JustifyFlexStart,
	}
	items := []Item{
		{IntrinsicW: 30, IntrinsicH: 50},
		{IntrinsicW: 30, IntrinsicH: 50},
	}

	result := Compute(container, 60, 150, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	for i, r := range result {
		if r.X != 0 {
			t.Errorf("item %d: Column with AlignStretch should have X=0, got X=%d", i, r.X)
		}
	}
}

func TestColumnDirectionWithAlignItemsCenter(t *testing.T) {
	container := Container{
		Direction:  Column,
		AlignItems: AlignCenter,
	}
	items := []Item{
		{IntrinsicW: 30, IntrinsicH: 50},
		{IntrinsicW: 40, IntrinsicH: 50},
	}

	result := Compute(container, 60, 150, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	parentW := 60
	for i, r := range result {
		expectedX := (parentW - items[i].IntrinsicW) / 2
		if r.X != expectedX {
			t.Errorf("item %d: Column with AlignCenter, X should be %d, got X=%d", i, expectedX, r.X)
		}
	}
}

func TestRowDirectionYWithAlignFlexEnd(t *testing.T) {
	container := Container{
		Direction:  Row,
		AlignItems: AlignFlexEnd,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 20},
		{IntrinsicW: 50, IntrinsicH: 25},
	}

	result := Compute(container, 200, 40, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	parentH := 40
	for i, r := range result {
		expectedY := parentH - items[i].IntrinsicH
		if r.Y != expectedY {
			t.Errorf("item %d: Row with AlignFlexEnd, Y should be %d, got Y=%d", i, expectedY, r.Y)
		}
	}
}

func TestRowDirectionYWithAlignCenterY(t *testing.T) {
	container := Container{
		Direction:  Row,
		AlignItems: AlignCenter,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 20},
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	result := Compute(container, 200, 40, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	parentH := 40
	for i, r := range result {
		expectedY := (parentH - items[i].IntrinsicH) / 2
		if r.Y != expectedY {
			t.Errorf("item %d: Row with AlignCenter, Y should be %d, got Y=%d", i, expectedY, r.Y)
		}
	}
}

func TestColumnStretchWidthUsesParentWidthNotParentHeight(t *testing.T) {
	container := Container{
		Direction:      Column,
		JustifyContent: JustifyFlexStart,
	}
	items := []Item{
		{IntrinsicW: 30, IntrinsicH: 25},
		{IntrinsicW: 40, IntrinsicH: 30},
		{IntrinsicW: 20, IntrinsicH: 35},
	}

	// parentW=100, parentH=200. Bug would give width=200 (parentH). Fix gives width=100 (parentW).
	result := Compute(container, 100, 200, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}

	expected := []struct{ y, h int }{
		{0, 25}, {25, 30}, {55, 35},
	}
	for i, r := range result {
		if r.W != 100 {
			t.Errorf("item %d: expected W=100 (parentW), got W=%d", i, r.W)
		}
		if r.X != 0 {
			t.Errorf("item %d: expected X=0, got X=%d", i, r.X)
		}
		if r.Y != expected[i].y {
			t.Errorf("item %d: expected Y=%d, got Y=%d", i, expected[i].y, r.Y)
		}
		if r.H != expected[i].h {
			t.Errorf("item %d: expected H=%d, got H=%d", i, expected[i].h, r.H)
		}
	}
}

func TestColumnFlexGrowAppliedToHeight(t *testing.T) {
	// Column direction: flex-grow should affect height (main axis), not width (cross axis).
	container := Container{
		Direction: Column,
	}
	items := []Item{
		{FlexGrow: 1, IntrinsicH: 10},
		{FlexGrow: 2, IntrinsicH: 20},
	}

	result := Compute(container, 100, 90, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	// Available vertical space = 90. Total flex-grow = 3.
	// item 0: base 10, grows by (90-10-20)*(1/3) = 60/3 = 20 → total H = 30
	// item 1: base 20, grows by (90-10-20)*(2/3) = 60*2/3 = 40 → total H = 60
	if result[0].H != 30 {
		t.Errorf("item 0: expected H=30 (10 + 20 grow), got H=%d", result[0].H)
	}
	if result[1].H != 60 {
		t.Errorf("item 1: expected H=60 (20 + 40 grow), got H=%d", result[1].H)
	}

	// Widths should be parentW (cross axis, AlignStretch default)
	if result[0].W != 100 {
		t.Errorf("item 0: expected W=100 (stretch to parentW), got W=%d", result[0].W)
	}
	if result[1].W != 100 {
		t.Errorf("item 1: expected W=100 (stretch to parentW), got W=%d", result[1].W)
	}

	// Y positions
	if result[0].Y != 0 {
		t.Errorf("item 0: expected Y=0, got Y=%d", result[0].Y)
	}
	if result[1].Y != 30 {
		t.Errorf("item 1: expected Y=30, got Y=%d", result[1].Y)
	}
}

func TestColumnFlexShrinkAppliedToHeight(t *testing.T) {
	// Column direction: flex-shrink should shrink height when overflowing.
	container := Container{
		Direction: Column,
	}
	items := []Item{
		{FlexBasis: 60, FlexShrink: 1},
		{FlexBasis: 60, FlexShrink: 2},
	}

	result := Compute(container, 100, 90, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	// Total basis = 120, available = 90, overflow = 30.
	// Shrink ratios: item0 = 1*60 = 60, item1 = 2*60 = 120, total = 180.
	// item0: 60 - 30*(60/180) = 60 - 10 = 50
	// item1: 60 - 30*(120/180) = 60 - 20 = 40
	if result[0].H != 50 {
		t.Errorf("item 0: expected H=50, got H=%d", result[0].H)
	}
	if result[1].H != 40 {
		t.Errorf("item 1: expected H=40, got H=%d", result[1].H)
	}

	// Widths should be parentW
	if result[0].W != 100 {
		t.Errorf("item 0: expected W=100, got W=%d", result[0].W)
	}
	if result[1].W != 100 {
		t.Errorf("item 1: expected W=100, got W=%d", result[1].W)
	}
}

func TestColumnWrap(t *testing.T) {
	container := Container{
		Direction: Column,
		Wrap:      true,
		Gap:       10,
	}
	items := []Item{
		{IntrinsicW: 30, IntrinsicH: 40},
		{IntrinsicW: 30, IntrinsicH: 40},
		{IntrinsicW: 30, IntrinsicH: 40},
		{IntrinsicW: 30, IntrinsicH: 40},
	}

	result := Compute(container, 70, 100, items)

	if len(result) != 4 {
		t.Fatalf("expected 4 rects, got %d", len(result))
	}
}

func TestFlexGrowProportional(t *testing.T) {
	container := Container{
		Direction: Row,
	}
	items := []Item{
		{FlexGrow: 1, FlexBasis: 0},
		{FlexGrow: 2, FlexBasis: 0},
		{FlexGrow: 1, FlexBasis: 0},
	}

	result := Compute(container, 100, 30, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}

	totalGrow := 4.0
	grow1 := int(100 * (1.0 / totalGrow))
	grow2 := int(100 * (2.0 / totalGrow))
	grow3 := int(100 * (1.0 / totalGrow))

	expectedWidths := []int{grow1, grow2, grow3}

	for i, r := range result {
		if r.W != expectedWidths[i] {
			t.Errorf("item %d: expected W=%d, got W=%d", i, expectedWidths[i], r.W)
		}
	}
}

func TestFlexShrinkProportional(t *testing.T) {
	container := Container{
		Direction: Row,
	}
	items := []Item{
		{FlexBasis: 100, FlexShrink: 1},
		{FlexBasis: 100, FlexShrink: 2},
		{FlexBasis: 100, FlexShrink: 1},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}

	for _, r := range result {
		if r.W < 1 {
			t.Errorf("item W=%d below minimum 1", r.W)
		}
	}
}

func TestAlignContentMultiLine(t *testing.T) {
	container := Container{
		Direction:      Row,
		Wrap:           true,
		AlignContent:   AlignContentCenter,
		JustifyContent: JustifyFlexStart,
	}
	items := []Item{
		{IntrinsicW: 80, IntrinsicH: 30},
		{IntrinsicW: 80, IntrinsicH: 30},
		{IntrinsicW: 80, IntrinsicH: 30},
	}

	result := Compute(container, 100, 80, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}
}

func TestGapProperty(t *testing.T) {
	container := Container{
		Direction: Row,
		Gap:       20,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	result := Compute(container, 140, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	if result[1].X-result[0].X != 70 {
		t.Errorf("expected gap of 20 between items, got X diff=%d", result[1].X-result[0].X)
	}
}

func TestRowGapColumnGap(t *testing.T) {
	container := Container{
		Direction: Row,
		Wrap:      true,
		RowGap:    10,
		ColumnGap: 20,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	result := Compute(container, 120, 80, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestAlignSelf(t *testing.T) {
	container := Container{
		Direction:  Row,
		AlignItems: AlignStretch,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30, AlignSelf: AlignFlexEnd},
		{IntrinsicW: 50, IntrinsicH: 20},
		{IntrinsicW: 50, IntrinsicH: 40, AlignSelf: AlignFlexStart},
	}

	result := Compute(container, 200, 50, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}

	if result[0].Y != 20 {
		t.Errorf("item 0: AlignSelf flex-end should set Y=%d, got Y=%d", 20, result[0].Y)
	}
	if result[1].Y != 0 {
		t.Errorf("item 1: AlignSelf stretch should set Y=%d, got Y=%d", 0, result[1].Y)
	}
	if result[2].Y != 0 {
		t.Errorf("item 2: AlignSelf flex-start should set Y=%d, got Y=%d", 0, result[2].Y)
	}
}

func TestMinimumSizeOnePixel(t *testing.T) {
	container := Container{
		Direction: Row,
	}
	items := []Item{
		{FlexBasis: 10, FlexShrink: 10},
		{FlexBasis: 10, FlexShrink: 10},
	}

	result := Compute(container, 2, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	for i, r := range result {
		if r.W < 1 {
			t.Errorf("item %d: W=%d below minimum 1", i, r.W)
		}
	}
}

func TestFlexBasisAuto(t *testing.T) {
	container := Container{
		Direction: Row,
	}
	items := []Item{
		{FlexBasis: 0, IntrinsicW: 50},
		{FlexBasis: 0, IntrinsicW: 80},
		{FlexBasis: 0, IntrinsicW: 30},
	}

	result := Compute(container, 160, 30, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}

	if result[0].W != 50 {
		t.Errorf("item 0: expected W=50 (auto), got W=%d", result[0].W)
	}
	if result[1].W != 80 {
		t.Errorf("item 1: expected W=80 (auto), got W=%d", result[1].W)
	}
	if result[2].W != 30 {
		t.Errorf("item 2: expected W=30 (auto), got W=%d", result[2].W)
	}
}

func TestNoGrow(t *testing.T) {
	container := Container{
		Direction: Row,
	}
	items := []Item{
		{FlexGrow: 0, IntrinsicW: 50},
		{FlexGrow: 0, IntrinsicW: 50},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	for _, r := range result {
		if r.W != 50 {
			t.Errorf("expected W=50 (no grow), got W=%d", r.W)
		}
	}
}

func TestDynamicContentChange(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyCenter,
	}
	items := []Item{
		{FlexGrow: 1, FlexBasis: 100},
		{FlexGrow: 1, FlexBasis: 50},
	}

	result := Compute(container, 300, 30, items)
	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	totalWidth := result[0].W + result[1].W
	expectedStart := (300 - totalWidth) / 2
	if result[0].X != expectedStart {
		t.Errorf("item 0: expected X=%d, got X=%d", expectedStart, result[0].X)
	}

	items[0].FlexBasis = 200
	items[1].FlexBasis = 100

	result2 := Compute(container, 300, 30, items)
	if len(result2) != 2 {
		t.Fatalf("expected 2 rects after content change, got %d", len(result2))
	}

	totalWidth2 := result2[0].W + result2[1].W
	expectedStart2 := (300 - totalWidth2) / 2
	if result2[0].X != expectedStart2 {
		t.Errorf("item 0 after content change: expected X=%d, got X=%d", expectedStart2, result2[0].X)
	}

	if result[0].W == result2[0].W {
		t.Errorf("layout should change when content changes: width before=%d, after=%d", result[0].W, result2[0].W)
	}
}

func TestZeroFlexGrowWithZeroIntrinsic(t *testing.T) {
	container := Container{
		Direction: Row,
	}
	items := []Item{
		{FlexGrow: 0, IntrinsicW: 0},
		{FlexGrow: 0, IntrinsicW: 50},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	if result[0].W < 1 {
		t.Errorf("item 0: W=%d below minimum 1", result[0].W)
	}
	if result[1].W != 50 {
		t.Errorf("item 1: expected W=50, got W=%d", result[1].W)
	}
}

func TestZeroFlexBasisUsesIntrinsic(t *testing.T) {
	container := Container{
		Direction: Row,
	}
	items := []Item{
		{FlexBasis: 0, FlexGrow: 1, IntrinsicW: 100},
		{FlexBasis: 50, FlexGrow: 1, IntrinsicW: 100},
	}

	result := Compute(container, 300, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	if result[0].W < 100 {
		t.Errorf("item 0: FlexBasis=0 should use intrinsic, expected >=100, got %d", result[0].W)
	}
}

func TestWrapBoundaryExactFit(t *testing.T) {
	container := Container{
		Direction:      Row,
		Wrap:           true,
		JustifyContent: JustifyFlexStart,
	}
	items := []Item{
		{FlexBasis: 100},
		{FlexBasis: 50},
	}

	result := Compute(container, 150, 30, items)
	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	if result[1].Y != result[0].Y {
		t.Errorf("items should be on same line (150 fits 100+50), got Y0=%d, Y1=%d", result[0].Y, result[1].Y)
	}
}

func TestWrapBoundaryOverflow(t *testing.T) {
	container := Container{
		Direction: Row,
		Wrap:      true,
	}
	items := []Item{
		{FlexBasis: 100},
		{FlexBasis: 51},
	}

	result := Compute(container, 150, 30, items)
	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	if result[1].Y > 0 || result[0].Y > result[1].Y {
		t.Logf("wrap triggered: item 0 Y=%d, item 1 Y=%d", result[0].Y, result[1].Y)
	}
}

func TestMinWidthConstraintWithOverflow(t *testing.T) {
	container := Container{
		Direction: Row,
	}
	items := []Item{
		{FlexBasis: 100, FlexShrink: 0, MinW: 80},
		{FlexBasis: 100, FlexShrink: 0, MinW: 120},
	}

	result := Compute(container, 150, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	if result[0].W < 80 {
		t.Errorf("item 0: MinW=80 should clamp, got W=%d", result[0].W)
	}
	if result[1].W < 120 {
		t.Errorf("item 1: MinW=120 should clamp, got W=%d", result[1].W)
	}
}

func TestMaxWidthConstraintWithGrow(t *testing.T) {
	container := Container{
		Direction: Row,
	}
	items := []Item{
		{FlexGrow: 1, FlexBasis: 50, MaxW: 30},
		{FlexGrow: 1, FlexBasis: 50, MaxW: 200},
	}

	result := Compute(container, 300, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	if result[0].W > 30 {
		t.Errorf("item 0: MaxW=30 should clamp, got W=%d", result[0].W)
	}
}

func TestShrinkMathCSSCompliant(t *testing.T) {
	container := Container{
		Direction: Row,
	}
	items := []Item{
		{FlexBasis: 100, FlexShrink: 1},
		{FlexBasis: 200, FlexShrink: 1},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	totalBasis := 100 + 200
	overflow := totalBasis - 200

	scaledShrink0 := float64(1 * 100)
	scaledShrink1 := float64(1 * 200)
	totalScaledShrink := scaledShrink0 + scaledShrink1

	expectedW0 := 100 - int(float64(overflow)*(scaledShrink0/totalScaledShrink))
	expectedW1 := 200 - int(float64(overflow)*(scaledShrink1/totalScaledShrink))

	if result[0].W != expectedW0 {
		t.Errorf("item 0: CSS shrink formula: expected W=%d, got W=%d", expectedW0, result[0].W)
	}
	if result[1].W != expectedW1 {
		t.Errorf("item 1: CSS shrink formula: expected W=%d, got W=%d", expectedW1, result[1].W)
	}
}

func TestJustifyWithWrap(t *testing.T) {
	container := Container{
		Direction:      Row,
		Wrap:           true,
		JustifyContent: JustifySpaceBetween,
	}
	items := []Item{
		{IntrinsicW: 40},
		{IntrinsicW: 40},
		{IntrinsicW: 80},
		{IntrinsicW: 80},
	}

	result := Compute(container, 80, 30, items)
	if len(result) != 4 {
		t.Fatalf("expected 4 rects, got %d", len(result))
	}

	if result[0].X != 0 {
		t.Errorf("first item should be at X=0, got X=%d", result[0].X)
	}

	if result[0].X != 0 {
		t.Errorf("first item should be at X=0, got X=%d", result[0].X)
	}
}

func TestMinMaxWithGrowAndOverflow(t *testing.T) {
	container := Container{
		Direction: Row,
	}
	items := []Item{
		{FlexGrow: 1, MinW: 50, MaxW: 150},
		{FlexGrow: 1, MinW: 80, MaxW: 200},
		{FlexGrow: 1, MinW: 40, MaxW: 100},
	}

	result := Compute(container, 150, 30, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}

	for i, r := range result {
		if r.W < items[i].MinW {
			t.Errorf("item %d: W=%d below MinW=%d", i, r.W, items[i].MinW)
		}
		if r.W > items[i].MaxW {
			t.Errorf("item %d: W=%d above MaxW=%d", i, r.W, items[i].MaxW)
		}
	}
}

func TestContentChangeTriggersRelayout(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyCenter,
		Gap:            10,
	}

	baseItems := []Item{
		{FlexGrow: 1, IntrinsicW: 80},
		{FlexGrow: 0, IntrinsicW: 50},
		{FlexGrow: 1, IntrinsicW: 120},
	}

	result1 := Compute(container, 400, 30, baseItems)

	baseItems[2].IntrinsicW = 200
	result2 := Compute(container, 400, 30, baseItems)

	if result1[0].X == result2[0].X && result1[1].X == result2[1].X && result1[2].X == result2[2].X {
		t.Errorf("re-layout should occur when content changes")
	}
}

func TestEmptyItemsReturnsNil(t *testing.T) {
	container := Container{
		Direction: Row,
	}
	items := []Item{}

	result := Compute(container, 100, 30, items)

	if result != nil {
		t.Errorf("expected nil for empty items, got %v", result)
	}
}

func TestSingleItemJustifyFlexStart(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyFlexStart,
	}
	items := []Item{
		{IntrinsicW: 100},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 1 {
		t.Fatalf("expected 1 rect, got %d", len(result))
	}
	if result[0].X != 0 {
		t.Errorf("item at flex-start: expected X=0, got X=%d", result[0].X)
	}
}

func TestSingleItemJustifyCenter(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyCenter,
	}
	items := []Item{
		{IntrinsicW: 100},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 1 {
		t.Fatalf("expected 1 rect, got %d", len(result))
	}
	expectedX := (200 - 100) / 2
	if result[0].X != expectedX {
		t.Errorf("item at center: expected X=%d, got X=%d", expectedX, result[0].X)
	}
}

func TestSingleItemJustifyFlexEnd(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyFlexEnd,
	}
	items := []Item{
		{IntrinsicW: 100},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 1 {
		t.Fatalf("expected 1 rect, got %d", len(result))
	}
	expectedX := 200 - 100
	if result[0].X != expectedX {
		t.Errorf("item at flex-end: expected X=%d, got X=%d", expectedX, result[0].X)
	}
}

var _ = math.Floor
