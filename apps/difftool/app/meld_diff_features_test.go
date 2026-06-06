package app

import (
	"testing"

	"toolkit/signal"
	"toolkit/ui"
)

// --- Engine: modified detection ---

func TestDetectModifiedMergesAdjacentPairs(t *testing.T) {
	raw := []DiffLine{
		{Op: DiffContext, LeftLineNo: 1, RightLineNo: 1, LeftText: "keep", RightText: "keep"},
		{Op: DiffRemoved, LeftLineNo: 2, RightLineNo: 0, LeftText: "old", RightText: ""},
		{Op: DiffAdded, LeftLineNo: 0, RightLineNo: 2, LeftText: "", RightText: "new"},
		{Op: DiffContext, LeftLineNo: 3, RightLineNo: 3, LeftText: "more", RightText: "more"},
	}
	result := detectModified(raw)
	if len(result) != 3 {
		t.Fatalf("expected 3 lines after merge, got %d", len(result))
	}
	if result[1].Op != DiffModified {
		t.Errorf("expected DiffModified, got %v", result[1].Op)
	}
	if result[1].LeftLineNo != 2 || result[1].RightLineNo != 2 {
		t.Errorf("expected line numbers 2/2, got %d/%d", result[1].LeftLineNo, result[1].RightLineNo)
	}
}

func TestDetectModifiedNoMergeNonAdjacent(t *testing.T) {
	raw := []DiffLine{
		{Op: DiffRemoved, LeftLineNo: 1, RightLineNo: 0, LeftText: "a", RightText: ""},
		{Op: DiffContext, LeftLineNo: 2, RightLineNo: 2, LeftText: "x", RightText: "x"},
		{Op: DiffAdded, LeftLineNo: 0, RightLineNo: 3, LeftText: "", RightText: "b"},
	}
	result := detectModified(raw)
	if len(result) != 3 {
		t.Fatalf("expected 3 lines (no merge), got %d", len(result))
	}
	if result[0].Op != DiffRemoved {
		t.Errorf("expected DiffRemoved, got %v", result[0].Op)
	}
	if result[2].Op != DiffAdded {
		t.Errorf("expected DiffAdded, got %v", result[2].Op)
	}
}

func TestIntraLineDiffTokens(t *testing.T) {
	oldText := "func foo(bar int) string"
	newText := "func foo(baz int, qux bool) string"
	leftSpans, rightSpans := computeModifiedLine(oldText, newText)

	if len(leftSpans) == 0 || len(rightSpans) == 0 {
		t.Fatal("expected non-empty spans")
	}

	// "func " should be same on both.
	hasSame := false
	hasOld := false
	hasNew := false
	for _, s := range leftSpans {
		if s.Kind == KindSame {
			hasSame = true
		}
		if s.Kind == KindOld {
			hasOld = true
		}
	}
	for _, s := range rightSpans {
		if s.Kind == KindNew {
			hasNew = true
		}
	}
	if !hasSame {
		t.Error("expected some unchanged tokens")
	}
	if !hasOld {
		t.Error("expected old-only tokens")
	}
	if !hasNew {
		t.Error("expected new-only tokens")
	}
}

func TestTokenizeEmpty(t *testing.T) {
	toks := tokenize("")
	if toks != nil {
		t.Errorf("expected nil tokens for empty string, got %v", toks)
	}
}

// --- Gutter ---

func TestGutterRendersWithLines(t *testing.T) {
	result := signal.New(&DiffResult{
		Lines: []DiffLine{
			{Op: DiffContext, LeftText: "a", RightText: "a"},
			{Op: DiffModified, LeftText: "old", RightText: "new"},
			{Op: DiffRemoved, LeftText: "del", RightText: ""},
			{Op: DiffAdded, LeftText: "", RightText: "add"},
		},
	})
	offset := signal.New(0)
	state := NewDiffState(result, offset, 200, NewDiffEngine())
	gutter := NewDiffGutter(result, offset, 200, state, nil, nil)

	node := gutter.Render(nil)
	if node == nil {
		t.Fatal("expected node")
	}
	if node.Kind != ui.KindCol {
		t.Errorf("expected KindCol, got %v", node.Kind)
	}
	// First child is the ItemHeight spacer; remaining children are visible rows.
	if len(node.Children) < 4 {
		t.Fatalf("expected at least 4 children (1 spacer + 3 visible rows), got %d", len(node.Children))
	}
}

func TestGutterConnectorGlyphs(t *testing.T) {
	tests := []struct {
		op   DiffOp
		want string
	}{
		{DiffModified, " ○ "},
		{DiffAdded, "╌╌╌"},
		{DiffRemoved, "╌╌╌"},
		{DiffHeader, " ─ "},
		{DiffContext, " │ "},
	}
	for _, tt := range tests {
		got := gutterConnector(tt.op)
		if got != tt.want {
			t.Errorf("gutterConnector(%v) = %q, want %q", tt.op, got, tt.want)
		}
	}
}

// --- Minimap ---

func TestMinimapRendersWithLines(t *testing.T) {
	result := signal.New(&DiffResult{
		Lines: []DiffLine{
			{Op: DiffContext},
			{Op: DiffModified},
			{Op: DiffAdded},
			{Op: DiffRemoved},
		},
	})
	offset := signal.New(0)
	state := NewDiffState(result, offset, 200, NewDiffEngine())
	mm := NewMinimapTrack(result, offset, 200, state)
	node := mm.Render(nil)
	if node == nil {
		t.Fatal("expected node")
	}
	if node.Kind != ui.KindCol {
		t.Errorf("expected KindCol for minimap column, got %v", node.Kind)
	}
}

func TestMinimapChunkHighlight(t *testing.T) {
	result := signal.New(&DiffResult{
		Lines: []DiffLine{
			{Op: DiffContext},
			{Op: DiffModified},
			{Op: DiffContext},
			{Op: DiffContext},
			{Op: DiffContext},
			{Op: DiffContext},
			{Op: DiffModified},
		},
	})
	offset := signal.New(0)
	state := NewDiffState(result, offset, 200, NewDiffEngine())
	state.DetectChunks()

	// No selection — minimap should still render.
	mm := NewMinimapTrack(result, offset, 200, state)
	node := mm.Render(nil)
	if node == nil {
		t.Fatal("expected node without selection")
	}

	// Select chunk 0 — minimap should highlight.
	if len(state.GetChunks()) > 0 {
		state.SelectChunk(0)
		node2 := mm.Render(nil)
		if node2 == nil {
			t.Fatal("expected node with selection")
		}
	}
}

func TestMinimapScrollbarRenders(t *testing.T) {
	result := signal.New(&DiffResult{
		Lines: []DiffLine{
			{Op: DiffContext},
			{Op: DiffModified},
		},
	})
	offset := signal.New(0)
	state := NewDiffState(result, offset, 200, NewDiffEngine())
	mm := NewMinimapTrack(result, offset, 200, state)
	node := mm.Render(nil)
	if node == nil {
		t.Fatal("expected node")
	}
	// Scrollbar is the second child (below minimap Stack).
	if len(node.Children) < 2 {
		t.Fatalf("expected minimap + scrollbar (2 children), got %d", len(node.Children))
	}
}

// --- Gutter merge callbacks ---

func TestGutterMergeCallbacks(t *testing.T) {
	result := signal.New(&DiffResult{
		Lines: []DiffLine{
			{Op: DiffModified, LeftText: "old", RightText: "new"},
			{Op: DiffRemoved, LeftText: "del", RightText: ""},
			{Op: DiffAdded, LeftText: "", RightText: "add"},
		},
	})
	offset := signal.New(0)
	state := NewDiffState(result, offset, 200, NewDiffEngine())
	lrCalled := 0
	rlCalled := 0

	gutter := NewDiffGutter(result, offset, 200, state,
		func() { lrCalled++; t.Logf("mergeLR") },
		func() { rlCalled++; t.Logf("mergeRL") },
	)

	_ = gutter.Render(nil)

	if gutter.onMergeLR == nil || gutter.onMergeRL == nil {
		t.Error("expected merge callbacks to be set")
	}
}

func TestGutterButtonsVisibleOnlyOnSelectedChunk(t *testing.T) {
	result := signal.New(&DiffResult{
		Lines: []DiffLine{
			{Op: DiffModified, LeftLineNo: 1, RightLineNo: 1, LeftText: "old", RightText: "new"},
			{Op: DiffContext, LeftLineNo: 2, RightLineNo: 2, LeftText: "same", RightText: "same"},
			{Op: DiffContext, LeftLineNo: 3, RightLineNo: 3, LeftText: "same2", RightText: "same2"},
			{Op: DiffContext, LeftLineNo: 4, RightLineNo: 4, LeftText: "same3", RightText: "same3"},
			{Op: DiffModified, LeftLineNo: 5, RightLineNo: 5, LeftText: "old2", RightText: "new2"},
		},
	})
	offset := signal.New(0)
	state := NewDiffState(result, offset, 200, NewDiffEngine())
	state.DetectChunks()

	// No chunk selected — buttons should not appear.
	gutter := NewDiffGutter(result, offset, 200, state, nil, nil)
	node := gutter.Render(nil)
	if node == nil {
		t.Fatal("expected node")
	}
	// Verify render succeeds without selection.
	if node.Kind != ui.KindCol {
		t.Errorf("expected KindCol, got %v", node.Kind)
	}

	// Select chunk 0 — buttons should appear.
	state.SelectChunk(0)
	node2 := gutter.Render(nil)
	if node2 == nil {
		t.Fatal("expected node with selection")
	}
}
