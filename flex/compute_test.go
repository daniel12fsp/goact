package flex

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func rectEqual(got, want Rect) bool {
	return almostEqual(got.X, want.X) &&
		almostEqual(got.Y, want.Y) &&
		almostEqual(got.Width, want.Width) &&
		almostEqual(got.Height, want.Height)
}

func rectsEqual(got, want []Rect) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if !rectEqual(got[i], want[i]) {
			return false
		}
	}
	return true
}

func TestCompute_EmptyItems(t *testing.T) {
	c := NewContainer(WithSize(100, 100))
	got := Compute(c, nil)
	if got != nil {
		t.Errorf("Compute(nil) = %v, want nil", got)
	}
	got = Compute(c, []Item{})
	if got != nil {
		t.Errorf("Compute([]) = %v, want nil", got)
	}
}

func TestCompute_ClampMin(t *testing.T) {
	c := NewContainer(WithSize(200, 100))
	items := []Item{
		{Width: 10, MinWidth: 50},
		{Width: 10, MinWidth: 30},
	}
	got := Compute(c, items)
	want := []Rect{
		{X: 0, Y: 0, Width: 50, Height: 100},
		{X: 50, Y: 0, Width: 30, Height: 100},
	}
	if !rectsEqual(got, want) {
		t.Errorf("ClampMin:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_Grow(t *testing.T) {
	c := NewContainer(WithSize(300, 100))
	items := []Item{
		{Width: 50, Grow: 1},
		{Width: 50, Grow: 1},
	}
	got := Compute(c, items)
	want := []Rect{
		{X: 0, Y: 0, Width: 150, Height: 100},
		{X: 150, Y: 0, Width: 150, Height: 100},
	}
	if !rectsEqual(got, want) {
		t.Errorf("Grow:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_GrowUneven(t *testing.T) {
	c := NewContainer(WithSize(300, 100))
	items := []Item{
		{Width: 50, Grow: 1},
		{Width: 100, Grow: 2},
	}
	got := Compute(c, items)
	want := []Rect{
		{X: 0, Y: 0, Width: 100, Height: 100},
		{X: 100, Y: 0, Width: 200, Height: 100},
	}
	if !rectsEqual(got, want) {
		t.Errorf("GrowUneven:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_Shrink(t *testing.T) {
	c := NewContainer(WithSize(100, 100))
	items := []Item{
		{Width: 80, Shrink: 1},
		{Width: 80, Shrink: 1},
	}
	got := Compute(c, items)
	// Deficit = 100 - 80 - 80 = -60, each shrinks by 30
	want := []Rect{
		{X: 0, Y: 0, Width: 50, Height: 100},
		{X: 50, Y: 0, Width: 50, Height: 100},
	}
	if !rectsEqual(got, want) {
		t.Errorf("Shrink:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_Wrap(t *testing.T) {
	c := NewContainer(WithSize(100, 100), WithWrap(WrapWrap))
	items := []Item{
		{Width: 60, Height: 40},
		{Width: 60, Height: 40},
		{Width: 60, Height: 40},
	}
	got := Compute(c, items)
	// Line 1: items 0,1 (60+60=120 >100, so wrap before item 1)
	// Actually: item0 = 60 fits. item1: 60+60=120>100, wrap.
	// Line 1: item0
	// Line 2: item1, item2 (60+60=120>100, wrap before item2? no, line 2: 60+60=120>100 so wrap)
	// Wait: item1 at 60 fits. item2: 60+60+gap=120>100, wrap.
	// Line 1: {0}
	// Line 2: {1}
	// Line 3: {2}
	// Hmm, each item is 60 wide in a 100-wide container. Gap is 0.
	// Item0: 60 <= 100 ✓
	// Item1: 60+60=120 > 100 ✗ -> new line
	// Item2: 60+60=120 > 100 ✗ -> new line
	// So: 3 lines, each with 1 item.
	want := []Rect{
		{X: 0, Y: 0, Width: 60, Height: 40},
		{X: 0, Y: 40, Width: 60, Height: 40},
		{X: 0, Y: 80, Width: 60, Height: 40},
	}
	if !rectsEqual(got, want) {
		t.Errorf("Wrap:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_WrapReverse(t *testing.T) {
	c := NewContainer(WithSize(100, 100), WithWrap(WrapReverse))
	items := []Item{
		{Width: 60, Height: 40},
		{Width: 60, Height: 40},
	}
	got := Compute(c, items)
	// Without reverse: item0 at (0,0), item1 at (0,40)
	// With reverse: crossPos = 100 - crossPos - crossSize
	// item0: Y = 100 - 0 - 40 = 60
	// item1: Y = 100 - 40 - 40 = 20
	want := []Rect{
		{X: 0, Y: 60, Width: 60, Height: 40},
		{X: 0, Y: 20, Width: 60, Height: 40},
	}
	if !rectsEqual(got, want) {
		t.Errorf("WrapReverse:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_JustifyFlexStart(t *testing.T) {
	c := NewContainer(WithSize(300, 100), WithJustifyContent(JustifyFlexStart))
	items := []Item{
		{Width: 50, Height: 50},
		{Width: 50, Height: 50},
	}
	got := Compute(c, items)
	want := []Rect{
		{X: 0, Y: 0, Width: 50, Height: 50},
		{X: 50, Y: 0, Width: 50, Height: 50},
	}
	if !rectsEqual(got, want) {
		t.Errorf("JustifyFlexStart:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_JustifyFlexEnd(t *testing.T) {
	c := NewContainer(WithSize(300, 100), WithJustifyContent(JustifyFlexEnd))
	items := []Item{
		{Width: 50, Height: 50},
		{Width: 50, Height: 50},
	}
	got := Compute(c, items)
	want := []Rect{
		{X: 200, Y: 0, Width: 50, Height: 50},
		{X: 250, Y: 0, Width: 50, Height: 50},
	}
	if !rectsEqual(got, want) {
		t.Errorf("JustifyFlexEnd:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_JustifyCenter(t *testing.T) {
	c := NewContainer(WithSize(300, 100), WithJustifyContent(JustifyCenter))
	items := []Item{
		{Width: 50, Height: 50},
		{Width: 50, Height: 50},
	}
	got := Compute(c, items)
	want := []Rect{
		{X: 100, Y: 0, Width: 50, Height: 50},
		{X: 150, Y: 0, Width: 50, Height: 50},
	}
	if !rectsEqual(got, want) {
		t.Errorf("JustifyCenter:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_JustifySpaceBetween(t *testing.T) {
	c := NewContainer(WithSize(300, 100), WithJustifyContent(JustifySpaceBetween))
	items := []Item{
		{Width: 50, Height: 50},
		{Width: 50, Height: 50},
	}
	got := Compute(c, items)
	// freeMain = 300 - 50 - 50 - 0 = 200
	// itemGap = 0 + 200/(2-1) = 200
	want := []Rect{
		{X: 0, Y: 0, Width: 50, Height: 50},
		{X: 250, Y: 0, Width: 50, Height: 50},
	}
	if !rectsEqual(got, want) {
		t.Errorf("JustifySpaceBetween:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_JustifySpaceAround(t *testing.T) {
	c := NewContainer(WithSize(300, 100), WithJustifyContent(JustifySpaceAround))
	items := []Item{
		{Width: 50, Height: 50},
		{Width: 50, Height: 50},
	}
	got := Compute(c, items)
	// freeMain = 300 - 50 - 50 - 0 = 200
	// perItem = 200/2 = 100
	// itemGap = 0 + 100 = 100
	// startPos = 100/2 = 50
	want := []Rect{
		{X: 50, Y: 0, Width: 50, Height: 50},
		{X: 200, Y: 0, Width: 50, Height: 50},
	}
	if !rectsEqual(got, want) {
		t.Errorf("JustifySpaceAround:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_JustifySpaceEvenly(t *testing.T) {
	c := NewContainer(WithSize(300, 100), WithJustifyContent(JustifySpaceEvenly))
	items := []Item{
		{Width: 50, Height: 50},
		{Width: 50, Height: 50},
	}
	got := Compute(c, items)
	// freeMain = 300 - 50 - 50 - 0 = 200
	// perSlot = 200/(2+1) = 66.666...
	// itemGap = 0 + 66.666... = 66.666...
	// startPos = 66.666...
	want := []Rect{
		{X: 200.0 / 3, Y: 0, Width: 50, Height: 50},
		{X: 200.0/3 + 50 + 200.0/3, Y: 0, Width: 50, Height: 50},
	}
	if !rectsEqual(got, want) {
		t.Errorf("JustifySpaceEvenly:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_AlignItemsFlexStart(t *testing.T) {
	c := NewContainer(WithSize(100, 100), WithAlignItems(AlignItemsFlexStart))
	items := []Item{
		{Width: 50, Height: 30},
		{Width: 50, Height: 50},
	}
	got := Compute(c, items)
	want := []Rect{
		{X: 0, Y: 0, Width: 50, Height: 30},
		{X: 50, Y: 0, Width: 50, Height: 50},
	}
	if !rectsEqual(got, want) {
		t.Errorf("AlignItemsFlexStart:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_AlignItemsFlexEnd(t *testing.T) {
	c := NewContainer(WithSize(100, 100), WithAlignItems(AlignItemsFlexEnd))
	items := []Item{
		{Width: 50, Height: 30},
		{Width: 50, Height: 50},
	}
	got := Compute(c, items)
	// Single line: line cross = container cross = 100
	// Item0 Y = 100 - 30 = 70; Item1 Y = 100 - 50 = 50
	want := []Rect{
		{X: 0, Y: 70, Width: 50, Height: 30},
		{X: 50, Y: 50, Width: 50, Height: 50},
	}
	if !rectsEqual(got, want) {
		t.Errorf("AlignItemsFlexEnd:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_AlignItemsCenter(t *testing.T) {
	c := NewContainer(WithSize(100, 100), WithAlignItems(AlignItemsCenter))
	items := []Item{
		{Width: 50, Height: 30},
		{Width: 50, Height: 50},
	}
	got := Compute(c, items)
	// Single line: line cross = container cross = 100
	// Item0 Y = (100-30)/2 = 35; Item1 Y = (100-50)/2 = 25
	want := []Rect{
		{X: 0, Y: 35, Width: 50, Height: 30},
		{X: 50, Y: 25, Width: 50, Height: 50},
	}
	if !rectsEqual(got, want) {
		t.Errorf("AlignItemsCenter:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_AlignItemsStretch(t *testing.T) {
	c := NewContainer(WithSize(100, 100), WithAlignItems(AlignItemsStretch))
	items := []Item{
		{Width: 50, Height: 0},  // no intrinsic cross size
		{Width: 50, Height: 60}, // has intrinsic cross size
	}
	got := Compute(c, items)
	// Item0: crossSize=0, stretch -> Height = lineCross = 100
	// Item1: crossSize=60, no stretch
	// Line cross = 100 (stretched item fills container on cross)
	want := []Rect{
		{X: 0, Y: 0, Width: 50, Height: 100},
		{X: 50, Y: 0, Width: 50, Height: 60},
	}
	if !rectsEqual(got, want) {
		t.Errorf("AlignItemsStretch:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_AlignSelf(t *testing.T) {
	flexEnd := AlignSelfFlexEnd
	center := AlignSelfCenter
	c := NewContainer(WithSize(100, 100), WithAlignItems(AlignItemsFlexStart))
	items := []Item{
		{Width: 30, Height: 40},
		{Width: 30, Height: 30, AlignSelf: &flexEnd},
		{Width: 30, Height: 20, AlignSelf: &center},
	}
	got := Compute(c, items)
	// Single line: line cross = container cross = 100
	// Item0: AlignItemsFlexStart -> Y=0
	// Item1: AlignSelfFlexEnd -> Y=100-30=70
	// Item2: AlignSelfCenter -> Y=(100-20)/2=40
	want := []Rect{
		{X: 0, Y: 0, Width: 30, Height: 40},
		{X: 30, Y: 70, Width: 30, Height: 30},
		{X: 60, Y: 40, Width: 30, Height: 20},
	}
	if !rectsEqual(got, want) {
		t.Errorf("AlignSelf:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_AlignContentFlexStart(t *testing.T) {
	c := NewContainer(WithSize(100, 100),
		WithWrap(WrapWrap),
		WithAlignContent(AlignContentFlexStart),
	)
	items := []Item{
		{Width: 100, Height: 20},
		{Width: 100, Height: 20},
		{Width: 100, Height: 20},
	}
	got := Compute(c, items)
	// totalCrossUsed = 20+20+20 = 60
	// freeCross = 100-60 = 40
	// lineStart = 0
	want := []Rect{
		{X: 0, Y: 0, Width: 100, Height: 20},
		{X: 0, Y: 20, Width: 100, Height: 20},
		{X: 0, Y: 40, Width: 100, Height: 20},
	}
	if !rectsEqual(got, want) {
		t.Errorf("AlignContentFlexStart:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_AlignContentFlexEnd(t *testing.T) {
	c := NewContainer(WithSize(100, 100),
		WithWrap(WrapWrap),
		WithAlignContent(AlignContentFlexEnd),
	)
	items := []Item{
		{Width: 100, Height: 20},
		{Width: 100, Height: 20},
		{Width: 100, Height: 20},
	}
	got := Compute(c, items)
	// totalCrossUsed = 60, freeCross = 40
	// lineStart = 40
	want := []Rect{
		{X: 0, Y: 40, Width: 100, Height: 20},
		{X: 0, Y: 60, Width: 100, Height: 20},
		{X: 0, Y: 80, Width: 100, Height: 20},
	}
	if !rectsEqual(got, want) {
		t.Errorf("AlignContentFlexEnd:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_AlignContentCenter(t *testing.T) {
	c := NewContainer(WithSize(100, 100),
		WithWrap(WrapWrap),
		WithAlignContent(AlignContentCenter),
	)
	items := []Item{
		{Width: 100, Height: 20},
		{Width: 100, Height: 20},
		{Width: 100, Height: 20},
	}
	got := Compute(c, items)
	// totalCrossUsed = 60, freeCross = 40
	// lineStart = 20
	want := []Rect{
		{X: 0, Y: 20, Width: 100, Height: 20},
		{X: 0, Y: 40, Width: 100, Height: 20},
		{X: 0, Y: 60, Width: 100, Height: 20},
	}
	if !rectsEqual(got, want) {
		t.Errorf("AlignContentCenter:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_AlignContentSpaceBetween(t *testing.T) {
	c := NewContainer(WithSize(100, 100),
		WithWrap(WrapWrap),
		WithAlignContent(AlignContentSpaceBetween),
	)
	items := []Item{
		{Width: 100, Height: 20},
		{Width: 100, Height: 20},
		{Width: 100, Height: 20},
	}
	got := Compute(c, items)
	// totalCrossUsed = 60, freeCross = 40
	// lineGap = 0 + 40/(3-1) = 20
	// lineStart = 0
	want := []Rect{
		{X: 0, Y: 0, Width: 100, Height: 20},
		{X: 0, Y: 40, Width: 100, Height: 20},
		{X: 0, Y: 80, Width: 100, Height: 20},
	}
	if !rectsEqual(got, want) {
		t.Errorf("AlignContentSpaceBetween:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_AlignContentSpaceAround(t *testing.T) {
	c := NewContainer(WithSize(100, 100),
		WithWrap(WrapWrap),
		WithAlignContent(AlignContentSpaceAround),
	)
	items := []Item{
		{Width: 100, Height: 20},
		{Width: 100, Height: 20},
		{Width: 100, Height: 20},
	}
	got := Compute(c, items)
	// totalCrossUsed = 60, freeCross = 40
	// dist = 40/3 = 13.333...
	// lineGap = 0 + 13.333... = 13.333...
	// lineStart = 13.333.../2 = 6.666...
	want := []Rect{
		{X: 0, Y: 40.0 / 6, Width: 100, Height: 20},
		{X: 0, Y: 40.0/6 + 20 + 40.0/3, Width: 100, Height: 20},
		{X: 0, Y: 40.0/6 + 40 + 2*40.0/3, Width: 100, Height: 20},
	}
	if !rectsEqual(got, want) {
		t.Errorf("AlignContentSpaceAround:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_AlignContentStretch(t *testing.T) {
	c := NewContainer(WithSize(100, 100),
		WithWrap(WrapWrap),
		WithAlignContent(AlignContentStretch),
	)
	items := []Item{
		{Width: 100, Height: 20},
		{Width: 100, Height: 20},
		{Width: 100, Height: 20},
	}
	got := Compute(c, items)
	// totalCrossUsed = 60, freeCross = 40
	// extraPerLine = 40/3 = 13.333...
	// line0: 33.333..., line1: 33.333..., line2: 33.333...
	// But items have explicit Height: 20, so sizes[idx].cross = 20 (clamped)
	// Stretch only applies to items with crossSize == 0.
	// Items have crossSize=20 after clamping, so they keep 20.
	// They just sit in the stretched lines.
	want := []Rect{
		{X: 0, Y: 0, Width: 100, Height: 20},
		{X: 0, Y: 100.0 / 3, Width: 100, Height: 20},
		{X: 0, Y: 200.0 / 3, Width: 100, Height: 20},
	}
	if !rectsEqual(got, want) {
		t.Errorf("AlignContentStretch:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_Gap(t *testing.T) {
	c := NewContainer(WithSize(210, 100), WithGap(10))
	items := []Item{
		{Width: 50, Height: 50},
		{Width: 50, Height: 50},
		{Width: 50, Height: 50},
	}
	got := Compute(c, items)
	// totalGap = 10*(3-1) = 20
	// totalAfter = 50+50+50 = 150
	// freeMain = 210-150-20 = 40 (not distributed, no grow)
	want := []Rect{
		{X: 0, Y: 0, Width: 50, Height: 50},
		{X: 60, Y: 0, Width: 50, Height: 50},
		{X: 120, Y: 0, Width: 50, Height: 50},
	}
	if !rectsEqual(got, want) {
		t.Errorf("Gap:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_CrossGap(t *testing.T) {
	c := NewContainer(WithSize(100, 120),
		WithWrap(WrapWrap),
		WithCrossGap(10),
	)
	items := []Item{
		{Width: 100, Height: 50},
		{Width: 100, Height: 50},
	}
	got := Compute(c, items)
	want := []Rect{
		{X: 0, Y: 0, Width: 100, Height: 50},
		{X: 0, Y: 60, Width: 100, Height: 50},
	}
	if !rectsEqual(got, want) {
		t.Errorf("CrossGap:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_Column(t *testing.T) {
	c := NewContainer(WithSize(100, 200), WithDirection(DirectionColumn))
	items := []Item{
		{Width: 50, Height: 50},
		{Width: 80, Height: 60},
	}
	got := Compute(c, items)
	// main = Height
	want := []Rect{
		{X: 0, Y: 0, Width: 50, Height: 50},
		{X: 0, Y: 50, Width: 80, Height: 60},
	}
	if !rectsEqual(got, want) {
		t.Errorf("Column:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_RowReverse(t *testing.T) {
	c := NewContainer(WithSize(100, 100), WithDirection(DirectionRowReverse))
	items := []Item{
		{Width: 30, Height: 50},
		{Width: 40, Height: 50},
	}
	got := Compute(c, items)
	// Without reverse: X=0,W=30; X=30,W=40
	// With reverse: X=100-0-30=70; X=100-30-40=30
	want := []Rect{
		{X: 70, Y: 0, Width: 30, Height: 50},
		{X: 30, Y: 0, Width: 40, Height: 50},
	}
	if !rectsEqual(got, want) {
		t.Errorf("RowReverse:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_ColumnReverse(t *testing.T) {
	c := NewContainer(WithSize(100, 100), WithDirection(DirectionColumnReverse))
	items := []Item{
		{Width: 50, Height: 30},
		{Width: 50, Height: 40},
	}
	got := Compute(c, items)
	// main = Height
	// Without reverse: Y=0,H=30; Y=30,H=40
	// With reverse: Y=100-0-30=70; Y=100-30-40=30
	want := []Rect{
		{X: 0, Y: 70, Width: 50, Height: 30},
		{X: 0, Y: 30, Width: 50, Height: 40},
	}
	if !rectsEqual(got, want) {
		t.Errorf("ColumnReverse:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_MaxClamp(t *testing.T) {
	c := NewContainer(WithSize(200, 100))
	items := []Item{
		{Width: 500, MaxWidth: 100},
		{Width: 50, MaxWidth: 200},
	}
	got := Compute(c, items)
	want := []Rect{
		{X: 0, Y: 0, Width: 100, Height: 100},
		{X: 100, Y: 0, Width: 50, Height: 100},
	}
	if !rectsEqual(got, want) {
		t.Errorf("MaxClamp:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_NoGrowWithZero(t *testing.T) {
	c := NewContainer(WithSize(200, 100))
	items := []Item{
		{Width: 0, Grow: 0}, // no grow, size 0
		{Width: 100, Grow: 0},
	}
	got := Compute(c, items)
	want := []Rect{
		{X: 0, Y: 0, Width: 0, Height: 100},
		{X: 0, Y: 0, Width: 100, Height: 100},
	}
	if !rectsEqual(got, want) {
		t.Errorf("NoGrowWithZero:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_ShrinkToZero(t *testing.T) {
	c := NewContainer(WithSize(10, 100))
	items := []Item{
		{Width: 100, Shrink: 1},
		{Width: 100, Shrink: 1},
	}
	got := Compute(c, items)
	// deficit = -(10 - 100 - 100) = 190
	// each shrinks by 95
	// item0: 100-95 = 5
	// item1: 100-95 = 5
	want := []Rect{
		{X: 0, Y: 0, Width: 5, Height: 100},
		{X: 5, Y: 0, Width: 5, Height: 100},
	}
	if !rectsEqual(got, want) {
		t.Errorf("ShrinkToZero:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_WrapWithGap(t *testing.T) {
	c := NewContainer(WithSize(100, 100), WithWrap(WrapWrap), WithGap(5))
	items := []Item{
		{Width: 45, Height: 40},
		{Width: 45, Height: 40},
		{Width: 45, Height: 40},
	}
	got := Compute(c, items)
	// item0: 45 <= 100 ✓
	// item1: 45+5+45=95 <= 100 ✓
	// item2: 95+5+45=145 > 100 ✗ -> new line
	want := []Rect{
		{X: 0, Y: 0, Width: 45, Height: 40},
		{X: 50, Y: 0, Width: 45, Height: 40},
		{X: 0, Y: 40, Width: 45, Height: 40},
	}
	if !rectsEqual(got, want) {
		t.Errorf("WrapWithGap:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_Order(t *testing.T) {
	c := NewContainer(WithSize(300, 100))
	// Items in source order with CSS order values: source[0]=order2, source[1]=order1, source[2]=order3.
	// Use zero cross size so stretch aligns to full container height.
	items := []Item{
		{Width: 50, Height: 0, Order: 2},
		{Width: 50, Height: 0, Order: 1},
		{Width: 50, Height: 0, Order: 3},
	}
	got := Compute(c, items)
	// Visual order should be: source[1] (order 1), source[0] (order 2), source[2] (order 3)
	// Rect positions are remapped to source order.
	// source[0] (order 2): second visual position => X=50
	// source[1] (order 1): first visual position => X=0
	// source[2] (order 3): third visual position => X=100
	want := []Rect{
		{X: 50, Y: 0, Width: 50, Height: 100},
		{X: 0, Y: 0, Width: 50, Height: 100},
		{X: 100, Y: 0, Width: 50, Height: 100},
	}
	if !rectsEqual(got, want) {
		t.Errorf("Order:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_Order_SourceOrderTiebreak(t *testing.T) {
	c := NewContainer(WithSize(200, 100))
	// Equal orders must preserve source order. Use zero cross size for stretch.
	items := []Item{
		{Width: 40, Height: 0, Order: 0},
		{Width: 30, Height: 0, Order: 0},
		{Width: 50, Height: 0, Order: 0},
	}
	got := Compute(c, items)
	want := []Rect{
		{X: 0, Y: 0, Width: 40, Height: 100},
		{X: 40, Y: 0, Width: 30, Height: 100},
		{X: 70, Y: 0, Width: 50, Height: 100},
	}
	if !rectsEqual(got, want) {
		t.Errorf("OrderSourceOrderTiebreak:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_Order_Negative(t *testing.T) {
	c := NewContainer(WithSize(300, 100))
	// Negative orders appear before zero and positive. Use zero cross size for stretch.
	items := []Item{
		{Width: 50, Height: 0, Order: 2},
		{Width: 50, Height: 0, Order: -1},
		{Width: 50, Height: 0, Order: 0},
		{Width: 50, Height: 0, Order: -5},
	}
	got := Compute(c, items)
	// Visual order by (order, srcIdx): [3(-5), 1(-1), 2(0), 0(2)]
	// source[3]: first => X=0
	// source[1]: second => X=50
	// source[2]: third => X=100
	// source[0]: fourth => X=150
	want := []Rect{
		{X: 150, Y: 0, Width: 50, Height: 100},
		{X: 50, Y: 0, Width: 50, Height: 100},
		{X: 100, Y: 0, Width: 50, Height: 100},
		{X: 0, Y: 0, Width: 50, Height: 100},
	}
	if !rectsEqual(got, want) {
		t.Errorf("OrderNegative:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_ContainerPaddingInsetsChildren(t *testing.T) {
	c := NewContainer(WithSize(100, 50), WithPaddingTRBL(10, 5, 10, 7))
	items := []Item{{Width: 20}}

	got := Compute(c, items)
	want := []Rect{{X: 7, Y: 10, Width: 20, Height: 30}}
	if !rectsEqual(got, want) {
		t.Errorf("ContainerPadding:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_ItemMarginConsumesSiblingSpace(t *testing.T) {
	c := NewContainer(WithSize(100, 20), WithAlignItems(AlignItemsFlexStart))
	items := []Item{
		{Width: 20, Height: 10, Margin: [4]float64{1, 5, 2, 5}},
		{Width: 20, Height: 10, Margin: [4]float64{1, 5, 2, 5}},
	}

	got := Compute(c, items)
	want := []Rect{
		{X: 5, Y: 1, Width: 20, Height: 10},
		{X: 35, Y: 1, Width: 20, Height: 10},
	}
	if !rectsEqual(got, want) {
		t.Errorf("ItemMargin:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestCompute_ItemPaddingExpandsBorderBox(t *testing.T) {
	c := NewContainer(WithSize(100, 40), WithAlignItems(AlignItemsFlexStart))
	items := []Item{{Width: 20, Height: 10, Padding: [4]float64{2, 4, 6, 8}}}

	got := Compute(c, items)
	want := []Rect{{X: 0, Y: 0, Width: 32, Height: 18}}
	if !rectsEqual(got, want) {
		t.Errorf("ItemPadding:\ngot  %+v\nwant %+v", got, want)
	}
}
