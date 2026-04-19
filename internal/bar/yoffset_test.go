package bar

import (
	"testing"

	module "my_bar/internal/bar/bar_components"
	flex "my_bar/internal/ui_toolkit/flex"
)

func TestApplyFlexRectsSetsYOffset(t *testing.T) {
	units := []module.LayoutUnit{
		{Name: "mod1", XOffset: 0, Width: 100},
		{Name: "mod2", XOffset: 0, Width: 50},
	}
	rects := []flex.Rect{
		{X: 0, Y: 10, W: 100, H: 30},
		{X: 110, Y: 5, W: 50, H: 30},
	}

	units = applyFlexRects(units, rects)

	if units[0].YOffset != 10 {
		t.Errorf("unit 0 YOffset should be 10, got %d", units[0].YOffset)
	}
	if units[1].YOffset != 5 {
		t.Errorf("unit 1 YOffset should be 5, got %d", units[1].YOffset)
	}
}
