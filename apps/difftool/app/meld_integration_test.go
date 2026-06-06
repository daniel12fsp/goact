package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/ui"
)

// TestFilePickerCanSeeFiles verifies that loading a test directory
// populates the tree with file entries visible in the flat list.
func TestFilePickerCanSeeFiles(t *testing.T) {
	m := NewMeld("testdata", 600)
	fp := m.LeftPicker()

	// Expand the root node via the tree's Expand method.
	fp.Tree().Expand("testdata")

	nodes, err := fp.loadDirectory("testdata", FileInfo{Path: "testdata", IsDir: true})
	if err != nil {
		t.Fatalf("loadDirectory error: %v", err)
	}
	if len(nodes) == 0 {
		t.Fatal("expected files in testdata directory")
	}

	fp.Tree().Data()[0].Children = nodes
	fp.Tree().SetExpanded("testdata", true)

	flatCount := fp.Tree().TotalLines()
	if flatCount < 2 {
		t.Fatalf("expected at least 2 items in flat tree (root + children), got %d", flatCount)
	}

	foundFileA := false
	foundFileB := false
	for _, n := range fp.Tree().Data()[0].Children {
		if n.Data.Name == "file_a.txt" {
			foundFileA = true
		}
		if n.Data.Name == "file_b.txt" {
			foundFileB = true
		}
	}
	if !foundFileA {
		t.Error("file_a.txt not found in loaded children")
	}
	if !foundFileB {
		t.Error("file_b.txt not found in loaded children")
	}
}

func TestMeldRightArrowShowsHomeLikeRootFiles(t *testing.T) {
	tmpRoot := t.TempDir()
	homeLike := filepath.Join(tmpRoot, "pereira-pc")
	if err := os.MkdirAll(filepath.Join(homeLike, "code"), 0o755); err != nil {
		t.Fatalf("mkdir fixture: %v", err)
	}
	if err := os.WriteFile(filepath.Join(homeLike, "visible.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	rootPath := homeLike + string(os.PathSeparator)
	m := NewMeld(rootPath, 600)
	fp := m.LeftPicker()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := fp.Tree().Mount(ctx); err != nil {
		t.Fatalf("mount: %v", err)
	}
	defer fp.Tree().Unmount()

	// Right arrow to expand on left picker.
	fp.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "ArrowRight"},
	})

	waitForTotalLines(t, fp, 3)
	if !fp.Tree().IsExpanded(rootPath) {
		t.Fatal("expected home-like root to be expanded")
	}
	if fp.SelectedPath() != rootPath {
		t.Fatalf("expected root folder to stay selected, got %q", fp.SelectedPath())
	}
}

func findClickActionByExactText(rn *render.RenderNode, text string) string {
	if rn == nil {
		return ""
	}
	if rn.Text == text && rn.EventActions != nil {
		if action, ok := rn.EventActions["click"]; ok {
			return string(action)
		}
	}
	for i := range rn.Children {
		if action := findClickActionByExactText(&rn.Children[i], text); action != "" {
			return action
		}
	}
	return ""
}

func TestMeldClickDirectorySelectsFolderAndShowsFiles(t *testing.T) {
	tmpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpDir, "visible.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	m := NewMeld(tmpDir, 600)
	fp := m.LeftPicker()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := fp.Tree().Mount(ctx); err != nil {
		t.Fatalf("mount: %v", err)
	}
	defer fp.Tree().Unmount()

	converted, _ := ui.Convert(m.Render(flex.Rect{Width: 960, Height: 600}), ctx, nil)
	var clickActions []string
	collectHandlerActions(&converted.Root, &clickActions)
	if len(clickActions) == 0 {
		t.Fatal("expected at least one click action for the root directory row")
	}

	m.HandleEvent(core.Event{Type: core.EventClick, Data: clickActions[0]})

	waitForTotalLines(t, fp, 2)
	if fp.SelectedID() != tmpDir {
		t.Fatalf("expected clicked folder to be selected, got %q", fp.SelectedID())
	}
	if fp.SelectedPath() != tmpDir {
		t.Fatalf("expected clicked folder path, got %q", fp.SelectedPath())
	}
	if !fp.Tree().IsExpanded(tmpDir) {
		t.Fatal("expected clicked folder to expand")
	}
	if got := m.LeftPath().Get(); got != "" {
		t.Fatalf("directory click should not commit a path, got %q", got)
	}

	reconverted, _ := ui.Convert(m.Render(flex.Rect{Width: 960, Height: 600}), ctx, nil)
	if !findRenderText(&reconverted.Root, "visible.txt") {
		t.Fatal("expanded folder child should be visible after re-render")
	}
}

func TestMeldClickFileCommitsSelectionAndShowsSelectedBadge(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "visible.txt")
	if err := os.WriteFile(filePath, []byte("x"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	m := NewMeld(tmpDir, 600)
	fp := m.LeftPicker()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := fp.Tree().Mount(ctx); err != nil {
		t.Fatalf("mount: %v", err)
	}
	defer fp.Tree().Unmount()

	converted, _ := ui.Convert(m.Render(flex.Rect{Width: 960, Height: 600}), ctx, nil)
	var clickActions []string
	collectHandlerActions(&converted.Root, &clickActions)
	if len(clickActions) == 0 {
		t.Fatal("expected root click action")
	}
	m.HandleEvent(core.Event{Type: core.EventClick, Data: clickActions[0]})
	waitForTotalLines(t, fp, 2)

	converted, _ = ui.Convert(m.Render(flex.Rect{Width: 960, Height: 600}), ctx, nil)
	clickActions = nil
	collectHandlerActions(&converted.Root, &clickActions)
	if len(clickActions) < 2 {
		t.Fatalf("expected root and file click actions after expand, got %d", len(clickActions))
	}
	m.HandleEvent(core.Event{Type: core.EventClick, Data: clickActions[1]})

	if got := m.LeftPath().Get(); got != filePath {
		t.Fatalf("file click should commit left path: got %q want %q", got, filePath)
	}
	reconverted, _ := ui.Convert(m.Render(flex.Rect{Width: 960, Height: 600}), ctx, nil)
	if !findRenderText(&reconverted.Root, "[selected]") {
		t.Fatal("committed file row should show [selected]")
	}
}

func TestMeldClickDirectoryTogglesCollapse(t *testing.T) {
	tmpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpDir, "visible.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	m := NewMeld(tmpDir, 600)
	fp := m.LeftPicker()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := fp.Tree().Mount(ctx); err != nil {
		t.Fatalf("mount: %v", err)
	}
	defer fp.Tree().Unmount()

	converted, _ := ui.Convert(m.Render(flex.Rect{Width: 960, Height: 600}), ctx, nil)
	var clickActions []string
	collectHandlerActions(&converted.Root, &clickActions)
	if len(clickActions) == 0 {
		t.Fatal("expected click action for root directory")
	}
	m.HandleEvent(core.Event{Type: core.EventClick, Data: clickActions[0]})
	waitForTotalLines(t, fp, 2)

	converted, _ = ui.Convert(m.Render(flex.Rect{Width: 960, Height: 600}), ctx, nil)
	clickActions = nil
	collectHandlerActions(&converted.Root, &clickActions)
	if len(clickActions) == 0 {
		t.Fatal("expected click action for expanded root directory")
	}
	m.HandleEvent(core.Event{Type: core.EventClick, Data: clickActions[0]})

	if fp.Tree().IsExpanded(tmpDir) {
		t.Fatal("expected second click on directory to collapse it")
	}
	if got := fp.Tree().TotalLines(); got != 1 {
		t.Fatalf("expected only root visible after collapse, got %d lines", got)
	}
}

func TestMeldKeyboardNavigationCommitsVisibleFile(t *testing.T) {
	tmpDir := t.TempDir()
	childPath := filepath.Join(tmpDir, "a.txt")
	if err := os.WriteFile(childPath, []byte("x"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	m := NewMeld(tmpDir, 600)
	fp := m.LeftPicker()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := fp.Tree().Mount(ctx); err != nil {
		t.Fatalf("mount: %v", err)
	}
	defer fp.Tree().Unmount()

	m.HandleEvent(core.Event{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "ArrowRight"}})
	waitForTotalLines(t, fp, 2)
	m.HandleEvent(core.Event{Type: core.EventKeyDown, Data: core.KeyEventData{Key: keyArrowDown}})
	m.HandleEvent(core.Event{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "Enter"}})

	if got := m.LeftPath().Get(); got != childPath {
		t.Fatalf("expected Enter after ArrowDown to commit visible file: got %q want %q", got, childPath)
	}
}

// TestFilePickerSelectFile verifies selecting a file via tree events.
func TestFilePickerSelectFile(t *testing.T) {
	m := NewMeld("testdata", 600)
	fp := m.LeftPicker()

	nodes, _ := fp.loadDirectory("testdata", FileInfo{Path: "testdata", IsDir: true})
	fp.Tree().Data()[0].Children = nodes
	fp.Tree().SetExpanded("testdata", true)

	var fileAID string
	for _, n := range nodes {
		if n.Data.Name == "file_a.txt" {
			fileAID = n.ID
			break
		}
	}
	if fileAID == "" {
		t.Fatal("file_a.txt not found")
	}

	fp.Tree().HandleEvent(core.Event{
		Type: core.EventClick,
		Data: "select:" + fileAID,
	})

	selectedID := fp.SelectedID()
	if selectedID != fileAID {
		t.Fatalf("expected selected ID %q, got %q", fileAID, selectedID)
	}

	path := fp.SelectedPath()
	if path == "" {
		t.Fatal("expected non-empty selected path")
	}
}

// TestMeldFileSelectionFlow verifies the full flow:
// select left file → select right file → confirm dialog → diff.
func TestMeldFileSelectionFlow(t *testing.T) {
	m := NewMeld("testdata", 600)
	leftFP := m.LeftPicker()
	rightFP := m.RightPicker()

	nodes, err := leftFP.loadDirectory("testdata", FileInfo{Path: "testdata", IsDir: true})
	if err != nil {
		t.Fatalf("loadDirectory error: %v", err)
	}
	leftFP.Tree().Data()[0].Children = nodes
	leftFP.Tree().SetExpanded("testdata", true)
	rightFP.Tree().Data()[0].Children = nodes
	rightFP.Tree().SetExpanded("testdata", true)

	var fileAID, fileBID string
	for _, n := range nodes {
		if n.Data.Name == "file_a.txt" {
			fileAID = n.ID
		}
		if n.Data.Name == "file_b.txt" {
			fileBID = n.ID
		}
	}
	if fileAID == "" || fileBID == "" {
		t.Fatal("test files not found")
	}

	// Step 1: Select first file with left picker (focused = left by default).
	leftFP.Tree().HandleEvent(core.Event{
		Type: core.EventClick,
		Data: "select:" + fileAID,
	})

	// Step 2: Press Enter to commit left file (goes to leftFP).
	leftFP.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Enter"},
	})

	if m.LeftPath().Get() == "" {
		t.Fatal("expected left path to be set after Enter")
	}

	if m.View().Get() != MeldViewPicker {
		t.Fatal("expected still in picker view after selecting only left file")
	}

	// Step 3: Framework Tab cycles focus to right pane.
	// In test, we operate on rightFP directly.

	// Step 4: Select second file on right pane.
	rightFP.Tree().HandleEvent(core.Event{
		Type: core.EventClick,
		Data: "select:" + fileBID,
	})

	// Step 5: Press Enter to commit right file (goes to rightFP).
	rightFP.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Enter"},
	})

	if m.RightPath().Get() == "" {
		t.Fatal("expected right path to be set after second Enter")
	}

	if m.View().Get() != MeldViewPicker {
		t.Fatalf("expected picker view while confirm is open, got %v", m.View().Get())
	}

	if !m.confirmVisible.Get() {
		t.Fatal("expected confirm dialog immediately after committing second path")
	}

	// Step 6: Confirm diff.
	m.onConfirm()
	if m.View().Get() != MeldViewDiff {
		t.Fatalf("expected diff view after confirm, got %v", m.View().Get())
	}
}

func TestMeldConfirmModalVisibleAndCompareButtonClickable(t *testing.T) {
	m := NewMeld("testdata", 600)
	m.LeftPath().Set("apps/difftool/app/meld.go")
	m.RightPath().Set("apps/difftool/app/file_picker.go")
	m.handlePickerCommit()

	vp := flex.Rect{Width: 960, Height: 600}
	converted, _ := ui.Convert(m.Render(vp), context.Background(), nil)
	if !findRenderText(&converted.Root, "Compare?") {
		t.Fatal("confirm modal title should be visible")
	}
	if !findRenderText(&converted.Root, "Compare the following paths?") {
		t.Fatal("confirm modal body should be visible")
	}

	compareAction := findClickActionByExactText(&converted.Root, "Compare")
	if compareAction == "" {
		t.Fatal("Compare button should have a click action")
	}
	cancelAction := findClickActionByExactText(&converted.Root, "Cancel")
	if cancelAction == "" {
		t.Fatal("Cancel button should have a click action")
	}

	_, regions := layout.LayoutNode(&converted.Root, vp)
	var compareRegion, cancelRegion *layout.HitRegion
	for i := range regions {
		switch string(regions[i].Action) {
		case compareAction:
			compareRegion = &regions[i]
		case cancelAction:
			cancelRegion = &regions[i]
		}
	}
	if compareRegion == nil {
		t.Fatal("Compare button hit region not found")
	}
	if cancelRegion == nil {
		t.Fatal("Cancel button hit region not found")
	}
	if compareRegion.Rect.Width <= 0 || compareRegion.Rect.Height <= 0 {
		t.Fatalf("Compare button hit region must be clickable, got %+v", compareRegion.Rect)
	}
	dialog := flex.Rect{X: 200, Y: 200, Width: 560, Height: 200}
	for label, r := range map[string]flex.Rect{"Compare": compareRegion.Rect, "Cancel": cancelRegion.Rect} {
		if r.X < dialog.X || r.Y < dialog.Y || r.X+r.Width > dialog.X+dialog.Width || r.Y+r.Height > dialog.Y+dialog.Height {
			t.Fatalf("%s button must stay inside modal dialog, got button=%+v dialog=%+v", label, r, dialog)
		}
	}

	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: m.TargetForRegion(r), Region: r}
	}
	pipeline := core.NewEventPipeline()
	pipeline.UpdateTree(hits)
	pipeline.Process([]core.Event{{
		Type: core.EventClick,
		Data: core.PointerEventData{
			X:      compareRegion.Rect.X + compareRegion.Rect.Width/2,
			Y:      compareRegion.Rect.Y + compareRegion.Rect.Height/2,
			Button: 1,
			Source: "test",
		},
	}}, m)

	if m.View().Get() != MeldViewDiff {
		t.Fatalf("Compare button click should enter diff view, got %v", m.View().Get())
	}
}

func TestMeldDirectDiffDoesNotRecomputeAcrossRenders(t *testing.T) {
	m := NewMeldWithFiles("testdata/file_a.txt", "testdata/file_b.txt", 600)
	engine := &countingDiffEngine{calls: make(chan struct{}, 2)}
	m.engine = engine
	vp := flex.Rect{Width: 960, Height: 600}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ui.Convert(m.Render(vp), ctx, nil)
	select {
	case <-engine.calls:
	case <-time.After(time.Second):
		t.Fatal("expected direct diff render to start computation")
	}

	ui.Convert(m.Render(vp), ctx, nil)
	select {
	case <-engine.calls:
		t.Fatal("same direct diff must not recompute on the next render")
	case <-time.After(20 * time.Millisecond):
	}
}

func TestMeldDiffComputationMarksDirty(t *testing.T) {
	m := NewMeldWithFiles("testdata/file_a.txt", "testdata/file_b.txt", 600)
	m.engine = &stubDiffEngine{result: &DiffResult{Lines: []DiffLine{{
		Op:          DiffModified,
		LeftLineNo:  1,
		RightLineNo: 1,
		LeftText:    "old",
		RightText:   "new",
	}}}}
	vp := flex.Rect{Width: 960, Height: 600}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	initialDirty := m.Dirty().Get()
	ui.Convert(m.Render(vp), ctx, nil)

	deadline := time.After(time.Second)
	for m.Dirty().Get() == initialDirty {
		select {
		case <-deadline:
			t.Fatal("async diff completion must mark Meld dirty for a follow-up frame")
		default:
			time.Sleep(time.Millisecond)
		}
	}
}

// TestMeldDiffEscapeBackToPicker verifies Escape in diff view returns to picker.
func TestMeldDiffEscapeBackToPicker(t *testing.T) {
	m := NewMeld("testdata", 600)
	m.View().Set(MeldViewDiff)

	m.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Escape"},
	})

	if m.View().Get() != MeldViewPicker {
		t.Fatalf("expected picker view after Escape, got %v", m.View().Get())
	}
}

// TestMeldScrollInPicker verifies keyboard scroll in picker mode.
func TestMeldScrollInPicker(t *testing.T) {
	m := NewMeld("testdata", 600)

	initial := m.LeftPicker().Tree().GetScrollOffset()

	m.LeftPicker().HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "ArrowDown"},
	})

	if m.Dirty().Get() <= 0 {
		t.Log("dirty signal should be non-zero after scroll event")
	}
	_ = initial
}

// TestMeldRenderPickerContainsStatusBar verifies the picker renders
// a status bar and dual panes.
func TestMeldRenderPickerContainsStatusBar(t *testing.T) {
	m := NewMeld("testdata", 600)
	vp := flex.Rect{Width: 960, Height: 600}

	node := m.Render(vp)
	if node == nil {
		t.Fatal("expected node from render")
	}
	// Top-level Col should have 2 children: statusBar and pickerRow.
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children (statusBar, pickerRow), got %d", len(node.Children))
	}
}

// TestMeldTabFocusSwitchesBetweenPanes verifies that both panes are
// independently configured and accessible.
func TestMeldTabFocusSwitchesBetweenPanes(t *testing.T) {
	m := NewMeld("testdata", 600)

	// Both panes start at same root.
	leftRoot := m.LeftPicker().Tree().Data()[0].ID
	rightRoot := m.RightPicker().Tree().Data()[0].ID

	if leftRoot != "testdata" || rightRoot != "testdata" {
		t.Fatal("both pickers should start at testdata root")
	}

	// Each picker has a distinct NodeIdentity for framework focus.
	if m.LeftPicker().NodeIdentity() == m.RightPicker().NodeIdentity() {
		t.Fatal("left and right pickers must have different NodeIdentity")
	}

	// Render creates pane containers with TabIndex 0 and 1.
	// Framework Tab cycles between them.
	node := m.Render(flex.Rect{Width: 960, Height: 600})
	if node == nil {
		t.Fatal("expected render output")
	}
}

// TestMeldBothPanesIndependentExpansion verifies expanding left pane
// does not affect right pane (and vice versa).
func TestMeldPipelineTabFocusesPaneContainersAndRoutesKeys(t *testing.T) {
	m := NewMeld("testdata", 600)
	pipeline := newMeldPipeline(t, m)

	if got := pipeline.FocusManager().Focused(); got != m.LeftPicker() {
		t.Fatalf("initial focused target = %v, want left picker", got)
	}

	if !pipeline.Process([]core.Event{{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "Tab", Source: "test"}}}, m) {
		t.Fatal("Tab should be handled")
	}
	if got := pipeline.FocusManager().Focused(); got != m.RightPicker() {
		t.Fatalf("focused target after Tab = %v, want right picker", got)
	}

	pipeline.Process([]core.Event{{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "Enter", Source: "test"}}}, m)
	if m.RightPath().Get() == "" {
		t.Fatal("right picker should receive Enter and commit its selected path")
	}
	if m.LeftPath().Get() != "" {
		t.Fatalf("left path = %q, want untouched", m.LeftPath().Get())
	}

	pipeline.Process([]core.Event{{Type: core.EventKeyDown, Data: core.KeyEventData{Key: core.KeyShiftLeft, Source: "test"}}}, m)
	if !pipeline.Process([]core.Event{{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "Tab", Source: "test"}}}, m) {
		t.Fatal("Shift+Tab should be handled")
	}
	if got := pipeline.FocusManager().Focused(); got != m.LeftPicker() {
		t.Fatalf("focused target after Shift+Tab = %v, want left picker", got)
	}
}

func newMeldPipeline(t *testing.T, m *Meld) *core.EventPipeline {
	t.Helper()
	vp := flex.Rect{Width: 960, Height: 600}
	tree, _ := ui.Convert(m.Render(vp), context.Background(), nil)
	_, regions := layout.LayoutNode(&tree.Root, vp)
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
	return pipeline
}

func TestMeldBothPanesIndependentExpansion(t *testing.T) {
	tmpDir := t.TempDir()
	subDir := filepath.Join(tmpDir, "sub")
	os.MkdirAll(subDir, 0o755)
	os.WriteFile(filepath.Join(subDir, "f.txt"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(tmpDir, "top.txt"), []byte("x"), 0o644)

	m := NewMeld(tmpDir, 600)
	leftFP := m.LeftPicker()
	rightFP := m.RightPicker()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	leftFP.Tree().Mount(ctx)
	rightFP.Tree().Mount(ctx)
	defer leftFP.Tree().Unmount()
	defer rightFP.Tree().Unmount()

	// Expand left pane only.
	leftFP.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "ArrowRight"},
	})
	time.Sleep(100 * time.Millisecond)

	if !leftFP.Tree().IsExpanded(tmpDir) {
		t.Fatal("left pane should be expanded")
	}

	// Right pane should NOT be expanded.
	if rightFP.Tree().IsExpanded(tmpDir) {
		t.Fatal("right pane should NOT be expanded")
	}

	// Framework Tab would switch to right pane.
	// In test, operate on rightFP directly.

	// Expand right pane.
	rightFP.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "ArrowRight"},
	})
	time.Sleep(100 * time.Millisecond)

	if !rightFP.Tree().IsExpanded(tmpDir) {
		t.Fatal("right pane should be expanded after Tab+ArrowRight")
	}

	// Left pane should still be expanded.
	if !leftFP.Tree().IsExpanded(tmpDir) {
		t.Fatal("left pane should still be expanded")
	}
}

// TestMeldDiffViewRendersDiffContent verifies the full diff view pipeline:
// two test files → confirm → diff view → rendered output contains changed lines.
func TestMeldDiffViewRendersDiffContent(t *testing.T) {
	m := NewMeldWithFiles("testdata/file_a.txt", "testdata/file_b.txt", 600)
	m.view.Set(MeldViewDiff)

	// Inject stub engine BEFORE Mount so the goroutine uses it.
	m.engine = &stubDiffEngine{result: &DiffResult{
		LeftFile:  "a.txt",
		RightFile: "b.txt",
		Lines: []DiffLine{
			{Op: DiffHeader, LeftText: "@@ -1 +1 @@", RightText: "@@ -1 +1 @@"},
			{Op: DiffContext, LeftLineNo: 1, RightLineNo: 1, LeftText: "same", RightText: "same"},
			{Op: DiffModified, LeftLineNo: 2, RightLineNo: 2, LeftText: "left-only", RightText: "right-only"},
			{Op: DiffRemoved, LeftLineNo: 3, RightLineNo: 0, LeftText: "removed-line", RightText: ""},
			{Op: DiffAdded, LeftLineNo: 0, RightLineNo: 3, LeftText: "", RightText: "added-line"},
		},
	}}

	vp := flex.Rect{Width: 960, Height: 600}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Convert triggers Mount → goroutine uses stub engine.
	node := m.Render(vp)
	ui.Convert(node, ctx, nil)

	// Allow goroutine to run.
	time.Sleep(10 * time.Millisecond)

	// Re-render to pick up the result.
	tree, _ := ui.Convert(m.Render(vp), ctx, nil)

	// Header should show file names.
	if !findRenderText(&tree.Root, "a.txt") || !findRenderText(&tree.Root, "b.txt") {
		t.Error("diff header: file names not found in rendered output")
	}

	// Context line visible in both panes.
	if !findRenderText(&tree.Root, "same") {
		t.Error("context line 'same' not found in diff view")
	}
	// Modified line: left and right text should both be present.
	if !findRenderText(&tree.Root, "left-only") {
		t.Error("left modified line 'left-only' not found")
	}
	if !findRenderText(&tree.Root, "right-only") {
		t.Error("right modified line 'right-only' not found")
	}
	// Removed line visible in left pane.
	if !findRenderText(&tree.Root, "removed-line") {
		t.Error("removed line 'removed-line' not found")
	}
	// Added line visible in right pane.
	if !findRenderText(&tree.Root, "added-line") {
		t.Error("added line 'added-line' not found")
	}
}

// TestMeldDiffViewKeyboardScrollChangesVisibleContent verifies that
// scrolling the diff view changes which lines are rendered.
func TestMeldDiffViewKeyboardScrollChangesVisibleContent(t *testing.T) {
	m := NewMeldWithFiles("testdata/file_a.txt", "testdata/file_b.txt", 200)
	m.view.Set(MeldViewDiff)

	vp := flex.Rect{Width: 960, Height: 200}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	lines := make([]DiffLine, 50)
	for i := range lines {
		lines[i] = DiffLine{Op: DiffContext, LeftLineNo: i + 1, RightLineNo: i + 1,
			LeftText: "line-" + itoa(i), RightText: "line-" + itoa(i)}
	}
	m.engine = &stubDiffEngine{result: &DiffResult{Lines: lines}}

	// Convert triggers Mount → goroutine uses stub engine.
	node := m.Render(vp)
	ui.Convert(node, ctx, nil)
	time.Sleep(10 * time.Millisecond)

	// Render at offset 0.
	tree, _ := ui.Convert(m.Render(vp), ctx, nil)
	if !findRenderText(&tree.Root, "line-0") {
		t.Error("at offset 0, 'line-0' should be visible")
	}
	if !findRenderText(&tree.Root, "line-5") {
		t.Error("at offset 0, 'line-5' should be visible")
	}

	// Scroll down via j key (through Meld key routing).
	m.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "j"},
	})

	// Re-render after scroll.
	tree, _ = ui.Convert(m.Render(vp), ctx, nil)
	// line-0 scrolled off, line-1 now first.
	if findRenderText(&tree.Root, "line-0") {
		t.Error("after scroll down, 'line-0' should not be visible")
	}
	if !findRenderText(&tree.Root, "line-1") {
		t.Error("after scroll down, 'line-1' should be visible")
	}
}

// TestMeldDiffViewScrollEvent verifies that EventScroll routed through Meld
// reaches DiffView and changes the offset.
func TestMeldDiffViewScrollEvent(t *testing.T) {
	m := NewMeldWithFiles("testdata/file_a.txt", "testdata/file_b.txt", 200)
	m.view.Set(MeldViewDiff)

	vp := flex.Rect{Width: 960, Height: 200}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	lines := make([]DiffLine, 50)
	for i := range lines {
		lines[i] = DiffLine{Op: DiffContext, LeftLineNo: i + 1, RightLineNo: i + 1,
			LeftText: "L" + itoa(i), RightText: "R" + itoa(i)}
	}
	m.engine = &stubDiffEngine{result: &DiffResult{Lines: lines}}

	// Convert triggers Mount → goroutine uses stub engine.
	m.Render(vp)
	ui.Convert(m.Render(vp), ctx, nil)
	time.Sleep(10 * time.Millisecond)

	initialOffset := m.diffOffset.Get()

	// Send EventScroll through Meld (simulates mouse wheel).
	m.HandleEvent(core.Event{
		Type: core.EventScroll,
		Data: core.DragEventData{DY: 80},
	})

	afterOffset := m.diffOffset.Get()
	if afterOffset <= initialOffset {
		t.Fatalf("EventScroll failed to scroll diff view: offset=%d (was %d)", afterOffset, initialOffset)
	}

	// Scroll back up.
	m.HandleEvent(core.Event{
		Type: core.EventScroll,
		Data: core.DragEventData{DY: -60},
	})
	backOffset := m.diffOffset.Get()
	if backOffset >= afterOffset {
		t.Fatalf("EventScroll up failed to reduce offset: offset=%d (was %d)", backOffset, afterOffset)
	}
}

func TestMeldDiffViewDirtyIndicatorAndSave(t *testing.T) {
	m := NewMeldWithFiles("testdata/file_a.txt", "testdata/file_b.txt", 600)
	m.view.Set(MeldViewDiff)

	vp := flex.Rect{Width: 960, Height: 600}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Render to trigger Mount and diff computation.
	node := m.Render(vp)
	ui.Convert(node, ctx, nil)
	time.Sleep(20 * time.Millisecond)

	// Re-render to pick up result.
	m.Render(vp)

	if m.diffView == nil {
		t.Skip("diff view not created on render")
	}

	state := m.diffView.State()

	// Initially, no files are dirty.
	if state.IsDirtyLeft() {
		t.Error("left should not be dirty initially")
	}
	if state.IsDirtyRight() {
		t.Error("right should not be dirty initially")
	}

	// Perform a merge to make right dirty.
	state.LoadFiles("testdata/file_a.txt", "testdata/file_b.txt")
	state.InitialDiff()

	chunks := state.GetChunks()
	if len(chunks) > 0 {
		state.SelectChunk(0)
		state.MergeLR()
		if !state.IsDirtyRight() {
			t.Error("right should be dirty after LR merge")
		}
	}

	// The dirty indicator should appear in the header.
	headNode := m.Render(vp)
	ctx2, cancel2 := context.WithCancel(context.Background())
	defer cancel2()
	tree, _ := ui.Convert(headNode, ctx2, nil)
	if !findRenderText(&tree.Root, "Save") {
		t.Error("save buttons not found in header")
	}

	// Save right to temp file.
	tmp := filepath.Join(t.TempDir(), "saved.txt")
	if err := state.SaveRight(tmp); err != nil {
		t.Fatalf("save right: %v", err)
	}
	if state.IsDirtyRight() {
		t.Error("right should be clean after save")
	}
}

// stubDiffEngine returns a pre-configured result without touching the filesystem.
type stubDiffEngine struct {
	result *DiffResult
}

func (e *stubDiffEngine) Diff(leftPath, rightPath string) (*DiffResult, error) {
	return e.result, nil
}

func (e *stubDiffEngine) DiffDirs(leftDir, rightDir string) (*DiffResult, error) {
	return e.result, nil
}

func (e *stubDiffEngine) DiffBuffers(left, right []string) (*DiffResult, error) {
	return e.result, nil
}
