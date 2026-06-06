package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"toolkit/core"
	"toolkit/flex"
	toolkitimage "toolkit/image"
	"toolkit/layout"
	renderhless "toolkit/renderer/headless"
	"toolkit/styles"
	"toolkit/ui"
)

// TestFullPipelineChunkMerge exercises the entire pipeline:
// real files → render → chunk nav → merge → re-render → draw ops → pixels.
func TestFullPipelineChunkMerge(t *testing.T) {
	m := NewMeldWithFiles("testdata/file_a.txt", "testdata/file_b.txt", 600)
	m.view.Set(MeldViewDiff)

	vp := flex.Rect{Width: 960, Height: 600}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	imgLoader := toolkitimage.NewLoader(toolkitimage.DefaultProvider(0))

	// Render → Convert triggers Mount → async goroutine starts.
	node := m.Render(vp)
	ui.Convert(node, ctx, imgLoader)

	// Wait for async diff computation to finish.
	deadline := time.After(2 * time.Second)
	for m.Diff() == nil || m.Diff().Result().Get() == nil {
		select {
		case <-deadline:
			t.Fatal("timed out waiting for async diff computation")
		default:
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Force re-render after async result.
	node2 := m.Render(vp)

	// === Step 2: Verify render tree has text ===
	tree, _ := ui.Convert(node2, ctx, imgLoader)
	textNodes := countRenderNodes(&tree.Root)
	t.Logf("render tree: %d text nodes", textNodes)
	if textNodes < 2 {
		t.Fatalf("expected text nodes in render tree, got %d", textNodes)
	}
	if !findRenderText(&tree.Root, "line") {
		t.Fatal("diff content ('line') not found in render tree")
	}
	t.Log("Step 2 PASS: render tree has diff text")

	// === Step 3: Verify layout produces positioned nodes ===
	positioned, _ := layout.LayoutNode(&tree.Root, vp)
	textPanes := 0
	for _, pn := range positioned {
		if pn.Rect.Width > 0 && pn.Rect.Height > 0 && pn.Node.Text != "" {
			textPanes++
		}
	}
	t.Logf("layout: %d positioned nodes, %d with text", len(positioned), textPanes)
	if textPanes < 2 {
		for _, pn := range positioned {
			if pn.Node.Text != "" {
				t.Logf("  text %q at {x:%.0f y:%.0f w:%.0f h:%.0f}",
					pn.Node.Text, pn.Rect.X, pn.Rect.Y, pn.Rect.Width, pn.Rect.Height)
			}
		}
		t.Fatalf("expected positioned text nodes, got %d", textPanes)
	}
	t.Log("Step 3 PASS: positioned nodes have text")

	// === Step 4: Build draw ops ===
	ops := layout.BuildDrawOps(positioned)
	textOps := 0
	for _, op := range ops {
		if op.Kind == layout.DrawOpText {
			textOps++
		}
	}
	t.Logf("draw ops: %d total, %d text ops", len(ops), textOps)
	if textOps == 0 {
		t.Fatal("no text draw ops produced")
	}

	kindCounts := map[layout.DrawOpKind]int{}
	for _, op := range ops {
		kindCounts[op.Kind]++
	}
	t.Logf("op kind counts: %v", kindCounts)
	if kindCounts[4] > 0 && kindCounts[5] == 0 {
		t.Log("WARNING: Clip ops without ClipPop detected")
	}
	t.Log("Step 4 PASS: draw ops contain text")

	// === Step 5: Rasterize ===
	fp := resolveTestFontProvider()
	rast := renderhless.NewRasterizer(styles.DefaultRegistry(), fp)
	buf := rast.Snapshot(int(vp.Width), int(vp.Height), ops)
	if buf == nil {
		t.Fatal("rasterizer returned nil pixel buffer")
	}
	bright := countBright(buf.Pixels, int(vp.Width), 28, 100, 20)
	t.Logf("bright pixels at (50,28): %d", bright)
	if bright < 10 {
		t.Errorf("expected visible text at (50,28), got %d bright pixels", bright)
	}
	t.Log("Step 5 PASS: pixels visible")

	// === Step 6: Chunk navigation + merge + verify pipeline survives ===
	state := m.Diff().State()
	chunks := state.GetChunks()
	t.Logf("chunks after initial diff: %d", len(chunks))
	if len(chunks) == 0 {
		t.Fatal("expected chunks in real file diff")
	}

	state.SelectChunk(0)
	t.Logf("selected chunk 0: StartLine=%d EndLine=%d Changed=%d",
		chunks[0].StartLine, chunks[0].EndLine, len(chunks[0].ChangedLines))

	state.MergeLR()
	t.Logf("after merge: chunks=%d dirtyRight=%v",
		len(state.GetChunks()), state.IsDirtyRight())

	// Re-render after merge.
	node3 := m.Render(vp)
	tree3, _ := ui.Convert(node3, ctx, imgLoader)
	positioned3, _ := layout.LayoutNode(&tree3.Root, vp)
	ops3 := layout.BuildDrawOps(positioned3)

	textOps3 := 0
	for _, op := range ops3 {
		if op.Kind == layout.DrawOpText {
			textOps3++
		}
	}
	if textOps3 == 0 {
		t.Fatal("no text draw ops after merge — merge broke rendering")
	}

	buf3 := rast.Snapshot(int(vp.Width), int(vp.Height), ops3)
	if buf3 == nil {
		t.Fatal("rasterizer after merge returned nil")
	}
	bright3 := countBright(buf3.Pixels, int(vp.Width), 28, 100, 20)
	if bright3 < 10 {
		t.Errorf("expected visible text after merge, got %d bright pixels", bright3)
	}
	t.Logf("Step 6 PASS: chunk merge pipeline intact, %d bright pixels", bright3)
}

// TestChunkKeyDispatchPipeline exercises keyboard-driven chunk navigation + merge
// through the real event pipeline (not direct injection). Verifies auto-focus routes
// keys to the diff view and Alt+Arrow merge works end-to-end.
func TestChunkKeyDispatchPipeline(t *testing.T) {
	m := NewMeldWithFiles("testdata/file_a.txt", "testdata/file_b.txt", 600)
	m.view.Set(MeldViewDiff)

	vp := flex.Rect{Width: 960, Height: 600}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	imgLoader := toolkitimage.NewLoader(toolkitimage.DefaultProvider(0))

	// Trigger async diff.
	node := m.Render(vp)
	ui.Convert(node, ctx, imgLoader)
	deadline := time.After(2 * time.Second)
	for m.Diff() == nil || m.Diff().Result().Get() == nil {
		select {
		case <-deadline:
			t.Fatal("async diff timed out")
		default:
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Re-render to pick up diff result and auto-focus.
	node2 := m.Render(vp)
	tree2, _ := ui.Convert(node2, ctx, imgLoader)
	_, regions := layout.LayoutNode(&tree2.Root, vp)

	// Set up real pipeline (production path).
	pipeline := core.NewEventPipeline()
	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		target := m.TargetForRegion(r)
		hits[i] = core.HitResult{Target: target, Region: r}
		if r.AutoFocus {
			pipeline.SetAutoFocusTarget(target, true)
		}
	}
	pipeline.UpdateTree(hits)

	// Verify auto-focus succeeded.
	if f := pipeline.FocusManager().Focused(); f == nil || f.NodeIdentity() != "diff-view" {
		t.Fatalf("auto-focus failed: focused=%v", f)
	}

	// Navigate to first chunk through pipeline.
	pipeline.Process([]core.Event{{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: keyArrowDown, Source: "test"},
	}}, m)

	state := m.Diff().State()
	if state.GetSelectedChunk() < 0 {
		t.Fatal("ArrowDown through pipeline did not select a chunk")
	}
	t.Logf("after ArrowDown: selected chunk = %d", state.GetSelectedChunk())

	// Send AltLeft to update pipeline modifier state, then ArrowRight for merge.
	pipeline.Process([]core.Event{{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: core.KeyAltLeft, Source: "test"},
	}}, m)
	pipeline.Process([]core.Event{{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: keyArrowRight, Source: "test"},
	}}, m)

	if !state.IsDirtyRight() {
		t.Error("Alt+Right through pipeline did not trigger merge")
	}
	t.Logf("after Alt+Right: chunks=%d selected=%d dirtyRight=%v",
		len(state.GetChunks()), state.GetSelectedChunk(), state.IsDirtyRight())

	// Re-render + verify draw ops survive.
	node3 := m.Render(vp)
	tree3, _ := ui.Convert(node3, ctx, imgLoader)
	positioned, _ := layout.LayoutNode(&tree3.Root, vp)
	ops := layout.BuildDrawOps(positioned)

	textOps := 0
	for _, op := range ops {
		if op.Kind == layout.DrawOpText {
			textOps++
		}
	}
	if textOps == 0 {
		t.Fatal("no text draw ops after pipeline key-driven chunk merge")
	}
	t.Logf("after pipeline key dispatch merge: %d text ops", textOps)
}

// TestMergeThenRenderMultipleTimes stresses the pipeline by merging and re-rendering.
func TestMergeThenRenderMultipleTimes(t *testing.T) {
	m := NewMeldWithFiles("testdata/file_a.txt", "testdata/file_b.txt", 600)
	m.view.Set(MeldViewDiff)

	vp := flex.Rect{Width: 960, Height: 600}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	imgLoader := toolkitimage.NewLoader(toolkitimage.DefaultProvider(0))

	node := m.Render(vp)
	ui.Convert(node, ctx, imgLoader)
	deadline := time.After(2 * time.Second)
	for m.Diff() == nil || m.Diff().Result().Get() == nil {
		select {
		case <-deadline:
			t.Fatal("async diff timed out")
		default:
		}
		time.Sleep(10 * time.Millisecond)
	}

	state := m.Diff().State()
	chunks := state.GetChunks()
	if len(chunks) == 0 {
		t.Skip("no chunks")
	}

	// Merge all chunks one at a time, rendering after each.
	for i := 0; i < len(chunks); i++ {
		state.SelectChunk(0) // always select first (chunks shift after merges)
		state.MergeLR()

		// Render after each merge.
		rn := m.Render(vp)
		tree, _ := ui.Convert(rn, ctx, imgLoader)
		pos, _ := layout.LayoutNode(&tree.Root, vp)
		ops := layout.BuildDrawOps(pos)

		textOps := 0
		for _, op := range ops {
			if op.Kind == layout.DrawOpText {
				textOps++
			}
		}
		t.Logf("merge %d/%d: %d text ops, %d chunks remaining",
			i+1, len(chunks), textOps, len(state.GetChunks()))

		if textOps == 0 {
			t.Fatalf("merge %d broke rendering: 0 text ops", i+1)
		}

		if len(state.GetChunks()) == 0 {
			break
		}
	}

	// Final render.
	rn := m.Render(vp)
	tree, _ := ui.Convert(rn, ctx, imgLoader)
	pos, _ := layout.LayoutNode(&tree.Root, vp)
	ops := layout.BuildDrawOps(pos)

	textOps := 0
	for _, op := range ops {
		if op.Kind == layout.DrawOpText {
			textOps++
		}
	}
	t.Logf("final render: %d text ops", textOps)
	if textOps == 0 {
		t.Fatal("final render has no text")
	}
}

// TestRenderAfterSave verifies the pipeline after SaveLeft/SaveRight.
func TestRenderAfterSave(t *testing.T) {
	m := NewMeldWithFiles("testdata/file_a.txt", "testdata/file_b.txt", 600)
	m.view.Set(MeldViewDiff)

	vp := flex.Rect{Width: 960, Height: 600}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	imgLoader := toolkitimage.NewLoader(toolkitimage.DefaultProvider(0))

	node := m.Render(vp)
	ui.Convert(node, ctx, imgLoader)
	deadline := time.After(2 * time.Second)
	for m.Diff() == nil || m.Diff().Result().Get() == nil {
		select {
		case <-deadline:
			t.Fatal("async diff timed out")
		default:
		}
		time.Sleep(10 * time.Millisecond)
	}

	state := m.Diff().State()
	chunks := state.GetChunks()
	if len(chunks) == 0 {
		t.Skip("no chunks")
	}

	state.SelectChunk(0)
	state.MergeLR()

	// Save to temp file.
	tmp := t.TempDir()
	savePath := tmp + "/saved.txt"
	if err := state.SaveRight(savePath); err != nil {
		t.Fatalf("save failed: %v", err)
	}
	if _, err := os.Stat(savePath); err != nil {
		t.Fatalf("saved file not created: %v", err)
	}
	if state.IsDirtyRight() {
		t.Error("expected clean after save")
	}

	// Render after save. Files may be identical now — check for header or status message.
	rn := m.Render(vp)
	tree, _ := ui.Convert(rn, ctx, imgLoader)
	hasContent := findRenderText(&tree.Root, "file_a") ||
		findRenderText(&tree.Root, "identical") ||
		findRenderText(&tree.Root, "line")
	if !hasContent {
		t.Error("no recognizable diff content after save")
	}
	pos, _ := layout.LayoutNode(&tree.Root, vp)
	ops := layout.BuildDrawOps(pos)

	textOps := 0
	for _, op := range ops {
		if op.Kind == layout.DrawOpText {
			textOps++
		}
	}
	if textOps == 0 {
		t.Fatal("no text ops after save")
	}
	t.Logf("render after save: %d text ops — pipeline intact", textOps)
}

// TestMergeOneChunkOfTwoDoesNotShowIdentical validates the user scenario:
// when a file has 2 differing chunks and only 1 is merged, the diff must
// NOT show "Files are identical" — the second chunk must remain visible.
// Validates through the full pipeline: render → layout → draw ops → headless rasterizer.
func TestMergeOneChunkOfTwoDoesNotShowIdentical(t *testing.T) {
	m := NewMeldWithFiles("testdata/multi_chunk_a.txt", "testdata/multi_chunk_b.txt", 600)
	m.view.Set(MeldViewDiff)

	vp := flex.Rect{Width: 960, Height: 600}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	imgLoader := toolkitimage.NewLoader(toolkitimage.DefaultProvider(0))

	// Step 1: Trigger Mount + async diff.
	node := m.Render(vp)
	ui.Convert(node, ctx, imgLoader)
	deadline := time.After(2 * time.Second)
	for m.Diff() == nil || m.Diff().Result().Get() == nil {
		select {
		case <-deadline:
			t.Fatal("timed out waiting for async diff computation")
		default:
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Step 2: Verify 2 chunks.
	state := m.Diff().State()
	initialChunks := state.GetChunks()
	t.Logf("initial chunks: %d", len(initialChunks))
	for i, c := range initialChunks {
		t.Logf("  chunk %d: StartLine=%d EndLine=%d ChangedLines=%v",
			i, c.StartLine, c.EndLine, c.ChangedLines)
	}
	if len(initialChunks) < 2 {
		t.Fatalf("expected at least 2 chunks, got %d. Test data must produce 2 chunks.", len(initialChunks))
	}

	// Step 3: Re-render to pick up initial diff result.
	m.Render(vp)

	// Step 4: Merge ONLY the first chunk (chunk 0).
	state.SelectChunk(0)
	state.MergeLR()

	// Step 5: Verify state — should still have chunks (not 0).
	afterChunks := state.GetChunks()
	t.Logf("chunks after merge: %d, dirtyRight=%v, selected=%d",
		len(afterChunks), state.IsDirtyRight(), state.GetSelectedChunk())
	if len(afterChunks) == 0 {
		t.Error("BUG: after merging only chunk 0, all chunks disappeared. Diff shows 'Files are identical' but second change was not merged.")
	}

	// Step 6: Verify right buffer still has the second chunk's original content.
	rightBuf := state.RightBufferLines()
	foundSecondChunk := false
	for _, line := range rightBuf {
		if containsStr(line, "CHUNK2-RIGHT") {
			foundSecondChunk = true
			break
		}
	}
	if !foundSecondChunk {
		t.Error("BUG: right buffer lost CHUNK2-RIGHT — merge overwrote the second chunk's content")
	}

	// Step 7: Full pipeline render after partial merge.
	node2 := m.Render(vp)
	tree, _ := ui.Convert(node2, ctx, imgLoader)

	// Step 8: Verify render tree does NOT show "Files are identical".
	if findRenderText(&tree.Root, "Files are identical") {
		t.Error("BUG: render tree shows 'Files are identical' after merging only one of two chunks")
	}

	// Step 9: Verify render tree still has diff content.
	hasContent := findRenderText(&tree.Root, "CHUNK2")
	t.Logf("render tree has CHUNK2 content: %v", hasContent)
	if !hasContent {
		t.Error("BUG: render tree missing second chunk content after partial merge")
	}

	// Step 10: Layout and draw ops.
	positioned, _ := layout.LayoutNode(&tree.Root, vp)
	ops := layout.BuildDrawOps(positioned)

	textOps := 0
	for _, op := range ops {
		if op.Kind == layout.DrawOpText {
			textOps++
		}
	}
	t.Logf("draw ops after partial merge: %d total, %d text ops", len(ops), textOps)
	if textOps < 2 {
		t.Errorf("expected multiple text ops (header + diff content), got %d", textOps)
	}

	// Step 11: Headless rasterizer snapshot.
	fp := resolveTestFontProvider()
	rast := renderhless.NewRasterizer(styles.DefaultRegistry(), fp)
	buf := rast.Snapshot(int(vp.Width), int(vp.Height), ops)
	if buf == nil {
		t.Fatal("rasterizer snapshot returned nil")
	}

	// Step 12: Pixel verification — text should be visible.
	bright := countBright(buf.Pixels, int(vp.Width), 28, 100, 20)
	t.Logf("bright pixels at (50,28): %d (expected > 10)", bright)
	if bright < 10 {
		t.Errorf("text not visible after partial merge: %d bright pixels", bright)
	}

	// Step 13: Save PNG baseline.
	if os.Getenv("UPDATE_BASELINE") != "" {
		pngPath := filepath.Join("testdata", "multi_chunk_partial_merge.png")
		if err := renderhless.SavePNG(buf, pngPath); err != nil {
			t.Fatalf("SavePNG: %v", err)
		}
		t.Logf("baseline written to %s", pngPath)
	}
}

// TestMergeOneChunkOfTwoRL same as LR but in the right→left direction.
func TestMergeOneChunkOfTwoRL(t *testing.T) {
	m := NewMeldWithFiles("testdata/multi_chunk_a.txt", "testdata/multi_chunk_b.txt", 600)
	m.view.Set(MeldViewDiff)

	vp := flex.Rect{Width: 960, Height: 600}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	imgLoader := toolkitimage.NewLoader(toolkitimage.DefaultProvider(0))

	node := m.Render(vp)
	ui.Convert(node, ctx, imgLoader)
	deadline := time.After(2 * time.Second)
	for m.Diff() == nil || m.Diff().Result().Get() == nil {
		select {
		case <-deadline:
			t.Fatal("timed out")
		default:
		}
		time.Sleep(10 * time.Millisecond)
	}

	state := m.Diff().State()
	chunks := state.GetChunks()
	if len(chunks) < 2 {
		t.Skip("need 2+ chunks")
	}

	m.Render(vp)

	// Merge chunk 1 (second chunk) RL.
	state.SelectChunk(1)
	state.MergeRL()

	// First chunk must remain in left buffer.
	leftBuf := state.LeftBufferLines()
	foundFirstChunk := false
	for _, line := range leftBuf {
		if containsStr(line, "CHUNK1-LEFT") {
			foundFirstChunk = true
			break
		}
	}
	if !foundFirstChunk {
		t.Error("BUG: left buffer lost CHUNK1-LEFT — RL merge of chunk 1 overwrote chunk 0")
	}

	// Render + verify not identical.
	node2 := m.Render(vp)
	tree, _ := ui.Convert(node2, ctx, imgLoader)
	if findRenderText(&tree.Root, "Files are identical") {
		t.Error("BUG: shows 'Files are identical' after merging only one chunk")
	}
	if !findRenderText(&tree.Root, "CHUNK1") {
		t.Error("BUG: missing first chunk content after RL merge of second chunk")
	}
}

// TestMergeOneChunkOfTwoGolden verifies the partial-merge output matches the saved baseline.
func TestMergeOneChunkOfTwoGolden(t *testing.T) {
	m := NewMeldWithFiles("testdata/multi_chunk_a.txt", "testdata/multi_chunk_b.txt", 600)
	m.view.Set(MeldViewDiff)

	vp := flex.Rect{Width: 960, Height: 600}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	imgLoader := toolkitimage.NewLoader(toolkitimage.DefaultProvider(0))

	node := m.Render(vp)
	ui.Convert(node, ctx, imgLoader)
	deadline := time.After(2 * time.Second)
	for m.Diff() == nil || m.Diff().Result().Get() == nil {
		select {
		case <-deadline:
			t.Fatal("timed out")
		default:
		}
		time.Sleep(10 * time.Millisecond)
	}

	state := m.Diff().State()
	chunks := state.GetChunks()
	if len(chunks) < 2 {
		t.Skip("need 2+ chunks")
	}

	m.Render(vp)
	state.SelectChunk(0)
	state.MergeLR()

	// Render through full pipeline.
	node2 := m.Render(vp)
	tree, _ := ui.Convert(node2, ctx, imgLoader)
	positioned, _ := layout.LayoutNode(&tree.Root, vp)
	ops := layout.BuildDrawOps(positioned)

	fp := resolveTestFontProvider()
	rast := renderhless.NewRasterizer(styles.DefaultRegistry(), fp)
	buf := rast.Snapshot(int(vp.Width), int(vp.Height), ops)
	if buf == nil {
		t.Fatal("rasterizer snapshot returned nil")
	}

	baselinePath := filepath.Join("testdata", "multi_chunk_partial_merge.png")
	loaded, err := renderhless.LoadPNG(baselinePath)
	if err != nil {
		t.Skipf("baseline not found (run UPDATE_BASELINE=1 to generate): %v", err)
	}

	if !renderhless.Equal(buf, loaded) {
		digestCurrent := renderhless.Digest(buf)
		digestBaseline := renderhless.Digest(loaded)
		t.Errorf("golden mismatch: current=%s baseline=%s", digestCurrent[0:16], digestBaseline[0:16])
	}
}

// Avoid redefinition with meld_render_test.go — all helpers are defined there.
