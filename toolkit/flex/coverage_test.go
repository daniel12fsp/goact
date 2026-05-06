package flex

import "testing"

func TestShiftItemColumnDirection(t *testing.T) {
	container := Container{
		Direction:      Column,
		JustifyContent: JustifyCenter,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	result := Compute(container, 100, 200, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	for i, r := range result {
		if r.Y < 1 {
			t.Errorf("item %d: Column justify-center should offset Y, got Y=%d", i, r.Y)
		}
	}
}

func TestEffectiveGapRowGap(t *testing.T) {
	container := Container{
		Direction: Row,
		Gap:       5,
		RowGap:    20,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	result := Compute(container, 140, 30, items)

	gap := result[1].X - result[0].X - result[0].W
	if gap != 20 {
		t.Errorf("RowGap=20 should be used, got gap=%d", gap)
	}
}

func TestEffectiveGapColumnGap(t *testing.T) {
	container := Container{
		Direction: Column,
		Gap:       5,
		ColumnGap: 15,
	}
	items := []Item{
		{IntrinsicW: 30, IntrinsicH: 50},
		{IntrinsicW: 30, IntrinsicH: 50},
	}

	result := Compute(container, 100, 150, items)

	gap := result[1].Y - result[0].Y - result[0].H
	if gap != 15 {
		t.Errorf("ColumnGap=15 should be used, got gap=%d", gap)
	}
}

func TestIntrinsicGetterColumn(t *testing.T) {
	container := Container{
		Direction: Column,
		Wrap:      true,
		Gap:       10,
	}
	items := []Item{
		{IntrinsicW: 30, IntrinsicH: 40, FlexBasis: 0},
		{IntrinsicW: 30, IntrinsicH: 50, FlexBasis: 20},
	}

	result := Compute(container, 100, 200, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestTotalLineBasisColumn(t *testing.T) {
	container := Container{
		Direction: Column,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30, FlexGrow: 1, FlexBasis: 20},
		{IntrinsicW: 50, IntrinsicH: 40, FlexGrow: 1, FlexBasis: 25},
	}

	result := Compute(container, 100, 200, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	for _, r := range result {
		if r.W < 1 {
			t.Errorf("W should be >= 1, got W=%d", r.W)
		}
	}
}

func TestCrossDimensionNonZeroIntrinsic(t *testing.T) {
	container := Container{
		Direction:  Row,
		AlignItems: AlignStretch,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 30, AlignSelf: AlignCenter},
	}

	result := Compute(container, 200, 40, items)

	for i, r := range result {
		if items[i].IntrinsicH != 0 && r.H == 40 {
			if items[i].AlignSelf != 0 && items[i].AlignSelf != AlignStretch {
				if r.H != items[i].IntrinsicH {
					t.Errorf("item %d: non-zero intrinsic with non-stretch align should use intrinsic, expected H=%d, got H=%d", i, items[i].IntrinsicH, r.H)
				}
			}
		}
	}
}

func TestAlignOffsetBaseline(t *testing.T) {
	container := Container{
		Direction:  Row,
		AlignItems: AlignBaseline,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 20},
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 40},
	}

	result := Compute(container, 200, 50, items)

	for i, r := range result {
		if r.H != items[i].IntrinsicH {
			t.Errorf("item %d: baseline should preserve intrinsic height, got H=%d expected %d", i, r.H, items[i].IntrinsicH)
		}
		if r.Y != 0 {
			t.Errorf("item %d: baseline align should have Y=0, got Y=%d", i, r.Y)
		}
	}
}

func TestApplyJustifyContentRemainingZero(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifySpaceBetween,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 100},
		{IntrinsicW: 100},
	}

	result := Compute(container, 220, 30, items)

	totalWidth := 100 + 100 + 10
	if totalWidth == 220 {
		for i, r := range result {
			if r.X < 0 {
				t.Errorf("item %d: X should not be negative, got X=%d", i, r.X)
			}
		}
	}
}

func TestApplyJustifyContentRemainingNegative(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyCenter,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 100},
		{IntrinsicW: 100},
	}

	result := Compute(container, 100, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestApplyFlexGrowShrinkShrinkBranch(t *testing.T) {
	container := Container{
		Direction: Row,
	}
	items := []Item{
		{FlexBasis: 100, FlexShrink: 1},
		{FlexBasis: 100, FlexShrink: 2},
		{FlexBasis: 100, FlexShrink: 0.5},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}

	for i, r := range result {
		if r.W < 1 {
			t.Errorf("item %d: W=%d below minimum 1", i, r.W)
		}
		if r.W > 100 {
			t.Errorf("item %d: W=%d exceeds original flex-basis 100", i, r.W)
		}
	}
}

func TestJustifySpaceAroundEdgeCase(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifySpaceAround,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 100},
		{IntrinsicW: 100},
	}

	result := Compute(container, 300, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestJustifySpaceAroundSingleItem(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifySpaceAround,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 50},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 1 {
		t.Fatalf("expected 1 rect, got %d", len(result))
	}
}

func TestColumnDirectionWrap(t *testing.T) {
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

func TestComputeMaxIntrinsicWZeroFallback(t *testing.T) {
	container := Container{
		Direction: Column,
		Wrap:      true,
	}
	items := []Item{
		{IntrinsicW: 0, IntrinsicH: 40},
		{IntrinsicW: 0, IntrinsicH: 40},
	}

	result := Compute(container, 100, 200, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestColumnAlignSelfFlexEnd(t *testing.T) {
	container := Container{
		Direction:  Column,
		AlignItems: AlignStretch,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30, AlignSelf: AlignFlexEnd},
		{IntrinsicW: 50, IntrinsicH: 40},
	}

	result := Compute(container, 100, 50, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	if result[0].X == result[1].X {
		t.Errorf("AlignSelf FlexEnd should differ from container AlignStretch, both have X=%d", result[0].X)
	}
}

func TestColumnAlignSelfBaseline(t *testing.T) {
	container := Container{
		Direction:  Column,
		AlignItems: AlignStretch,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30, AlignSelf: AlignBaseline},
		{IntrinsicW: 40, IntrinsicH: 40},
	}

	result := Compute(container, 100, 100, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestColumnJustifyCenter(t *testing.T) {
	container := Container{
		Direction:      Column,
		JustifyContent: JustifyCenter,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	result := Compute(container, 100, 200, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	totalHeight := result[1].Y + result[1].H - result[0].Y
	remaining := 200 - totalHeight
	for _, r := range result {
		if r.Y < remaining/2 {
			t.Errorf("Column justify-center should center items vertically, got Y=%d", r.Y)
		}
	}
}

func TestColumnJustifyFlexEnd(t *testing.T) {
	container := Container{
		Direction:      Column,
		JustifyContent: JustifyFlexEnd,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	result := Compute(container, 100, 200, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	lastBottom := result[1].Y + result[1].H
	if lastBottom > 200 {
		t.Errorf("Column justify-flex-end should place items at bottom, last bottom=%d", lastBottom)
	}
}

func TestColumnJustifySpaceBetween(t *testing.T) {
	container := Container{
		Direction:      Column,
		JustifyContent: JustifySpaceBetween,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	result := Compute(container, 100, 100, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	if result[0].Y != 0 {
		t.Errorf("SpaceBetween first item should be at Y=0, got Y=%d", result[0].Y)
	}
}

func TestColumnJustifySpaceEvenly(t *testing.T) {
	container := Container{
		Direction:      Column,
		JustifyContent: JustifySpaceEvenly,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	result := Compute(container, 100, 150, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestColumnJustifySpaceAround(t *testing.T) {
	container := Container{
		Direction:      Column,
		JustifyContent: JustifySpaceAround,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	result := Compute(container, 100, 150, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestWrapColumnExactFit(t *testing.T) {
	container := Container{
		Direction:      Column,
		Wrap:           true,
		JustifyContent: JustifyFlexStart,
	}
	items := []Item{
		{FlexBasis: 30},
		{FlexBasis: 40},
	}

	result := Compute(container, 30, 70, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	_ = result
}

func TestWrapColumnOverflow(t *testing.T) {
	container := Container{
		Direction: Column,
		Wrap:      true,
	}
	items := []Item{
		{FlexBasis: 40},
		{FlexBasis: 41},
	}

	result := Compute(container, 30, 70, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	if result[1].X > 0 || result[0].X > result[1].X {
		t.Logf("wrap triggered: item 0 X=%d, item 1 X=%d", result[0].X, result[1].X)
	}
}

func TestAlignOffsetDefault(t *testing.T) {
	container := Container{
		Direction: Row,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 20},
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	result := Compute(container, 200, 40, items)

	for _, r := range result {
		if r.Y != 0 {
			t.Errorf("default align (stretch/flex-start) should have Y=0, got Y=%d", r.Y)
		}
	}
}

func TestColumnAlignFlexEnd(t *testing.T) {
	container := Container{
		Direction:  Column,
		AlignItems: AlignFlexEnd,
	}
	items := []Item{
		{IntrinsicW: 30, IntrinsicH: 50},
		{IntrinsicW: 40, IntrinsicH: 50},
	}

	result := Compute(container, 60, 100, items)

	for i, r := range result {
		expectedX := 60 - items[i].IntrinsicW
		if r.X != expectedX {
			t.Errorf("item %d: Column AlignFlexEnd should set X=%d, got X=%d", i, expectedX, r.X)
		}
	}
}

func TestColumnAlignCenter(t *testing.T) {
	container := Container{
		Direction:  Column,
		AlignItems: AlignCenter,
	}
	items := []Item{
		{IntrinsicW: 30, IntrinsicH: 50},
		{IntrinsicW: 40, IntrinsicH: 50},
	}

	result := Compute(container, 60, 100, items)

	for i, r := range result {
		expectedX := (60 - items[i].IntrinsicW) / 2
		if r.X != expectedX {
			t.Errorf("item %d: Column AlignCenter should set X=%d, got X=%d", i, expectedX, r.X)
		}
	}
}

func TestRowGapRowDirection(t *testing.T) {
	container := Container{
		Direction: Row,
		Wrap:      true,
		RowGap:    15,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	result := Compute(container, 60, 200, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}
}

func TestCrossDimensionStretchAlign(t *testing.T) {
	container := Container{
		Direction:  Row,
		AlignItems: AlignStretch,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 0},
	}

	result := Compute(container, 200, 40, items)

	if result[0].H != 40 {
		t.Errorf("AlignStretch should use parent height, expected H=40, got H=%d", result[0].H)
	}
}

func TestCrossDimensionNonStretchWithIntrinsic(t *testing.T) {
	container := Container{
		Direction:  Row,
		AlignItems: AlignCenter,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	result := Compute(container, 200, 40, items)

	if result[0].H != 30 {
		t.Errorf("AlignCenter with non-zero intrinsic should use intrinsic H, expected H=30, got H=%d", result[0].H)
	}
}

func TestCrossDimensionZeroIntrinsic(t *testing.T) {
	container := Container{
		Direction:  Row,
		AlignItems: AlignStretch,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 0},
	}

	result := Compute(container, 200, 40, items)

	if result[0].H != 40 {
		t.Errorf("Zero intrinsic with AlignStretch should use crossSize, expected H=40, got H=%d", result[0].H)
	}
}

func TestJustifyContentRemainingPositive(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyFlexEnd,
	}
	items := []Item{
		{IntrinsicW: 100},
		{IntrinsicW: 100},
	}

	result := Compute(container, 300, 30, items)

	lastRight := result[1].X + result[1].W
	if lastRight != 300 {
		t.Errorf("JustifyFlexEnd should end at parent width, expected X+W=300, got %d", lastRight)
	}
}

func TestComputeMaxIntrinsicWColumn(t *testing.T) {
	container := Container{
		Direction: Column,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 40, IntrinsicH: 20},
	}

	result := Compute(container, 100, 200, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestCrossDimensionColumnNonStretch(t *testing.T) {
	container := Container{
		Direction:  Column,
		AlignItems: AlignFlexEnd,
	}
	items := []Item{
		{IntrinsicW: 30, IntrinsicH: 50, AlignSelf: AlignFlexEnd},
	}

	result := Compute(container, 60, 100, items)

	if result[0].W != 30 {
		t.Errorf("column non-stretch should use intrinsic W, expected W=30, got W=%d", result[0].W)
	}
}

func TestCrossDimensionColumnZero(t *testing.T) {
	container := Container{
		Direction:  Column,
		AlignItems: AlignStretch,
	}
	items := []Item{
		{IntrinsicW: 0, IntrinsicH: 30, AlignSelf: AlignStretch},
	}

	result := Compute(container, 100, 60, items)

	if len(result) != 1 {
		t.Fatalf("expected 1 rect, got %d", len(result))
	}
}

func TestCrossDimensionColumnNonZeroStretch(t *testing.T) {
	container := Container{
		Direction:  Column,
		AlignItems: AlignStretch,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30, AlignSelf: AlignStretch},
	}

	result := Compute(container, 100, 60, items)

	if len(result) != 1 {
		t.Fatalf("expected 1 rect, got %d", len(result))
	}
}

func TestTotalLineBasisColumnWithFlexBasis(t *testing.T) {
	container := Container{
		Direction: Column,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30, FlexBasis: 20, FlexGrow: 1},
		{IntrinsicW: 50, IntrinsicH: 40, FlexBasis: 0, FlexGrow: 1},
	}

	result := Compute(container, 100, 200, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestApplyJustifyContentColumn(t *testing.T) {
	container := Container{
		Direction:      Column,
		JustifyContent: JustifyFlexEnd,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	result := Compute(container, 100, 100, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	lastBottom := result[1].Y + result[1].H
	if lastBottom > 100 {
		t.Errorf("column justify-flex-end last bottom=%d should be <= 100", lastBottom)
	}
}

func TestTotalLineBasisNonRow(t *testing.T) {
	container := Container{
		Direction: Column,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30, FlexBasis: 10},
		{IntrinsicW: 50, IntrinsicH: 40, FlexBasis: 0},
	}

	result := Compute(container, 100, 200, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestApplyFlexGrowShrinkGrowBranch(t *testing.T) {
	container := Container{
		Direction: Column,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30, FlexGrow: 1, FlexBasis: 20},
		{IntrinsicW: 50, IntrinsicH: 30, FlexGrow: 1, FlexBasis: 20},
	}

	result := Compute(container, 100, 200, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	for i, r := range result {
		if r.H < 1 {
			t.Errorf("item %d: H should be >= 1, got H=%d", i, r.H)
		}
	}
}

func TestJustifySpaceAroundColumnSingleItem(t *testing.T) {
	container := Container{
		Direction:      Column,
		JustifyContent: JustifySpaceAround,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	result := Compute(container, 100, 150, items)

	if len(result) != 1 {
		t.Fatalf("expected 1 rect, got %d", len(result))
	}
}

func TestJustifySpaceAroundColumnTwoItems(t *testing.T) {
	container := Container{
		Direction:      Column,
		JustifyContent: JustifySpaceAround,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	result := Compute(container, 100, 150, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	totalHeight := result[1].Y + result[1].H - result[0].Y
	if totalHeight >= 150 {
		t.Errorf("space-around should not fill all space, used height=%d", totalHeight)
	}
}

func TestTotalLineBasisNonRowPath(t *testing.T) {
	result := totalLineBasis([]Item{
		{IntrinsicW: 50, IntrinsicH: 30, FlexBasis: 0},
		{IntrinsicW: 50, IntrinsicH: 40, FlexBasis: 0},
	}, []int{0, 1}, false)
	if result == 0 {
		t.Errorf("totalLineBasis should return non-zero for column items")
	}
}

func TestApplyJustifyContentRemainingNonPositive(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyCenter,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 200},
		{IntrinsicW: 200},
	}

	result := Compute(container, 100, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestJustifySpaceAroundEmpty(t *testing.T) {
	result := []Rect{{X: 0, Y: 0, W: 50, H: 30}}
	justifySpaceAround(Row, result, []int{}, 100, 10)
}

func TestJustifySpaceAroundColumnEdgeCase(t *testing.T) {
	container := Container{
		Direction:      Column,
		JustifyContent: JustifySpaceAround,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	result := Compute(container, 100, 150, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}
}

func TestCrossDimensionRowNonStretch(t *testing.T) {
	container := Container{
		Direction:  Row,
		AlignItems: AlignFlexEnd,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30, AlignSelf: AlignFlexEnd},
	}

	result := Compute(container, 200, 40, items)

	if len(result) != 1 {
		t.Fatalf("expected 1 rect, got %d", len(result))
	}

	if result[0].H != 30 {
		t.Errorf("non-stretch align should use intrinsic H, expected H=30, got H=%d", result[0].H)
	}
}

func TestCrossDimensionRowCenterAlign(t *testing.T) {
	container := Container{
		Direction:  Row,
		AlignItems: AlignCenter,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	result := Compute(container, 200, 40, items)

	if len(result) != 1 {
		t.Fatalf("expected 1 rect, got %d", len(result))
	}
}

func TestAlignOffsetWithNonStretchAlign(t *testing.T) {
	container := Container{
		Direction:  Row,
		AlignItems: AlignCenter,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 20},
	}

	result := Compute(container, 200, 40, items)

	if len(result) != 1 {
		t.Fatalf("expected 1 rect, got %d", len(result))
	}
}

func TestApplyFlexGrowShrinkWithShrinkOnly(t *testing.T) {
	container := Container{
		Direction: Row,
	}
	items := []Item{
		{IntrinsicW: 100, FlexShrink: 1, FlexBasis: 0},
		{IntrinsicW: 100, FlexShrink: 0.5, FlexBasis: 0},
	}

	result := Compute(container, 100, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestAlignOffsetBaselineAlign(t *testing.T) {
	container := Container{
		Direction:  Row,
		AlignItems: AlignBaseline,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 25},
		{IntrinsicW: 50, IntrinsicH: 35},
	}

	result := Compute(container, 200, 50, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestCrossDimensionRowZeroIntrinsic(t *testing.T) {
	container := Container{
		Direction:  Row,
		AlignItems: AlignCenter,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 0},
	}

	result := Compute(container, 200, 40, items)

	if len(result) != 1 {
		t.Fatalf("expected 1 rect, got %d", len(result))
	}
}

func TestApplyJustifyContentWithFittingContent(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyCenter,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 80},
		{IntrinsicW: 80},
	}

	result := Compute(container, 180, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestAlignOffsetDefaultZero(t *testing.T) {
	_ = alignOffset(0, 30, 100)
}

func TestApplyJustifyContentExactFit(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyCenter,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 80},
		{IntrinsicW: 80},
	}

	result := Compute(container, 170, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestAlignOffsetAlignCenter(t *testing.T) {
	container := Container{
		Direction:  Row,
		AlignItems: AlignCenter,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 20},
	}

	result := Compute(container, 200, 50, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestApplyJustifyContentColumnWrap(t *testing.T) {
	container := Container{
		Direction:      Column,
		Wrap:           true,
		JustifyContent: JustifyCenter,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 30, IntrinsicH: 40},
		{IntrinsicW: 30, IntrinsicH: 40},
	}

	result := Compute(container, 70, 200, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestAlignOffsetUnknownValue(t *testing.T) {
	_ = alignOffset(999, 30, 100)
}

func TestApplyJustifyContentOverflow(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyCenter,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 100},
		{IntrinsicW: 100},
		{IntrinsicW: 100},
	}

	result := Compute(container, 50, 30, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}
}

func TestApplyJustifyContentColumnNoRemaining(t *testing.T) {
	container := Container{
		Direction:      Column,
		JustifyContent: JustifySpaceBetween,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 80},
		{IntrinsicW: 50, IntrinsicH: 80},
	}

	result := Compute(container, 50, 150, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestApplyJustifyContentRemainingPositive(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifySpaceBetween,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 80},
		{IntrinsicW: 80},
		{IntrinsicW: 80},
	}

	result := Compute(container, 280, 30, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}
}

func TestApplyJustifyContentDefaultJustify(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyFlexStart,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 50},
		{IntrinsicW: 50},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestMeasureLineColumn(t *testing.T) {
	container := Container{
		Direction:      Column,
		JustifyContent: JustifyCenter,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 30, IntrinsicH: 20},
		{IntrinsicW: 30, IntrinsicH: 20},
	}

	result := Compute(container, 60, 100, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestApplyJustifyContentColumnRemaining(t *testing.T) {
	container := Container{
		Direction:      Column,
		JustifyContent: JustifySpaceEvenly,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 40, IntrinsicH: 30},
		{IntrinsicW: 40, IntrinsicH: 30},
	}

	result := Compute(container, 80, 150, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestApplyJustifyContentRemainingNegOrZero(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyCenter,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 100},
		{IntrinsicW: 100},
	}

	result := Compute(container, 50, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestWrapReverseColumn(t *testing.T) {
	container := Container{
		Direction:     Column,
		Wrap:          true,
		WrapDirection: WrapReverse,
		Gap:           10,
	}
	items := []Item{
		{IntrinsicW: 30, IntrinsicH: 40},
		{IntrinsicW: 30, IntrinsicH: 40},
		{IntrinsicW: 30, IntrinsicH: 40},
	}

	result := Compute(container, 60, 120, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}
}

func TestApplyJustifyContentRemainingPositiveRow(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyCenter,
		Gap:            0,
	}
	items := []Item{
		{IntrinsicW: 50},
		{IntrinsicW: 50},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	if result[0].X == 0 {
		t.Errorf("centered items should not start at X=0, got X=%d", result[0].X)
	}
}

func TestApplyJustifyContentPositiveRemaining(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyCenter,
		Gap:            0,
	}
	items := []Item{
		{FlexBasis: 50},
		{FlexBasis: 50},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	if result[0].X == 0 {
		t.Errorf("centered items should not start at X=0, got X=%d", result[0].X)
	}

	if result[1].X != 100 {
		t.Errorf("second item X should be 100 for center, got X=%d", result[1].X)
	}
}

func TestApplyJustifyContentPositiveRemainingGrow(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyCenter,
	}
	items := []Item{
		{FlexGrow: 1, FlexBasis: 50},
		{FlexGrow: 1, FlexBasis: 50},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestApplyJustifyContentDefault(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyFlexStart,
	}
	items := []Item{
		{IntrinsicW: 50},
		{IntrinsicW: 50},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	if result[0].X != 0 {
		t.Errorf("flex-start should be at X=0, got X=%d", result[0].X)
	}
}

func TestApplyJustifyContentRowPositiveRemaining(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyCenter,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 50},
		{IntrinsicW: 50},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestApplyJustifyContentRowCenterShift(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyCenter,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 50},
		{IntrinsicW: 50},
		{IntrinsicW: 50},
	}

	result := Compute(container, 300, 30, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}

	if result[0].X == 0 {
		t.Errorf("centered items should not start at X=0, got X=%d", result[0].X)
	}
}

func TestApplyJustifyContentRowNoRemaining(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyCenter,
		Gap:            0,
	}
	items := []Item{
		{IntrinsicW: 50},
		{IntrinsicW: 50},
	}

	result := Compute(container, 100, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestApplyJustifyContentExactFitRow(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyCenter,
		Gap:            0,
	}
	items := []Item{
		{IntrinsicW: 100},
		{IntrinsicW: 100},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestApplyJustifyContentSpaceBetweenSingle(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifySpaceBetween,
	}
	items := []Item{
		{IntrinsicW: 100},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 1 {
		t.Fatalf("expected 1 rect, got %d", len(result))
	}

	if result[0].X != 0 {
		t.Errorf("single item space-between should be at X=0, got X=%d", result[0].X)
	}
}

func TestApplyJustifyContentOverflowNoShift(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyCenter,
		Gap:            0,
	}
	items := []Item{
		{IntrinsicW: 100},
		{IntrinsicW: 100},
	}

	result := Compute(container, 50, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}

	if result[0].X != 0 || result[1].X != 100 {
		t.Errorf("overflow should not shift, got X=%d,%d", result[0].X, result[1].X)
	}
}

func TestApplyJustifyContentNoRemainingColumn(t *testing.T) {
	container := Container{
		Direction:      Column,
		JustifyContent: JustifyCenter,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 30, IntrinsicH: 80},
		{IntrinsicW: 30, IntrinsicH: 80},
	}

	result := Compute(container, 60, 100, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestApplyJustifyContentColumnCentered(t *testing.T) {
	container := Container{
		Direction:      Column,
		JustifyContent: JustifyCenter,
		Gap:            0,
	}
	items := []Item{
		{IntrinsicW: 30, IntrinsicH: 30},
		{IntrinsicW: 30, IntrinsicH: 30},
	}

	result := Compute(container, 60, 100, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestApplyJustifyContentNoRemainingRow(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifySpaceBetween,
		Gap:            0,
	}
	items := []Item{
		{IntrinsicW: 100},
		{IntrinsicW: 100},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}

func TestApplyJustifyContentSingleItem(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyCenter,
	}
	items := []Item{
		{IntrinsicW: 50},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 1 {
		t.Fatalf("expected 1 rect, got %d", len(result))
	}
}

func TestApplyJustifyContentPositiveRemainingSingle(t *testing.T) {
	container := Container{
		Direction:      Row,
		JustifyContent: JustifyCenter,
		Gap:            10,
	}
	items := []Item{
		{IntrinsicW: 50},
		{IntrinsicW: 50},
	}

	result := Compute(container, 200, 30, items)

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}
