package app

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"

	automation "toolkit/automation/v2"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/testkit"
	"toolkit/ui"
)

func pkgDir() string {
	_, f, _, _ := runtime.Caller(0)
	return filepath.Dir(f)
}

func goldenPath(name string) string {
	return filepath.Join(pkgDir(), "testdata", "golden", name+".png")
}

func TestIntegration_DiffViewSnapshot(t *testing.T) {
	m, err := New(Config{LeftPath: "testdata/file_a.txt", RightPath: "testdata/file_b.txt"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	assertDifftoolGoldenV2(t, m, "difftool_diffview")
}

func TestIntegration_PickerViewSnapshot(t *testing.T) {
	m, err := New(Config{RootPath: "testdata"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	assertDifftoolGoldenV2(t, m, "difftool_picker")
}

// TestCtrlZAfterArrowClickIntegration verifies that clicking a gutter arrow
// (which triggers a merge) preserves keyboard focus so that Ctrl+Z can undo
// the merge. This mirrors the real frame-loop event path end-to-end.
func TestCtrlZAfterArrowClickIntegration(t *testing.T) {
	m, err := New(Config{LeftPath: "testdata/file_a.txt", RightPath: "testdata/file_b.txt"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	vp := flex.Rect{Width: 1280, Height: 720}

	// --- Frame 1: render, layout, build hits, register auto-focus, update tree ---
	node := m.Render(vp)
	tree, _ := ui.Convert(node, context.Background(), nil, nil)
	_, regions := layout.LayoutNode(&tree.Root, vp)

	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: r.InstanceKey, Region: r}
	}

	pipeline := core.NewEventPipeline()
	pipeline.SetHandlerMap(tree.HandlerMap)

	// Mimic registerAutoFocusTargets from run.go.
	for _, h := range hits {
		if h.Target != "" && h.Region.AutoFocus {
			pipeline.SetAutoFocusTarget(h.Target, true)
		}
	}
	pipeline.UpdateTree(hits)

	fm := pipeline.FocusManager()
	if fm.Focused() != render.InstanceKey(diffPaneLeftKey) {
		t.Fatalf("expected left pane focused after UpdateTree, got %v", fm.Focused())
	}

	// --- Find a gutter arrow region ---
	var arrowRegion *layout.HitRegion
	for i := range regions {
		if regions[i].Action != "" && regions[i].Rect.Width > 0 && regions[i].Rect.Height > 0 &&
			regions[i].Rect.X > 500 && regions[i].Rect.X < 780 && regions[i].Rect.Height < 30 {
			arrowRegion = &regions[i]
			break
		}
	}
	if arrowRegion == nil {
		t.Fatal("no gutter arrow hit region found")
	}

	// Record pre-merge state.
	res := m.Result()
	preLineCount := len(res.Lines)
	hadModified := false
	for _, l := range res.Lines {
		if l.Op == DiffModified && l.LeftText == "line 2" {
			hadModified = true
			break
		}
	}
	if !hadModified {
		t.Fatal("test data missing expected modified line")
	}

	// --- Frame 2: click gutter arrow to merge ---
	pipeline.Process([]core.Event{{
		Type: core.EventClick,
		Data: core.PointerEventData{
			X:      arrowRegion.Rect.X + arrowRegion.Rect.Width/2,
			Y:      arrowRegion.Rect.Y + arrowRegion.Rect.Height/2,
			Button: 1,
			Source: "test",
		},
	}}, render.InstanceKey("meld"))

	// After clicking arrow: pane focus MUST be preserved for keyboard shortcuts to work.
	if fm.Focused() != render.InstanceKey(diffPaneLeftKey) {
		t.Fatalf("focus lost after arrow click: got %v, want left pane", fm.Focused())
	}

	// Merge should have happened.
	if m.UndoDepth() == 0 {
		t.Fatal("expected undo entry after arrow click merge")
	}
	t.Logf("DIAG after arrow click: focus=left-pane undo_depth=%d", m.UndoDepth())

	// --- Frame 3: Ctrl+Z to undo the arrow-click merge ---
	pipeline.Process([]core.Event{
		{Type: core.EventKeyDown, Data: core.KeyEventData{Key: core.KeyControlLeft}},
		{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "z"}},
	}, render.InstanceKey("meld"))

	if m.UndoDepth() != 0 {
		t.Fatalf("undo did not execute: undo_depth=%d", m.UndoDepth())
	}
	if m.RedoDepth() != 1 {
		t.Fatalf("expected redo depth 1, got %d", m.RedoDepth())
	}

	undoRes := m.Result()
	if len(undoRes.Lines) != preLineCount {
		t.Fatalf("undo did not restore line count: pre=%d post=%d", preLineCount, len(undoRes.Lines))
	}

	modifiedRestored := false
	for _, l := range undoRes.Lines {
		if l.Op == DiffModified && l.LeftText == "line 2" {
			modifiedRestored = true
			break
		}
	}
	if !modifiedRestored {
		t.Fatal("modified line not restored after undo")
	}
	t.Logf("DIAG undo OK: focus=left-pane lines=%d modified_back=%v", len(undoRes.Lines), modifiedRestored)

	// --- Frame 4: Ctrl+Y to redo ---
	pipeline.Process([]core.Event{
		{Type: core.EventKeyDown, Data: core.KeyEventData{Key: core.KeyControlLeft}},
		{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "y"}},
	}, render.InstanceKey("meld"))

	if m.RedoDepth() != 0 {
		t.Fatalf("redo did not execute: redo_depth=%d", m.RedoDepth())
	}

	redoRes := m.Result()
	modifiedPresent := false
	for _, l := range redoRes.Lines {
		if l.Op == DiffModified && l.LeftText == "line 2" {
			modifiedPresent = true
			break
		}
	}
	if modifiedPresent {
		t.Fatal("modified line should be gone after redo")
	}
	t.Logf("DIAG redo OK")
}

// TestCtrlZUndoDirectMerge verifies the simpler path: programmatic merge then
// Ctrl+Z undo via pipeline (no click needed, focus set by auto-focus).
func TestCtrlZUndoDirectMerge(t *testing.T) {
	m, _ := New(Config{LeftPath: "testdata/file_a.txt", RightPath: "testdata/file_b.txt"})
	vp := flex.Rect{Width: 1280, Height: 720}

	node := m.Render(vp)
	tree, _ := ui.Convert(node, context.Background(), nil, nil)
	_, regions := layout.LayoutNode(&tree.Root, vp)

	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: r.InstanceKey, Region: r}
	}

	pipeline := core.NewEventPipeline()
	pipeline.SetHandlerMap(tree.HandlerMap)
	for _, h := range hits {
		if h.Target != "" && h.Region.AutoFocus {
			pipeline.SetAutoFocusTarget(h.Target, true)
		}
	}
	pipeline.UpdateTree(hits)

	if pipeline.FocusManager().Focused() != render.InstanceKey(diffPaneLeftKey) {
		t.Fatal("auto-focus failed")
	}

	// Merge programmatically (simulates programmatic trigger, not click).
	res := m.Result()
	var modIdx int
	for i, l := range res.Lines {
		if l.Op == DiffModified && l.LeftText == "line 2" {
			modIdx = i
			break
		}
	}
	preLineCount := len(res.Lines)
	m.mergeLineLR(modIdx)

	if m.UndoDepth() != 1 {
		t.Fatalf("expected undo depth 1, got %d", m.UndoDepth())
	}

	// Ctrl+Z via pipeline.
	pipeline.Process([]core.Event{
		{Type: core.EventKeyDown, Data: core.KeyEventData{Key: core.KeyControlLeft}},
		{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "z"}},
	}, render.InstanceKey("meld"))

	if m.UndoDepth() != 0 {
		t.Fatal("undo did not execute")
	}
	if len(m.Result().Lines) != preLineCount {
		t.Fatal("line count not restored")
	}
}

// TestCtrlZWithoutFocusIsDropped verifies that without focus, Ctrl+Z is dropped.
func TestCtrlZWithoutFocusIsDropped(t *testing.T) {
	t.Skip("HandleEvent dispatch removed — needs HandlerMap-based rewrite")
	m, _ := New(Config{LeftPath: "testdata/file_a.txt", RightPath: "testdata/file_b.txt"})
	vp := flex.Rect{Width: 1280, Height: 720}

	node := m.Render(vp)
	tree, _ := ui.Convert(node, context.Background(), nil, nil)
	_, regions := layout.LayoutNode(&tree.Root, vp)

	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: r.InstanceKey, Region: r}
	}

	pipeline := core.NewEventPipeline()
	pipeline.SetHandlerMap(tree.HandlerMap)
	// Deliberately skip auto-focus registration to simulate unfocused state.
	pipeline.UpdateTree(hits)

	// Merge and try Ctrl+Z.
	res := m.Result()
	var modIdx int
	for i, l := range res.Lines {
		if l.Op == DiffModified && l.LeftText == "line 2" {
			modIdx = i
			break
		}
	}
	m.mergeLineLR(modIdx)

	if m.UndoDepth() != 1 {
		t.Fatal("expected undo entry")
	}

	// Ctrl+Z via pipeline with no focus — should be dropped.
	pipeline.Process([]core.Event{
		{Type: core.EventKeyDown, Data: core.KeyEventData{Key: core.KeyControlLeft}},
		{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "z"}},
	}, render.InstanceKey("meld"))

	// Undo should NOT have executed (event dropped due to no focus).
	if m.UndoDepth() != 1 {
		t.Fatalf("undo incorrectly executed without focus: undo_depth=%d", m.UndoDepth())
	}
}

// TestCtrlZAfterPlatformFocusCycle verifies that Ctrl+Z still works after
// the platform window loses and regains focus (X11 FocusOut/FocusIn cycle).
func TestCtrlZAfterPlatformFocusCycle(t *testing.T) {
	t.Skip("HandleEvent dispatch removed — needs HandlerMap-based rewrite")
	m, _ := New(Config{LeftPath: "testdata/file_a.txt", RightPath: "testdata/file_b.txt"})
	vp := flex.Rect{Width: 1280, Height: 720}

	node := m.Render(vp)
	tree, _ := ui.Convert(node, context.Background(), nil, nil)
	_, regions := layout.LayoutNode(&tree.Root, vp)

	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: r.InstanceKey, Region: r}
	}

	pipeline := core.NewEventPipeline()
	pipeline.SetHandlerMap(tree.HandlerMap)
	for _, h := range hits {
		if h.Target != "" && h.Region.AutoFocus {
			pipeline.SetAutoFocusTarget(h.Target, true)
		}
	}
	pipeline.UpdateTree(hits)

	fm := pipeline.FocusManager()
	if fm.Focused() != render.InstanceKey(diffPaneLeftKey) {
		t.Fatal("auto-focus failed")
	}

	// Merge.
	res := m.Result()
	var modIdx int
	for i, l := range res.Lines {
		if l.Op == DiffModified && l.LeftText == "line 2" {
			modIdx = i
			break
		}
	}
	preLineCount := len(res.Lines)
	m.mergeLineLR(modIdx)

	// Simulate platform focus cycle: window loses focus, then regains.
	pipeline.Process([]core.Event{
		{Type: core.EventBlur},  // X11 FocusOut → PlatformBlur → save+blur
		{Type: core.EventFocus}, // X11 FocusIn  → PlatformFocus → restore
	}, render.InstanceKey("meld"))

	if fm.Focused() != render.InstanceKey(diffPaneLeftKey) {
		t.Fatalf("focus not restored after platform focus cycle: got %v", fm.Focused())
	}
	t.Log("DIAG focus restored after platform blur/focus")

	// Ctrl+Z should work after platform focus cycle.
	pipeline.Process([]core.Event{
		{Type: core.EventKeyDown, Data: core.KeyEventData{Key: core.KeyControlLeft}},
		{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "z"}},
	}, render.InstanceKey("meld"))

	if m.UndoDepth() != 0 {
		t.Fatalf("undo not executed after platform focus cycle: undo_depth=%d", m.UndoDepth())
	}
	if len(m.Result().Lines) != preLineCount {
		t.Fatal("line count not restored after undo")
	}
	t.Log("DIAG Ctrl+Z works after platform focus cycle")
}

func startDifftoolAutomationV2(t *testing.T, app core.AppDefinition) *automation.Session {
	t.Helper()

	s, err := automation.Start(automation.StartConfig{
		Mode:   automation.BackendHeadless,
		Width:  1280,
		Height: 720,
		AppFactory: func(string) (core.AppDefinition, error) {
			return app, nil
		},
	})
	if err != nil {
		t.Fatalf("automation/v2 Start: %v", err)
	}
	return s
}

func assertDifftoolGoldenV2(t *testing.T, app core.AppDefinition, golden string) {
	t.Helper()

	s := startDifftoolAutomationV2(t, app)
	defer func() {
		if result := s.Finish(); !result.Passed {
			t.Fatalf("automation/v2 Finish: %s", result.Error)
		}
	}()

	snap := s.Snapshot()
	if err := testkit.AssertPNGGolden(snap.Pixels, snap.Width, snap.Height, goldenPath(golden)); err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}
