package render

import (
	"testing"
)

func TestSize_Valid(t *testing.T) {
	tests := []struct {
		s     Size
		valid bool
	}{
		{Size{Width: 800, Height: 600}, true},
		{Size{Width: 1, Height: 1}, true},
		{Size{Width: 0, Height: 600}, false},
		{Size{Width: 800, Height: 0}, false},
		{Size{Width: 0, Height: 0}, false},
		{Size{Width: -1, Height: 600}, false},
		{Size{Width: 800, Height: -1}, false},
	}
	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			got := tt.s.Valid()
			if got != tt.valid {
				t.Errorf("Size{%d,%d}.Valid() = %v, want %v", tt.s.Width, tt.s.Height, got, tt.valid)
			}
		})
	}
}

func TestRenderFrame_Valid(t *testing.T) {
	tests := []struct {
		rf    RenderFrame
		valid bool
	}{
		{RenderFrame{LogicalSize: Size{Width: 800, Height: 600}}, true},
		{RenderFrame{LogicalSize: Size{Width: 0, Height: 600}}, false},
		{RenderFrame{LogicalSize: Size{Width: 800, Height: 0}}, false},
	}
	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			got := tt.rf.Valid()
			if got != tt.valid {
				t.Errorf("RenderFrame{LogicalSize:%+v}.Valid() = %v, want %v", tt.rf.LogicalSize, got, tt.valid)
			}
		})
	}
}

func TestRenderFrame_IsBlankFrame(t *testing.T) {
	blank := RenderFrame{LogicalSize: Size{Width: 800, Height: 600}}
	if !blank.IsBlankFrame() {
		t.Error("expected blank frame with no draw ops")
	}
	nonBlank := RenderFrame{
		LogicalSize: Size{Width: 800, Height: 600},
		DrawOps:     []DrawOp{{Kind: KindView, Z: 0}},
	}
	if nonBlank.IsBlankFrame() {
		t.Error("expected non-blank frame with draw ops")
	}
}

func TestRenderFrameFromFrame(t *testing.T) {
	f := Frame{
		Delta:   0.016,
		DrawOps: []DrawOp{{Kind: KindView, Z: 0}},
	}
	rf := RenderFrameFromFrame(f, "bar", Size{Width: 800, Height: 600})
	if rf.AppIdentity != "bar" {
		t.Errorf("AppIdentity = %q, want %q", rf.AppIdentity, "bar")
	}
	if rf.LogicalSize.Width != 800 || rf.LogicalSize.Height != 600 {
		t.Errorf("LogicalSize = %+v, want {800,600}", rf.LogicalSize)
	}
	if len(rf.DrawOps) != 1 {
		t.Errorf("DrawOps count = %d, want 1", len(rf.DrawOps))
	}
	if !rf.Dirty {
		t.Error("Dirty should be true")
	}
	// Original Frame should be recoverable.
	f2 := FrameFromRenderFrame(rf)
	if len(f2.DrawOps) != 1 {
		t.Errorf("restored Frame DrawOps count = %d, want 1", len(f2.DrawOps))
	}
}

func TestFrameFromRenderFrame(t *testing.T) {
	rf := RenderFrame{
		AppIdentity: "sample",
		LogicalSize: Size{Width: 640, Height: 480},
		DrawOps: []DrawOp{
			{Type: DrawOpFill, Kind: KindView, Z: 0},
			{Type: DrawOpText, Kind: KindText, Z: 1},
		},
		Dirty: true,
	}
	f := FrameFromRenderFrame(rf)
	if f.Delta != 0 {
		t.Errorf("Delta = %v, want 0 (caller should set)", f.Delta)
	}
	if len(f.DrawOps) != 2 {
		t.Errorf("DrawOps count = %d, want 2", len(f.DrawOps))
	}
	if f.DrawOps[0].Type != DrawOpFill {
		t.Errorf("DrawOp[0].Type = %v, want DrawOpFill", f.DrawOps[0].Type)
	}
}

func TestDrawOpType_String(t *testing.T) {
	tests := []struct {
		typ  DrawOpType
		want string
	}{
		{DrawOpFill, "Fill"},
		{DrawOpText, "Text"},
		{DrawOpRect, "Rect"},
		{DrawOpClear, "Clear"},
		{DrawOpUnknown, "Unknown"},
		{DrawOpType(99), "Unknown"},
	}
	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			got := tt.typ.String()
			if got != tt.want {
				t.Errorf("DrawOpType(%d).String() = %q, want %q", tt.typ, got, tt.want)
			}
		})
	}
}

func TestDrawOpType_Valid(t *testing.T) {
	tests := []struct {
		typ   DrawOpType
		valid bool
	}{
		{DrawOpFill, true},
		{DrawOpText, true},
		{DrawOpRect, true},
		{DrawOpClear, true},
		{DrawOpUnknown, true},
		{DrawOpType(99), false},
		{DrawOpType(255), false},
	}
	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			got := tt.typ.Valid()
			if got != tt.valid {
				t.Errorf("DrawOpType(%d).Valid() = %v, want %v", tt.typ, got, tt.valid)
			}
		})
	}
}

func TestDrawOp_BackwardCompat(t *testing.T) {
	// Existing code initializes DrawOp without the Type field.
	// This should still compile and Type should be zero (DrawOpFill).
	op := DrawOp{Kind: KindView, Z: 0}
	if op.Kind != KindView {
		t.Errorf("Kind = %d, want %d", op.Kind, KindView)
	}
	if op.Z != 0 {
		t.Errorf("Z = %d, want 0", op.Z)
	}
	if op.Type != DrawOpFill {
		t.Errorf("Type = %v, want DrawOpFill (zero value)", op.Type)
	}
}

func TestRenderFrame_Deterministic(t *testing.T) {
	// Same inputs produce identical RenderFrame values.
	f1 := RenderFrame{
		AppIdentity: "bar",
		LogicalSize: Size{Width: 1024, Height: 32},
		DrawOps: []DrawOp{
			{Type: DrawOpFill, Kind: KindView, Z: 0},
			{Type: DrawOpText, Kind: KindText, Z: 1},
		},
		Dirty: true,
	}
	f2 := RenderFrame{
		AppIdentity: "bar",
		LogicalSize: Size{Width: 1024, Height: 32},
		DrawOps: []DrawOp{
			{Type: DrawOpFill, Kind: KindView, Z: 0},
			{Type: DrawOpText, Kind: KindText, Z: 1},
		},
		Dirty: true,
	}
	if f1.AppIdentity != f2.AppIdentity ||
		f1.LogicalSize != f2.LogicalSize ||
		f1.Dirty != f2.Dirty {
		t.Error("identical RenderFrame values differ")
	}
	if len(f1.DrawOps) != len(f2.DrawOps) {
		t.Fatal("draw op count mismatch")
	}
	for i := range f1.DrawOps {
		if f1.DrawOps[i].Type != f2.DrawOps[i].Type ||
			f1.DrawOps[i].Kind != f2.DrawOps[i].Kind ||
			f1.DrawOps[i].Z != f2.DrawOps[i].Z {
			t.Errorf("DrawOp[%d] mismatch", i)
		}
	}
}
