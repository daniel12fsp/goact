package app

import (
	"context"
	"testing"

	"toolkit/components"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/ui"
)

// pickerTestTree builds a deterministic file tree used to drive picker
// keyboard behavior without relying on async directory loading.
func pickerTestTree() []*components.TreeNode[FileInfo] {
	return []*components.TreeNode[FileInfo]{
		{
			ID:   "testdata",
			Data: FileInfo{Name: "testdata", Path: "testdata", IsDir: true},
			Children: []*components.TreeNode[FileInfo]{
				{ID: "testdata/file_a.txt", Data: FileInfo{Name: "file_a.txt", Path: "testdata/file_a.txt", IsDir: false}, Children: []*components.TreeNode[FileInfo]{}},
				{ID: "testdata/file_b.txt", Data: FileInfo{Name: "file_b.txt", Path: "testdata/file_b.txt", IsDir: false}, Children: []*components.TreeNode[FileInfo]{}},
				{
					ID:   "testdata/sub",
					Data: FileInfo{Name: "sub", Path: "testdata/sub", IsDir: true},
					Children: []*components.TreeNode[FileInfo]{
						{ID: "testdata/sub/nested.txt", Data: FileInfo{Name: "nested.txt", Path: "testdata/sub/nested.txt", IsDir: false}, Children: []*components.TreeNode[FileInfo]{}},
					},
				},
			},
		},
	}
}

// newPickerTestApp creates a picker-view app with a deterministic tree in both
// panes and the left pane active.
func newPickerTestApp(t *testing.T) *App {
	t.Helper()
	m, err := New(Config{RootPath: "testdata"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if m.view.Get() != MeldViewPicker {
		t.Fatalf("expected picker view, got %q", m.view.Get())
	}
	m.leftTreeState.SetData(pickerTestTree())
	m.rightTreeState.SetData(pickerTestTree())
	m.leftTreeState.SetSelected([]string{"testdata"})
	m.rightTreeState.SetSelected([]string{"testdata"})
	m.activeTreeState = m.leftTreeState
	return m
}

func pickerKey(key string) core.Event {
	return core.Event{Type: core.EventKeyDown, Data: core.KeyEventData{Key: key}}
}

// Behavior verification tasks
//
// - [ ] Test: picker shows the empty-selection status hint
//   - Action: render picker
//   - Locator: visible text "Select files or directories to compare"
//   - Expect: status hint is visible before any selection
//   - Level: integration
//
// - [ ] Test: keyboard navigation (ArrowDown/ArrowUp) moves the visible selection
//   - Action: press ArrowDown then ArrowUp
//   - Locator: tree selection id
//   - Expect: selection advances down then returns up
//   - Negative: unrelated selection does not move
//   - Level: integration
//
// - [ ] Test: Tab switches the active picker pane
//   - Action: press Tab
//   - Locator: active tree state
//   - Expect: focus moves from left pane to right pane
//   - Level: integration
//
// - [ ] Test: ArrowRight expands a collapsed directory
//   - Action: press ArrowRight on a collapsed dir
//   - Locator: tree expanded flag
//   - Expect: directory is expanded; pressing again moves to first child
//   - Level: integration
//
// - [ ] Test: ArrowLeft on a file navigates to its parent directory
//   - Action: press ArrowLeft on a file entry
//   - Locator: tree selection id
//   - Expect: selection moves to the parent directory
//   - Level: integration
//
// - [ ] Test: Enter toggles directory expansion
//   - Action: press Enter on a directory
//   - Locator: tree expanded flag
//   - Expect: collapsed dir expands; expanded dir collapses
//   - Level: integration
//
// - [ ] Test: Enter on a file commits it; committing both opens the confirm dialog
//   - Action: press Enter on a file when the other side is already chosen
//   - Locator: confirmVisible signal
//   - Expect: confirm dialog becomes visible only when both sides are committed
//   - Negative: single commit does not open the dialog
//   - Level: integration
//
// - [ ] Test: Escape clears the committed paths and closes nothing else
//   - Action: press Escape
//   - Locator: leftPath/rightPath signals
//   - Expect: both paths reset to empty
//   - Level: integration
//
// - [ ] Test: confirm dialog "Compare" transitions to the diff view
//   - Action: trigger onConfirm
//   - Locator: view signal / diff result
//   - Expect: view becomes MeldViewDiff with a populated result
//   - Level: integration
//
// - [ ] Test: confirm dialog "Cancel" hides the dialog without diffing
//   - Action: trigger onConfirmCancel
//   - Locator: confirmVisible signal
//   - Expect: dialog hidden; view stays picker
//   - Level: integration

func TestPickerRendersEmptyStatusHint(t *testing.T) {
	m, _ := New(Config{RootPath: "testdata"})
	vp := flex.Rect{Width: 1280, Height: 720}
	tree, _ := ui.Convert(m.Render(vp), context.Background(), nil, nil)
	if !findRenderText(&tree.Root, "Select files or directories to compare") {
		t.Fatal("expected empty-selection status hint")
	}
}

func TestPickerDefaultConfigAndNodeIdentity(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.RootPath != "." {
		t.Fatalf("DefaultConfig RootPath = %q, want %q", cfg.RootPath, ".")
	}
	// New with empty config falls back to picker rooted at ".".
	m, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if m.view.Get() != MeldViewPicker {
		t.Fatalf("expected picker view, got %q", m.view.Get())
	}
	if m.NodeIdentity() != "meld" {
		t.Fatalf("NodeIdentity = %q, want %q", m.NodeIdentity(), "meld")
	}
}

func TestNewRejectsSinglePath(t *testing.T) {
	if _, err := New(Config{LeftPath: "testdata/file_a.txt"}); err == nil {
		t.Fatal("expected error when only one path is set")
	}
	if _, err := New(Config{RightPath: "testdata/file_b.txt"}); err == nil {
		t.Fatal("expected error when only one path is set")
	}
}

func TestPickerKeyboardNavDownUp(t *testing.T) {
	m := newPickerTestApp(t)
	m.leftTreeState.SetExpanded("testdata", true)

	m.handlePickerKey(core.KeyEventData{Key: "ArrowDown"})
	if got := m.leftTreeState.SelectedID(); got != "testdata/file_a.txt" {
		t.Fatalf("ArrowDown: selection = %q, want testdata/file_a.txt", got)
	}
	m.handlePickerKey(core.KeyEventData{Key: "ArrowUp"})
	if got := m.leftTreeState.SelectedID(); got != "testdata" {
		t.Fatalf("ArrowUp: selection = %q, want testdata", got)
	}
	// Unrelated key does not move selection.
	m.handlePickerKey(core.KeyEventData{Key: "F1"})
	if got := m.leftTreeState.SelectedID(); got != "testdata" {
		t.Fatalf("F1: selection moved to %q unexpectedly", got)
	}
}

func TestPickerTabSwitchesActivePane(t *testing.T) {
	m := newPickerTestApp(t)
	if m.activeTreeState != m.leftTreeState {
		t.Fatal("expected left pane active initially")
	}
	m.handlePickerKey(core.KeyEventData{Key: "Tab"})
	if m.activeTreeState != m.rightTreeState {
		t.Fatal("Tab should switch focus to the right pane")
	}
	m.handlePickerKey(core.KeyEventData{Key: "Tab"})
	if m.activeTreeState != m.leftTreeState {
		t.Fatal("second Tab should switch focus back to the left pane")
	}
}

func TestPickerArrowRightExpandsDirThenMovesToChild(t *testing.T) {
	m := newPickerTestApp(t)
	m.leftTreeState.SetExpanded("testdata", false)

	m.handlePickerKey(core.KeyEventData{Key: "ArrowRight"})
	if !m.leftTreeState.IsExpanded("testdata") {
		t.Fatal("ArrowRight on collapsed dir should expand it")
	}
	// Already expanded → move to first child.
	m.handlePickerKey(core.KeyEventData{Key: "ArrowRight"})
	if got := m.leftTreeState.SelectedID(); got != "testdata/file_a.txt" {
		t.Fatalf("second ArrowRight: selection = %q, want testdata/file_a.txt", got)
	}
}

func TestPickerArrowLeftCollapsesExpandedDir(t *testing.T) {
	m := newPickerTestApp(t)
	m.leftTreeState.SetExpanded("testdata", true)
	m.leftTreeState.SetSelected([]string{"testdata"})

	m.handlePickerKey(core.KeyEventData{Key: "ArrowLeft"})
	if m.leftTreeState.IsExpanded("testdata") {
		t.Fatal("ArrowLeft on expanded dir should collapse it")
	}
}

func TestPickerArrowLeftOnFileGoesToParent(t *testing.T) {
	m := newPickerTestApp(t)
	m.leftTreeState.SetExpanded("testdata", true)
	m.leftTreeState.SetSelected([]string{"testdata/sub/nested.txt"})

	m.handlePickerKey(core.KeyEventData{Key: "ArrowLeft"})
	if got := m.leftTreeState.SelectedID(); got != "testdata/sub" {
		t.Fatalf("ArrowLeft on file: selection = %q, want parent testdata/sub", got)
	}
}

func TestPickerEnterTogglesDirectory(t *testing.T) {
	m := newPickerTestApp(t)
	m.leftTreeState.SetExpanded("testdata", false)

	m.handlePickerKey(core.KeyEventData{Key: "Enter"})
	if !m.leftTreeState.IsExpanded("testdata") {
		t.Fatal("Enter on collapsed dir should expand it")
	}
	m.handlePickerKey(core.KeyEventData{Key: "Enter"})
	if m.leftTreeState.IsExpanded("testdata") {
		t.Fatal("Enter on expanded dir should collapse it")
	}
}

func TestPickerEnterOnFileCommitsBothOpensConfirm(t *testing.T) {
	m := newPickerTestApp(t)
	m.leftTreeState.SetExpanded("testdata", true)
	m.leftTreeState.SetSelected([]string{"testdata/file_a.txt"})

	// Single commit: confirm dialog must NOT open yet.
	m.handlePickerKey(core.KeyEventData{Key: "Enter"})
	if m.leftPath.Get() != "testdata/file_a.txt" {
		t.Fatalf("leftPath = %q, want testdata/file_a.txt", m.leftPath.Get())
	}
	if m.confirmVisible.Get() {
		t.Fatal("confirm dialog must not open with only one side committed")
	}

	// Commit the right side too: dialog opens.
	m.rightPath.Set("testdata/file_b.txt")
	m.leftTreeState.SetSelected([]string{"testdata/file_b.txt"})
	m.handlePickerKey(core.KeyEventData{Key: "Enter"})
	if m.rightPath.Get() != "testdata/file_b.txt" {
		t.Fatalf("rightPath = %q, want testdata/file_b.txt", m.rightPath.Get())
	}
	if !m.confirmVisible.Get() {
		t.Fatal("confirm dialog should open when both sides are committed")
	}
}

func TestPickerCommitPathToggles(t *testing.T) {
	m := newPickerTestApp(t)
	m.commitPath("L", "testdata/file_a.txt")
	if m.leftPath.Get() != "testdata/file_a.txt" {
		t.Fatalf("commit L: leftPath = %q", m.leftPath.Get())
	}
	// Committing the same path again toggles it off.
	m.commitPath("L", "testdata/file_a.txt")
	if m.leftPath.Get() != "" {
		t.Fatalf("toggle: leftPath = %q, want empty", m.leftPath.Get())
	}
	// Right side is independent.
	m.commitPath("R", "testdata/file_b.txt")
	if m.rightPath.Get() != "testdata/file_b.txt" {
		t.Fatalf("commit R: rightPath = %q", m.rightPath.Get())
	}
}

func TestPickerEscapeClearsPaths(t *testing.T) {
	m := newPickerTestApp(t)
	m.leftPath.Set("a")
	m.rightPath.Set("b")
	m.handlePickerKey(core.KeyEventData{Key: "Escape"})
	if m.leftPath.Get() != "" || m.rightPath.Get() != "" {
		t.Fatalf("Escape: left=%q right=%q, want both empty", m.leftPath.Get(), m.rightPath.Get())
	}
}

func TestPickerKeyEventWrapperIgnoresNonKeyDown(t *testing.T) {
	m := newPickerTestApp(t)
	m.leftPath.Set("a")
	// A click event must be ignored (no panic, no state change).
	m.handlePickerKeyEvent(core.Event{Type: core.EventClick})
	if m.leftPath.Get() != "a" {
		t.Fatal("non-keydown event should not be handled as a key press")
	}
	// A real keydown flows through.
	m.handlePickerKeyEvent(pickerKey("Escape"))
	if m.leftPath.Get() != "" {
		t.Fatal("Escape keydown should clear paths via the event wrapper")
	}
}

func TestPickerConfirmTransitionsToDiffView(t *testing.T) {
	m := newPickerTestApp(t)
	m.leftPath.Set("testdata/file_a.txt")
	m.rightPath.Set("testdata/file_b.txt")
	m.confirmVisible.Set(true)

	m.onConfirm()

	if m.view.Get() != MeldViewDiff {
		t.Fatalf("view = %q, want diff", m.view.Get())
	}
	if m.Result() == nil || len(m.Result().Lines) == 0 {
		t.Fatal("expected populated diff result after confirm")
	}
	if m.diffView == nil {
		t.Fatal("expected diff view component after confirm")
	}

	// Diff view should render without error.
	vp := flex.Rect{Width: 1280, Height: 720}
	tree, _ := ui.Convert(m.Render(vp), context.Background(), nil, nil)
	if !findRenderText(&tree.Root, "Conflict Merge View") {
		t.Fatal("diff view header not rendered after confirm")
	}
}

func TestPickerConfirmCancelKeepsPicker(t *testing.T) {
	m := newPickerTestApp(t)
	m.leftPath.Set("testdata/file_a.txt")
	m.rightPath.Set("testdata/file_b.txt")
	m.confirmVisible.Set(true)

	m.onConfirmCancel()

	if m.confirmVisible.Get() {
		t.Fatal("confirmVisible should be false after cancel")
	}
	if m.view.Get() != MeldViewPicker {
		t.Fatalf("view = %q, want picker after cancel", m.view.Get())
	}
}

func TestPickerTransitionToDiffNoOpWithoutBothPaths(t *testing.T) {
	m := newPickerTestApp(t)
	m.leftPath.Set("testdata/file_a.txt")
	m.rightPath.Set("")
	m.transitionToDiff()
	if m.view.Get() != MeldViewPicker {
		t.Fatal("transitionToDiff should be a no-op when a path is missing")
	}
}

func TestPickerTransitionToDiffErrorStaysPicker(t *testing.T) {
	m := newPickerTestApp(t)
	m.leftPath.Set("testdata/nonexistent.txt")
	m.rightPath.Set("testdata/file_b.txt")
	m.transitionToDiff()
	if m.view.Get() != MeldViewPicker {
		t.Fatal("transitionToDiff should stay in picker when diff fails")
	}
}

func TestPickerConfirmBodyRendersPaths(t *testing.T) {
	m := newPickerTestApp(t)
	node := m.confirmBodyNode("left/x.txt", "right/y.txt")
	if node == nil {
		t.Fatal("expected confirm body node")
	}
}

// Behavior verification task
//
// - [ ] Test: Escape from the diff view returns to the picker
//   - Action: press Escape in the diff view (started from a picker)
//   - Locator: view signal
//   - Expect: view returns to MeldViewPicker
//   - Level: integration
func TestDiffViewEscapeReturnsToPicker(t *testing.T) {
	m := newPickerTestApp(t)
	m.leftPath.Set("testdata/file_a.txt")
	m.rightPath.Set("testdata/file_b.txt")
	m.onConfirm()
	if m.view.Get() != MeldViewDiff {
		t.Fatalf("precondition: view = %q, want diff", m.view.Get())
	}
	// Escape in diff view: rootPath was set by the picker, so it should return.
	m.handleDiffKey(pickerKey("Escape"))
	if m.view.Get() != MeldViewPicker {
		t.Fatalf("Escape: view = %q, want picker", m.view.Get())
	}
}

func TestFindNodeByIDNested(t *testing.T) {
	if n := findNodeByID(pickerTestTree(), "testdata/sub/nested.txt"); n == nil {
		t.Fatal("expected nested node to be found")
	}
	if n := findNodeByID(pickerTestTree(), "does/not/exist"); n != nil {
		t.Fatalf("expected nil for unknown id, got %+v", n)
	}
}

func TestLoadDirectoryReturnsEntries(t *testing.T) {
	m := newPickerTestApp(t)
	nodes, err := m.loadDirectory("testdata", FileInfo{Path: "testdata", IsDir: true})
	if err != nil {
		t.Fatalf("loadDirectory: %v", err)
	}
	if len(nodes) == 0 {
		t.Fatal("expected directory entries")
	}
	sawFile := false
	for _, n := range nodes {
		if !n.Data.IsDir && n.Data.Name == "file_a.txt" {
			sawFile = true
		}
	}
	if !sawFile {
		t.Fatal("expected file_a.txt entry in loaded directory")
	}
}

func TestLoadDirectoryMissingDirErrors(t *testing.T) {
	m := newPickerTestApp(t)
	if _, err := m.loadDirectory("missing", FileInfo{Path: "does/not/exist", IsDir: true}); err == nil {
		t.Fatal("expected error for missing directory")
	}
}
