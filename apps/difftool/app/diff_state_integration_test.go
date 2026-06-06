package app

import (
	"testing"
)

// TestMergeOnlySelectedChunk verifies that merging one chunk leaves other chunks intact.
func TestMergeOnlySelectedChunk(t *testing.T) {
	ds := newTestDiffState()

	// Two files with 2 separate changed regions, enough gap to form 2 distinct chunks.
	// We'll construct buffers that create 2 unambiguous chunks.
	left := []string{
		"same0\n",
		"LEFT1\n", // changed
		"same2\n",
		"same3\n",
		"same4\n",
		"same5\n",
		"same6\n",
		"same7\n",
		"same8\n",
		"same9\n",
		"same10\n",
		"LEFT11\n", // changed
		"same12\n",
	}
	right := []string{
		"same0\n",
		"RIGHT1\n", // changed
		"same2\n",
		"same3\n",
		"same4\n",
		"same5\n",
		"same6\n",
		"same7\n",
		"same8\n",
		"same9\n",
		"same10\n",
		"RIGHT11\n", // changed
		"same12\n",
	}

	ds.mu.Lock()
	ds.leftBuffer = left
	ds.rightBuffer = right
	ds.mu.Unlock()

	ds.InitialDiff()

	chunks := ds.GetChunks()
	t.Logf("initial chunks: %d", len(chunks))
	for i, c := range chunks {
		t.Logf("  chunk %d: StartLine=%d EndLine=%d ChangedLines=%v",
			i, c.StartLine, c.EndLine, c.ChangedLines)
	}

	if len(chunks) < 2 {
		t.Fatalf("expected at least 2 chunks, got %d. Gap may be too small for Context=3.", len(chunks))
	}

	// Select and merge ONLY the first chunk (LR).
	ds.SelectChunk(0)
	ds.MergeLR()

	// After merge, we should still have chunks remaining (chunk 2).
	afterChunks := ds.GetChunks()
	t.Logf("chunks after merging chunk 0: %d", len(afterChunks))
	for i, c := range afterChunks {
		t.Logf("  chunk %d: StartLine=%d EndLine=%d ChangedLines=%v",
			i, c.StartLine, c.EndLine, c.ChangedLines)
	}

	if len(afterChunks) == 0 {
		t.Error("BUG: after merging only chunk 0, all chunks disappeared. Both files now appear identical but second change was not merged.")
	}

	// Verify right buffer still has RIGHT11 at index 11.
	ds.mu.Lock()
	newRight := ds.rightBuffer
	ds.mu.Unlock()
	t.Logf("right buffer after merge:")
	for i, line := range newRight {
		t.Logf("  [%d] = %q", i, line)
	}

	if len(newRight) != len(right) {
		t.Fatalf("right buffer length changed: %d -> %d", len(right), len(newRight))
	}

	// Line 1 should now be LEFT1 (merged).
	if newRight[1] != "LEFT1\n" {
		t.Errorf("expected right[1]=%q (merged from left), got %q", "LEFT1\n", newRight[1])
	}
	// Line 11 should still be RIGHT11 (NOT merged — chunk 2 untouched).
	if newRight[11] != "RIGHT11\n" {
		t.Errorf("BUG: right[11] should remain %q (chunk 2 not merged), got %q", "RIGHT11\n", newRight[11])
	}
}

// TestMergeTwoChunksSequentially merges both chunks and verifies files become identical.
func TestMergeTwoChunksSequentially(t *testing.T) {
	ds := newTestDiffState()

	left := []string{
		"same0\n",
		"LEFT1\n",
		"same2\n",
		"same3\n",
		"same4\n",
		"same5\n",
		"same6\n",
		"same7\n",
		"same8\n",
		"same9\n",
		"same10\n",
		"LEFT11\n",
		"same12\n",
	}
	right := []string{
		"same0\n",
		"RIGHT1\n",
		"same2\n",
		"same3\n",
		"same4\n",
		"same5\n",
		"same6\n",
		"same7\n",
		"same8\n",
		"same9\n",
		"same10\n",
		"RIGHT11\n",
		"same12\n",
	}

	ds.mu.Lock()
	ds.leftBuffer = left
	ds.rightBuffer = right
	ds.mu.Unlock()

	ds.InitialDiff()
	chunks := ds.GetChunks()
	t.Logf("initial chunks: %d", len(chunks))
	if len(chunks) < 2 {
		t.Skip("need 2+ chunks for sequential merge test; diff Context=3 may merge them")
	}

	// Merge first chunk.
	ds.SelectChunk(0)
	ds.MergeLR()
	t.Logf("after merge 0: chunks=%d, selected=%d", len(ds.GetChunks()), ds.GetSelectedChunk())

	// Merge remaining chunk(s).
	if ds.GetSelectedChunk() >= 0 {
		ds.MergeLR()
		t.Logf("after merge 1: chunks=%d", len(ds.GetChunks()))
	}

	// Both files should now be identical.
	remainingChunks := len(ds.GetChunks())
	t.Logf("remaining chunks: %d", remainingChunks)

	ds.mu.Lock()
	finalRight := ds.rightBuffer
	ds.mu.Unlock()

	// Right should match left everywhere.
	for i := range left {
		if finalRight[i] != left[i] {
			t.Errorf("line %d: expected right=%q to match left=%q", i, left[i], finalRight[i])
		}
	}
}

// TestMergeOnlySelectedChunkRL same as LR but right→left direction.
func TestMergeOnlySelectedChunkRL(t *testing.T) {
	ds := newTestDiffState()

	left := []string{
		"same0\n",
		"LEFT1\n",
		"same2\n",
		"same3\n",
		"same4\n",
		"same5\n",
		"same6\n",
		"same7\n",
		"same8\n",
		"same9\n",
		"same10\n",
		"LEFT11\n",
		"same12\n",
	}
	right := []string{
		"same0\n",
		"RIGHT1\n",
		"same2\n",
		"same3\n",
		"same4\n",
		"same5\n",
		"same6\n",
		"same7\n",
		"same8\n",
		"same9\n",
		"same10\n",
		"RIGHT11\n",
		"same12\n",
	}

	ds.mu.Lock()
	ds.leftBuffer = left
	ds.rightBuffer = right
	ds.mu.Unlock()

	ds.InitialDiff()
	chunks := ds.GetChunks()
	if len(chunks) < 2 {
		t.Skip("need 2+ chunks; diff Context=3 may merge them")
	}

	ds.SelectChunk(1)
	ds.MergeRL()

	ds.mu.Lock()
	newLeft := ds.leftBuffer
	ds.mu.Unlock()

	// Line 1 should still be LEFT1 (chunk 0 NOT merged).
	if newLeft[1] != "LEFT1\n" {
		t.Errorf("BUG: left[1] should remain %q, got %q", "LEFT1\n", newLeft[1])
	}
	// Line 11 should now be RIGHT11 (chunk 1 merged RL).
	if newLeft[11] != "RIGHT11\n" {
		t.Errorf("expected left[11]=%q after RL merge, got %q", "RIGHT11\n", newLeft[11])
	}

	afterChunks := ds.GetChunks()
	if len(afterChunks) == 0 && newLeft[1] != "RIGHT1\n" {
		t.Error("BUG: all chunks disappeared after merging only chunk 1")
	}
}
