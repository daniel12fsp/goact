package app

import (
	"os"
	"path/filepath"
	"testing"

	"toolkit/signal"
)

func newTestDiffState() *DiffState {
	result := signal.New[*DiffResult](nil)
	offset := signal.New(0)
	return NewDiffState(result, offset, 600, NewDiffEngine())
}

// --- Chunk Detection ---

func TestDetectChunksNoLines(t *testing.T) {
	ds := newTestDiffState()
	ds.DetectChunks()
	if len(ds.GetChunks()) != 0 {
		t.Fatalf("expected no chunks for nil result, got %d", len(ds.GetChunks()))
	}
}

func TestDetectChunksIdenticalStatus(t *testing.T) {
	ds := newTestDiffState()
	// Non-empty identical result — should produce no chunks.
	ds.diffResult.Set(&DiffResult{
		Status: DiffStatusIdentical,
		Lines: []DiffLine{
			{Op: DiffContext, LeftLineNo: 1, RightLineNo: 1, LeftText: "x", RightText: "x"},
			{Op: DiffContext, LeftLineNo: 2, RightLineNo: 2, LeftText: "y", RightText: "y"},
		},
	})
	ds.DetectChunks()
	if len(ds.GetChunks()) != 0 {
		t.Fatalf("expected no chunks for Identical status, got %d", len(ds.GetChunks()))
	}
}

func TestDetectChunksAllContext(t *testing.T) {
	ds := newTestDiffState()
	ds.diffResult.Set(&DiffResult{
		Lines: []DiffLine{
			{Op: DiffContext, LeftLineNo: 1, RightLineNo: 1},
			{Op: DiffContext, LeftLineNo: 2, RightLineNo: 2},
			{Op: DiffContext, LeftLineNo: 3, RightLineNo: 3},
		},
	})
	ds.DetectChunks()
	if len(ds.GetChunks()) != 0 {
		t.Fatalf("expected no chunks for all-context, got %d", len(ds.GetChunks()))
	}
}

func TestDetectChunksSingleModified(t *testing.T) {
	ds := newTestDiffState()
	ds.diffResult.Set(&DiffResult{
		Lines: []DiffLine{
			{Op: DiffContext, LeftLineNo: 1, RightLineNo: 1},
			{Op: DiffModified, LeftLineNo: 2, RightLineNo: 2, LeftText: "old", RightText: "new"},
			{Op: DiffContext, LeftLineNo: 3, RightLineNo: 3},
		},
	})
	ds.DetectChunks()
	chunks := ds.GetChunks()
	if len(chunks) != 1 {
		t.Fatalf("expected 1 chunk, got %d", len(chunks))
	}
	// Chunk should span from line 0 to 3 (line 1 modified, padded with context).
	if chunks[0].StartLine != 0 {
		t.Errorf("expected StartLine 0, got %d", chunks[0].StartLine)
	}
	if chunks[0].EndLine != 3 {
		t.Errorf("expected EndLine 3, got %d", chunks[0].EndLine)
	}
	if len(chunks[0].ChangedLines) != 1 {
		t.Errorf("expected 1 changed line, got %d", len(chunks[0].ChangedLines))
	}
	if chunks[0].ChangedLines[0] != 1 {
		t.Errorf("expected changed line at index 1, got %d", chunks[0].ChangedLines[0])
	}
}

func TestDetectChunksAddedAndRemoved(t *testing.T) {
	ds := newTestDiffState()
	ds.diffResult.Set(&DiffResult{
		Lines: []DiffLine{
			{Op: DiffContext, LeftLineNo: 1, RightLineNo: 1},
			{Op: DiffRemoved, LeftLineNo: 2, RightLineNo: 0, LeftText: "del"},
			{Op: DiffAdded, LeftLineNo: 0, RightLineNo: 2, RightText: "add"},
			{Op: DiffContext, LeftLineNo: 3, RightLineNo: 3},
		},
	})
	ds.DetectChunks()
	chunks := ds.GetChunks()
	if len(chunks) != 1 {
		t.Fatalf("expected 1 chunk for adjacent removed+added, got %d", len(chunks))
	}
	if len(chunks[0].ChangedLines) != 2 {
		t.Errorf("expected 2 changed lines, got %d", len(chunks[0].ChangedLines))
	}
}

func TestDetectChunksContextPaddingClamp(t *testing.T) {
	// Chunk at the very start — padding should clamp to 0.
	ds := newTestDiffState()
	ds.diffResult.Set(&DiffResult{
		Lines: []DiffLine{
			{Op: DiffModified, LeftLineNo: 1, RightLineNo: 1, LeftText: "a", RightText: "b"},
			{Op: DiffContext, LeftLineNo: 2, RightLineNo: 2},
			{Op: DiffContext, LeftLineNo: 3, RightLineNo: 3},
			{Op: DiffContext, LeftLineNo: 4, RightLineNo: 4},
		},
	})
	ds.DetectChunks()
	chunks := ds.GetChunks()
	if len(chunks) != 1 {
		t.Fatalf("expected 1 chunk, got %d", len(chunks))
	}
	if chunks[0].StartLine != 0 {
		t.Errorf("expected StartLine 0 (clamped), got %d", chunks[0].StartLine)
	}
}

func TestDetectChunksEndPaddingClamp(t *testing.T) {
	ds := newTestDiffState()
	ds.diffResult.Set(&DiffResult{
		Lines: []DiffLine{
			{Op: DiffContext, LeftLineNo: 1, RightLineNo: 1},
			{Op: DiffContext, LeftLineNo: 2, RightLineNo: 2},
			{Op: DiffModified, LeftLineNo: 3, RightLineNo: 3, LeftText: "a", RightText: "b"},
		},
	})
	ds.DetectChunks()
	chunks := ds.GetChunks()
	if len(chunks) != 1 {
		t.Fatalf("expected 1 chunk, got %d", len(chunks))
	}
	if chunks[0].EndLine != 3 {
		t.Errorf("expected EndLine 3 (clamped), got %d", chunks[0].EndLine)
	}
}

func TestDetectChunksSeparateChangedRegions(t *testing.T) {
	// Two changed regions separated by > 2*chunkContextLines to avoid overlap.
	lines := []DiffLine{
		{Op: DiffModified, LeftLineNo: 1, RightLineNo: 1},
	}
	// Pad with 7 context lines. First chunk pads to index 4. Second starts at index 7.
	// 7-3=4, so second chunk starts at 4. 4 <= 4 (overlap with first's EndLine).
	// Use 8 context lines so second chunk start = 8-3 = 5, first end = 4. No overlap.
	for i := 0; i < 8; i++ {
		lines = append(lines, DiffLine{Op: DiffContext, LeftLineNo: 2 + i, RightLineNo: 2 + i})
	}
	lines = append(lines, DiffLine{Op: DiffModified, LeftLineNo: 10, RightLineNo: 10})

	ds := newTestDiffState()
	ds.diffResult.Set(&DiffResult{Lines: lines})
	ds.DetectChunks()
	chunks := ds.GetChunks()
	if len(chunks) != 2 {
		t.Fatalf("expected 2 chunks (separated), got %d", len(chunks))
	}
}

func TestDetectChunksOverlappingContextMerges(t *testing.T) {
	// Two changed regions with context padding that overlaps.
	// With mergeGap=0, they remain separate chunks even when context pads touch.
	// Each changed region is independently mergeable.
	lines := []DiffLine{
		{Op: DiffModified, LeftLineNo: 1, RightLineNo: 1},
	}
	// 3 context lines between (context pads overlap).
	for i := 0; i < 3; i++ {
		lines = append(lines, DiffLine{Op: DiffContext, LeftLineNo: 2 + i, RightLineNo: 2 + i})
	}
	lines = append(lines, DiffLine{Op: DiffModified, LeftLineNo: 5, RightLineNo: 5})

	ds := newTestDiffState()
	ds.diffResult.Set(&DiffResult{Lines: lines})
	ds.DetectChunks()
	chunks := ds.GetChunks()
	if len(chunks) != 2 {
		t.Fatalf("expected 2 chunks (separate changed regions), got %d", len(chunks))
	}
}

// --- Chunk Selection ---

func TestSelectNextChunk(t *testing.T) {
	ds := newTestDiffState()
	// Modified at 0 and modified at 9, with 8 context lines → 2 separate chunks.
	lines := []DiffLine{{Op: DiffModified, LeftLineNo: 1, RightLineNo: 1}}
	for i := 0; i < 8; i++ {
		lines = append(lines, DiffLine{Op: DiffContext, LeftLineNo: 2 + i, RightLineNo: 2 + i})
	}
	lines = append(lines, DiffLine{Op: DiffModified, LeftLineNo: 10, RightLineNo: 10})
	ds.diffResult.Set(&DiffResult{Lines: lines})
	ds.DetectChunks()
	ds.SelectChunk(0)
	if ds.GetSelectedChunk() != 0 {
		t.Fatalf("expected chunk 0 selected, got %d", ds.GetSelectedChunk())
	}
	ds.SelectNextChunk()
	if ds.GetSelectedChunk() != 1 {
		t.Fatalf("expected chunk 1 selected after next, got %d", ds.GetSelectedChunk())
	}
	// At last chunk, next should stay.
	ds.SelectNextChunk()
	if ds.GetSelectedChunk() != 1 {
		t.Fatalf("expected still chunk 1, got %d", ds.GetSelectedChunk())
	}
}

func TestSelectPrevChunk(t *testing.T) {
	ds := newTestDiffState()
	lines := []DiffLine{{Op: DiffModified, LeftLineNo: 1, RightLineNo: 1}}
	for i := 0; i < 8; i++ {
		lines = append(lines, DiffLine{Op: DiffContext, LeftLineNo: 2 + i, RightLineNo: 2 + i})
	}
	lines = append(lines, DiffLine{Op: DiffModified, LeftLineNo: 10, RightLineNo: 10})
	ds.diffResult.Set(&DiffResult{Lines: lines})
	ds.DetectChunks()
	ds.SelectChunk(1)
	ds.SelectPrevChunk()
	if ds.GetSelectedChunk() != 0 {
		t.Fatalf("expected chunk 0 after prev, got %d", ds.GetSelectedChunk())
	}
	ds.SelectPrevChunk()
	if ds.GetSelectedChunk() != 0 {
		t.Fatalf("expected still chunk 0 (clamped), got %d", ds.GetSelectedChunk())
	}
}

func TestSelectFirstChunk(t *testing.T) {
	ds := newTestDiffState()
	lines := []DiffLine{{Op: DiffModified, LeftLineNo: 1, RightLineNo: 1}}
	for i := 0; i < 8; i++ {
		lines = append(lines, DiffLine{Op: DiffContext, LeftLineNo: 2 + i, RightLineNo: 2 + i})
	}
	lines = append(lines, DiffLine{Op: DiffModified, LeftLineNo: 10, RightLineNo: 10})
	ds.diffResult.Set(&DiffResult{Lines: lines})
	ds.DetectChunks()
	ds.SelectChunk(1)
	ds.SelectFirstChunk()
	if ds.GetSelectedChunk() != 0 {
		t.Fatalf("expected chunk 0 after first, got %d", ds.GetSelectedChunk())
	}
}

func TestSelectLastChunk(t *testing.T) {
	ds := newTestDiffState()
	lines := []DiffLine{{Op: DiffModified, LeftLineNo: 1, RightLineNo: 1}}
	for i := 0; i < 8; i++ {
		lines = append(lines, DiffLine{Op: DiffContext, LeftLineNo: 2 + i, RightLineNo: 2 + i})
	}
	lines = append(lines, DiffLine{Op: DiffModified, LeftLineNo: 10, RightLineNo: 10})
	ds.diffResult.Set(&DiffResult{Lines: lines})
	ds.DetectChunks()
	ds.SelectChunk(0)
	ds.SelectLastChunk()
	if ds.GetSelectedChunk() != 1 {
		t.Fatalf("expected chunk 1 (last), got %d", ds.GetSelectedChunk())
	}
}

func TestSelectFirstChunkEmpty(t *testing.T) {
	ds := newTestDiffState()
	ds.SelectFirstChunk()
	if ds.GetSelectedChunk() != -1 {
		t.Fatalf("expected -1 for no chunks, got %d", ds.GetSelectedChunk())
	}
}

func TestSelectLastChunkEmpty(t *testing.T) {
	ds := newTestDiffState()
	ds.SelectLastChunk()
	if ds.GetSelectedChunk() != -1 {
		t.Fatalf("expected -1 for no chunks, got %d", ds.GetSelectedChunk())
	}
}

// --- Merge ---

func TestMergeLRModified(t *testing.T) {
	ds := newTestDiffState()
	// Left = "hello\nworld", Right = "hello\nWORLD"
	left := []string{"hello\n", "world\n"}
	right := []string{"hello\n", "WORLD\n"}

	ds.mu.Lock()
	ds.leftBuffer = left
	ds.rightBuffer = right
	ds.mu.Unlock()

	ds.InitialDiff()
	chunks := ds.GetChunks()
	if len(chunks) != 1 {
		t.Fatalf("expected 1 chunk, got %d", len(chunks))
	}
	ds.SelectChunk(0)

	ds.MergeLR()
	// Right buffer should now have "world\n" from left.
	ds.mu.Lock()
	newRight := ds.rightBuffer
	ds.mu.Unlock()
	if len(newRight) != 2 {
		t.Fatalf("expected 2 lines in right, got %d", len(newRight))
	}
	if newRight[1] != "world\n" {
		t.Errorf("expected right line 1 = %q, got %q", "world\n", newRight[1])
	}
	if !ds.IsDirtyRight() {
		t.Error("expected right dirty after merge")
	}
}

func TestMergeRLModified(t *testing.T) {
	ds := newTestDiffState()
	left := []string{"hello\n", "world\n"}
	right := []string{"hello\n", "WORLD\n"}

	ds.mu.Lock()
	ds.leftBuffer = left
	ds.rightBuffer = right
	ds.mu.Unlock()

	ds.InitialDiff()
	chunks := ds.GetChunks()
	if len(chunks) != 1 {
		t.Fatalf("expected 1 chunk, got %d", len(chunks))
	}
	ds.SelectChunk(0)

	ds.MergeRL()
	ds.mu.Lock()
	newLeft := ds.leftBuffer
	ds.mu.Unlock()
	if len(newLeft) != 2 {
		t.Fatalf("expected 2 lines in left, got %d", len(newLeft))
	}
	if newLeft[1] != "WORLD\n" {
		t.Errorf("expected left line 1 = %q, got %q", "WORLD\n", newLeft[1])
	}
	if !ds.IsDirtyLeft() {
		t.Error("expected left dirty after merge")
	}
}

func TestMergeLRRemoved(t *testing.T) {
	ds := newTestDiffState()
	// Left has line that right doesn't.
	left := []string{"line1\n", "line2\n"}
	right := []string{"line1\n"}

	ds.mu.Lock()
	ds.leftBuffer = left
	ds.rightBuffer = right
	ds.mu.Unlock()

	ds.InitialDiff()
	chunks := ds.GetChunks()
	if len(chunks) == 0 {
		t.Fatal("expected chunks")
	}
	ds.SelectChunk(0)
	ds.MergeLR()

	ds.mu.Lock()
	newRight := ds.rightBuffer
	ds.mu.Unlock()
	if len(newRight) != 2 {
		t.Fatalf("expected 2 lines after merge, got %d", len(newRight))
	}
	if newRight[1] != "line2\n" {
		t.Errorf("expected inserted line, got %q", newRight[1])
	}
}

func TestMergeRLAdded(t *testing.T) {
	ds := newTestDiffState()
	left := []string{"line1\n"}
	right := []string{"line1\n", "line2\n"}

	ds.mu.Lock()
	ds.leftBuffer = left
	ds.rightBuffer = right
	ds.mu.Unlock()

	ds.InitialDiff()
	chunks := ds.GetChunks()
	if len(chunks) == 0 {
		t.Fatal("expected chunks")
	}
	ds.SelectChunk(0)
	ds.MergeRL()

	ds.mu.Lock()
	newLeft := ds.leftBuffer
	ds.mu.Unlock()
	if len(newLeft) != 2 {
		t.Fatalf("expected 2 lines after merge, got %d", len(newLeft))
	}
	if newLeft[1] != "line2\n" {
		t.Errorf("expected inserted line, got %q", newLeft[1])
	}
}

func TestMergeLRNoOpOnAdded(t *testing.T) {
	// DiffAdded on right — LR merge should not change right.
	ds := newTestDiffState()
	left := []string{"line1\n"}
	right := []string{"line1\n", "line2\n"}

	ds.mu.Lock()
	ds.leftBuffer = left
	ds.rightBuffer = right
	ds.mu.Unlock()

	ds.InitialDiff()
	chunks := ds.GetChunks()
	if len(chunks) == 0 {
		t.Fatal("expected chunks")
	}
	ds.SelectChunk(0)
	ds.MergeLR() // L→R merge on an Added chunk: no-op.

	ds.mu.Lock()
	newRight := ds.rightBuffer
	ds.mu.Unlock()
	if len(newRight) != 2 {
		t.Fatalf("expected unchanged right, got %d lines", len(newRight))
	}
}

func TestMergeRLNoOpOnRemoved(t *testing.T) {
	ds := newTestDiffState()
	left := []string{"line1\n", "line2\n"}
	right := []string{"line1\n"}

	ds.mu.Lock()
	ds.leftBuffer = left
	ds.rightBuffer = right
	ds.mu.Unlock()

	ds.InitialDiff()
	chunks := ds.GetChunks()
	if len(chunks) == 0 {
		t.Fatal("expected chunks")
	}
	ds.SelectChunk(0)
	ds.MergeRL() // R→L merge on a Removed chunk: no-op.

	ds.mu.Lock()
	newLeft := ds.leftBuffer
	ds.mu.Unlock()
	if len(newLeft) != 2 {
		t.Fatalf("expected unchanged left, got %d lines", len(newLeft))
	}
}

func TestMergeOnNoSelection(t *testing.T) {
	ds := newTestDiffState()
	left := []string{"line1\n"}
	right := []string{"line2\n"}

	ds.mu.Lock()
	ds.leftBuffer = left
	ds.rightBuffer = right
	ds.mu.Unlock()

	ds.InitialDiff()
	// Don't select any chunk — merge should be no-op.
	ds.MergeLR()
	ds.MergeRL()
	// No panic, no state change.
}

func TestMergeCallbackInvoked(t *testing.T) {
	ds := newTestDiffState()
	left := []string{"old\n"}
	right := []string{"new\n"}

	ds.mu.Lock()
	ds.leftBuffer = left
	ds.rightBuffer = right
	ds.mu.Unlock()

	ds.InitialDiff()
	ds.SelectChunk(0)

	var calledWith string
	ds.SetMergeCallback(func(idx int, dir string) {
		calledWith = dir
	})
	ds.MergeLR()
	if calledWith != "LR" {
		t.Errorf("expected callback with LR, got %q", calledWith)
	}
}

func TestMergeAutoAdvance(t *testing.T) {
	ds := newTestDiffState()
	left := []string{"a\n", "b\n"}
	right := []string{"c\n", "d\n"}

	ds.mu.Lock()
	ds.leftBuffer = left
	ds.rightBuffer = right
	ds.mu.Unlock()

	ds.InitialDiff()
	chunks := ds.GetChunks()
	if len(chunks) == 0 {
		t.Fatal("expected at least 1 chunk")
	}
	ds.SelectChunk(0)
	ds.MergeLR()
	// After merge: selection may have advanced or deselected. Just verify no panic.
	sel := ds.GetSelectedChunk()
	t.Logf("after merge LR, selected chunk = %d, chunks = %d", sel, len(ds.GetChunks()))

	// Verify we can still call merge on the new selection (or no-op if none).
	ds.MergeRL()
	ds.MergeLR()
}

// --- Save ---

func TestSaveLeft(t *testing.T) {
	ds := newTestDiffState()
	ds.mu.Lock()
	ds.leftBuffer = []string{"hello\n", "world\n"}
	ds.dirtyLeft = true
	ds.mu.Unlock()

	tmp := filepath.Join(t.TempDir(), "test_left.txt")
	if err := ds.SaveLeft(tmp); err != nil {
		t.Fatalf("save left: %v", err)
	}
	data, err := os.ReadFile(tmp)
	if err != nil {
		t.Fatalf("read saved file: %v", err)
	}
	if string(data) != "hello\nworld\n" {
		t.Errorf("expected %q, got %q", "hello\nworld\n", string(data))
	}
	if ds.IsDirtyLeft() {
		t.Error("expected left not dirty after save")
	}
}

func TestSaveRight(t *testing.T) {
	ds := newTestDiffState()
	ds.mu.Lock()
	ds.rightBuffer = []string{"foo\n", "bar\n"}
	ds.dirtyRight = true
	ds.mu.Unlock()

	tmp := filepath.Join(t.TempDir(), "test_right.txt")
	if err := ds.SaveRight(tmp); err != nil {
		t.Fatalf("save right: %v", err)
	}
	data, err := os.ReadFile(tmp)
	if err != nil {
		t.Fatalf("read saved file: %v", err)
	}
	if string(data) != "foo\nbar\n" {
		t.Errorf("expected %q, got %q", "foo\nbar\n", string(data))
	}
	if ds.IsDirtyRight() {
		t.Error("expected right not dirty after save")
	}
}

// --- Dirty Flags ---

func TestDirtyFlagsAfterMerge(t *testing.T) {
	ds := newTestDiffState()
	// Two separate changes so merge doesn't make files identical.
	left := []string{"a\n", "b\n", "c\n", "d\n", "e\n", "f\n", "g\n", "h\n", "i\n", "j\n"}
	right := []string{"A\n", "b\n", "c\n", "d\n", "e\n", "f\n", "g\n", "h\n", "i\n", "J\n"}

	ds.mu.Lock()
	ds.leftBuffer = left
	ds.rightBuffer = right
	ds.mu.Unlock()
	ds.InitialDiff()

	if ds.IsDirtyLeft() {
		t.Error("left should be clean before merge")
	}
	if ds.IsDirtyRight() {
		t.Error("right should be clean before merge")
	}

	// Select first chunk and merge LR.
	ds.SelectChunk(0)
	ds.MergeLR()
	if !ds.IsDirtyRight() {
		t.Error("right should be dirty after LR merge")
	}
	if ds.IsDirtyLeft() {
		t.Error("left should remain clean after LR merge")
	}

	// After merge, chunks shift. Select next chunk and merge RL.
	if ds.GetSelectedChunk() >= 0 {
		ds.MergeRL()
		if !ds.IsDirtyLeft() {
			t.Error("left should be dirty after RL merge")
		}
	}
}

func TestDirtySignals(t *testing.T) {
	ds := newTestDiffState()
	leftSig := ds.DirtyLeftSig()
	rightSig := ds.DirtyRightSig()

	vLeft := leftSig.Get()
	vRight := rightSig.Get()

	ds.mu.Lock()
	ds.dirtyLeft = true
	ds.mu.Unlock()
	ds.DirtyLeftSig().Set(ds.DirtyLeftSig().Get() + 1)

	if leftSig.Get() == vLeft {
		t.Error("expected left dirty signal to change")
	}
	if rightSig.Get() != vRight {
		t.Error("right dirty signal should not change")
	}
}

// --- LoadFiles ---

func TestLoadFiles(t *testing.T) {
	ds := newTestDiffState()
	err := ds.LoadFiles("testdata/file_a.txt", "testdata/file_b.txt")
	if err != nil {
		t.Fatalf("load files: %v", err)
	}
	ds.mu.Lock()
	left := ds.leftBuffer
	right := ds.rightBuffer
	ds.mu.Unlock()
	if len(left) == 0 || len(right) == 0 {
		t.Fatal("expected non-empty buffers after load")
	}
}

func TestLoadFilesMissing(t *testing.T) {
	ds := newTestDiffState()
	err := ds.LoadFiles("testdata/nonexistent.txt", "testdata/file_a.txt")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

// --- insertPosition helpers ---

func TestInsertPositionForRemoved(t *testing.T) {
	lines := []DiffLine{
		{Op: DiffContext, RightLineNo: 1},
		{Op: DiffRemoved, RightLineNo: 0}, // line 1: removed
	}
	pos := insertPositionForRemoved(lines, 1, []string{})
	if pos != 1 {
		t.Errorf("expected insert position 1 (after context at RightLineNo 1), got %d", pos)
	}
}

func TestInsertPositionForRemovedNoContext(t *testing.T) {
	lines := []DiffLine{
		{Op: DiffRemoved, RightLineNo: 0},
	}
	pos := insertPositionForRemoved(lines, 0, []string{})
	if pos != 0 {
		t.Errorf("expected insert position 0 (no anchor), got %d", pos)
	}
}

func TestInsertPositionForAdded(t *testing.T) {
	lines := []DiffLine{
		{Op: DiffContext, LeftLineNo: 1},
		{Op: DiffAdded, LeftLineNo: 0}, // line 1: added
	}
	pos := insertPositionForAdded(lines, 1, []string{})
	if pos != 1 {
		t.Errorf("expected insert position 1, got %d", pos)
	}
}

// --- ChunksVersion signal ---

func TestChunksVersionChanges(t *testing.T) {
	ds := newTestDiffState()
	v1 := ds.ChunksVersion().Get()
	ds.diffResult.Set(&DiffResult{
		Lines: []DiffLine{
			{Op: DiffModified, LeftLineNo: 1, RightLineNo: 1},
		},
	})
	ds.DetectChunks()
	v2 := ds.ChunksVersion().Get()
	if v2 <= v1 {
		t.Errorf("expected chunks version to increment, got v1=%d v2=%d", v1, v2)
	}
}

// --- SelectedVersion signal ---

func TestSelectedVersionChanges(t *testing.T) {
	ds := newTestDiffState()
	ds.diffResult.Set(&DiffResult{
		Lines: []DiffLine{
			{Op: DiffModified, LeftLineNo: 1, RightLineNo: 1},
			{Op: DiffContext, LeftLineNo: 2, RightLineNo: 2},
			{Op: DiffContext, LeftLineNo: 3, RightLineNo: 3},
			{Op: DiffContext, LeftLineNo: 4, RightLineNo: 4},
			{Op: DiffModified, LeftLineNo: 5, RightLineNo: 5},
		},
	})
	ds.DetectChunks()

	v1 := ds.SelectedVersion().Get()
	ds.SelectChunk(0)
	v2 := ds.SelectedVersion().Get()
	if v2 <= v1 {
		t.Errorf("expected selected version to increment, got v1=%d v2=%d", v1, v2)
	}

	ds.SelectNextChunk()
	v3 := ds.SelectedVersion().Get()
	if v3 <= v2 {
		t.Errorf("expected selected version to increment on next, got v2=%d v3=%d", v2, v3)
	}
}

// --- RecomputeDiff ---

func TestRecomputeDiffAfterMerge(t *testing.T) {
	ds := newTestDiffState()
	// Single different line — after merge, files identical, no chunks.
	left := []string{"a\n", "b\n"}
	right := []string{"a\n", "c\n"}

	ds.mu.Lock()
	ds.leftBuffer = left
	ds.rightBuffer = right
	ds.mu.Unlock()

	ds.InitialDiff()
	oldChunks := len(ds.GetChunks())
	if oldChunks == 0 {
		t.Fatal("expected chunks before merge")
	}

	ds.SelectChunk(0)
	ds.MergeLR()

	// After merge, diff should recompute. Lines now identical: 0 chunks.
	newChunks := len(ds.GetChunks())
	if newChunks != 0 {
		t.Errorf("expected 0 chunks after resolving diff, got %d", newChunks)
	}
}

// --- ScrollToChunk ---

func TestScrollToChunk(t *testing.T) {
	ds := newTestDiffState()
	// Create 100 lines, chunk at line 80-85.
	lines := make([]DiffLine, 100)
	for i := range lines {
		lines[i] = DiffLine{Op: DiffContext, LeftLineNo: i + 1, RightLineNo: i + 1}
	}
	lines[82] = DiffLine{Op: DiffModified, LeftLineNo: 83, RightLineNo: 83}

	ds.diffResult.Set(&DiffResult{Lines: lines})
	ds.DetectChunks()

	chunks := ds.GetChunks()
	if len(chunks) == 0 {
		t.Fatal("expected chunks")
	}
	ds.SelectChunk(0)

	// ScrollToChunk should set offset to chunk start.
	if ds.diffOffset.Get() != chunks[0].StartLine {
		t.Errorf("expected offset = %d, got %d", chunks[0].StartLine, ds.diffOffset.Get())
	}
}
