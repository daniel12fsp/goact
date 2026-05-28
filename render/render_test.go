package render

import "testing"

func TestActionID_Valid(t *testing.T) {
	tests := []struct {
		id    ActionID
		valid bool
	}{
		{"nav:back", true},
		{"nav:forward", true},
		{"list:select_item", true},
		{"button:click", true},
		{"a:b", true},
		{"A:B", true},
		{"ns:action-42", true},
		{"", false},
		{":action", false},
		{"no-colon", false},
		{"namespace:", false},
		{"space :bad", false},
		{"bad:action!", false},
		{"a:b:c", false},
	}
	for _, tt := range tests {
		t.Run(string(tt.id), func(t *testing.T) {
			got := tt.id.Valid()
			if got != tt.valid {
				t.Errorf("ActionID(%q).Valid() = %v, want %v", tt.id, got, tt.valid)
			}
		})
	}
}

func TestKindValues(t *testing.T) {
	if KindUnknown != 0 {
		t.Errorf("KindUnknown = %d, want 0", KindUnknown)
	}
	if KindView != 1 {
		t.Errorf("KindView = %d, want 1", KindView)
	}
	if KindText != 2 {
		t.Errorf("KindText = %d, want 2", KindText)
	}
	if KindImage != 3 {
		t.Errorf("KindImage = %d, want 3", KindImage)
	}
	if KindStack != 4 {
		t.Errorf("KindStack = %d, want 4", KindStack)
	}
}

func TestFrame_Deterministic(t *testing.T) {
	f1 := Frame{Delta: 0.016, DrawOps: nil}
	f2 := Frame{Delta: 0.016, DrawOps: nil}
	if f1.Delta != f2.Delta {
		t.Errorf("Delta mismatch: %v != %v", f1.Delta, f2.Delta)
	}
	if (f1.DrawOps == nil) != (f2.DrawOps == nil) {
		t.Error("DrawOps nil mismatch")
	}
}

func TestDrawOp_TypeZeroValue(t *testing.T) {
	// Type field defaults to DrawOpFill (zero value) for backward compat.
	op := DrawOp{Kind: KindView, Z: 0}
	if op.Type != DrawOpFill {
		t.Errorf("DrawOp{}.Type = %v, want DrawOpFill", op.Type)
	}
}

func TestDrawOp_SupportsOpType(t *testing.T) {
	ops := []DrawOp{
		{Type: DrawOpFill, Kind: KindView, Z: 0},
		{Type: DrawOpText, Kind: KindText, Z: 1},
		{Type: DrawOpRect, Kind: KindView, Z: 2},
		{Type: DrawOpClear, Kind: KindUnknown, Z: 3},
	}
	for i, op := range ops {
		if !op.Type.Valid() {
			t.Errorf("ops[%d].Type (%v) not valid", i, op.Type)
		}
	}
}

func TestDrawOp_PayloadTypes(t *testing.T) {
	fillPayload := DrawFillPayload{X: 0, Y: 0, Width: 100, Height: 50, Color: 0xFF0000FF}
	op := DrawOp{Type: DrawOpFill, Kind: KindView, Z: 0, Payload: fillPayload}
	if op.Type != DrawOpFill {
		t.Errorf("Type = %v, want DrawOpFill", op.Type)
	}
	p, ok := op.Payload.(DrawFillPayload)
	if !ok {
		t.Fatal("Payload is not DrawFillPayload")
	}
	if p.Width != 100 || p.Height != 50 {
		t.Errorf("fill dims = %dx%d, want 100x50", p.Width, p.Height)
	}

	textPayload := DrawTextPayload{X: 10, Y: 20, Text: "Hello", Size: 14, Color: 0x000000FF}
	op2 := DrawOp{Type: DrawOpText, Kind: KindText, Z: 1, Payload: textPayload}
	tp, ok := op2.Payload.(DrawTextPayload)
	if !ok {
		t.Fatal("Payload is not DrawTextPayload")
	}
	if tp.Text != "Hello" {
		t.Errorf("text = %q, want %q", tp.Text, "Hello")
	}

	rectPayload := DrawRectPayload{X: 5, Y: 5, Width: 50, Height: 30, StrokeWidth: 2, Color: 0x000000FF}
	op3 := DrawOp{Type: DrawOpRect, Kind: KindView, Z: 2, Payload: rectPayload}
	rp, ok := op3.Payload.(DrawRectPayload)
	if !ok {
		t.Fatal("Payload is not DrawRectPayload")
	}
	if rp.StrokeWidth != 2 {
		t.Errorf("stroke width = %d, want 2", rp.StrokeWidth)
	}
}

func TestFrame_SupportsTypeField(t *testing.T) {
	// Frame still works with DrawOps that have Type field.
	f := Frame{
		Delta: 0.016,
		DrawOps: []DrawOp{
			{Type: DrawOpFill, Kind: KindView, Z: 0, InstanceKey: "bg"},
			{Type: DrawOpText, Kind: KindText, Z: 1, InstanceKey: "title"},
		},
	}
	if len(f.DrawOps) != 2 {
		t.Fatalf("unexpected op count: %d", len(f.DrawOps))
	}
	if f.DrawOps[0].Type != DrawOpFill {
		t.Errorf("op[0].Type = %v, want DrawOpFill", f.DrawOps[0].Type)
	}
	if f.DrawOps[1].InstanceKey != "title" {
		t.Errorf("op[1].InstanceKey = %q, want %q", f.DrawOps[1].InstanceKey, "title")
	}
}
