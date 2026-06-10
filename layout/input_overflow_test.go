package layout

import (
	"testing"

	"toolkit/flex"
	"toolkit/render"
)

type testInputMarker struct{}

func (testInputMarker) RenderInputProps() {}

func TestDrawOpCarriesInputOverflowData(t *testing.T) {
	n := render.RenderNode{
		InputProps:                  &testInputMarker{},
		Text:                        "abcdef",
		CursorPos:                   6,
		ScrollOffset:                12,
		Alignment:                   1,
		OverflowIndicatorLeftStyle:  "left-overflow",
		OverflowIndicatorRightStyle: "right-overflow",
	}
	ops := BuildDrawOps([]PositionedNode{{Node: n, Rect: flex.Rect{X: 0, Y: 0, Width: 30, Height: 20}}})
	if len(ops) != 1 {
		t.Fatalf("len(ops) = %d, want 1", len(ops))
	}
	data, ok := ops[0].Data.(InputFieldData)
	if !ok {
		t.Fatalf("Data = %T, want InputFieldData", ops[0].Data)
	}
	if data.ScrollOffset != 12 || data.Alignment != 1 {
		t.Fatalf("overflow data = scroll %d align %d, want 12/1", data.ScrollOffset, data.Alignment)
	}
	if data.OverflowIndicatorLeftStyle != "left-overflow" || data.OverflowIndicatorRightStyle != "right-overflow" {
		t.Fatalf("indicator styles = %q/%q", data.OverflowIndicatorLeftStyle, data.OverflowIndicatorRightStyle)
	}
}
