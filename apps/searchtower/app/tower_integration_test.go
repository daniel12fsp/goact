package app_test

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	searchtower "toolkit/apps/searchtower/app"
	"toolkit/automation"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/testkit"
	"toolkit/ui"
)

// ── Fake mode for integration tests ──

type integrationFakeMode struct {
	name    string
	entries []searchtower.Entry
	err     error
	execLog []string
}

func (m *integrationFakeMode) Name() string                          { return m.name }
func (m *integrationFakeMode) Entries() ([]searchtower.Entry, error) { return m.entries, m.err }
func (m *integrationFakeMode) Execute(entry searchtower.Entry) error {
	m.execLog = append(m.execLog, entry.ID)
	return nil
}

func pkgDir() string {
	_, f, _, _ := runtime.Caller(0)
	return filepath.Dir(f)
}

func goldenPath(name string) string {
	return filepath.Join(pkgDir(), "testdata", "golden", name+".png")
}

func TestIntegration_DefaultRender(t *testing.T) {
	h := testkit.NewHarness(640, 480)

	fm := &integrationFakeMode{
		name:    "fake",
		entries: []searchtower.Entry{{ID: "1", Label: "Test App"}},
	}
	st := newTestApp(t, fm)

	err := automation.Snapshot(h, st, automation.SnapshotOpts{
		Golden: goldenPath("searchtower_default"),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestIntegration_RenderWithEntries(t *testing.T) {
	h := testkit.NewHarness(640, 480)

	fm := &integrationFakeMode{
		name: "fake",
		entries: []searchtower.Entry{
			{ID: "1", Label: "First App", Meta: "command1"},
			{ID: "2", Label: "Second App", Meta: "command2"},
			{ID: "3", Label: "Third App", Meta: "command3"},
		},
	}
	st := newTestApp(t, fm)

	err := automation.Snapshot(h, st, automation.SnapshotOpts{
		Golden: goldenPath("searchtower_three_entries"),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestIntegration_FilteredEntriesCount(t *testing.T) {
	t.Parallel()
	fm := &integrationFakeMode{
		name: "fake",
		entries: []searchtower.Entry{
			{ID: "1", Label: "Alpha"},
			{ID: "2", Label: "Beta"},
			{ID: "3", Label: "Gamma"},
		},
	}
	st := newTestApp(t, fm)

	rl := st.List
	e, ok := rl.Selected()
	if !ok {
		t.Fatal("no selection")
	}
	if e.Label != "Alpha" {
		t.Errorf("selected = %q, want Alpha", e.Label)
	}
}

func TestIntegration_CaretOnFocus(t *testing.T) {
	h := testkit.NewHarness(640, 480)

	fm := &integrationFakeMode{
		name:    "fake",
		entries: []searchtower.Entry{{ID: "1", Label: "App"}},
	}
	st := newTestApp(t, fm)

	// Render, convert, layout, propagate focus.
	vp := flex.Rect{Width: 640, Height: 480}
	node := st.Render(vp)
	tree, _ := ui.Convert(node, context.Background(), nil, nil)

	pipeline := core.NewEventPipeline()
	pipeline.SetInputActivityCallback(func() { h.Runtime.ResetCursorBlink() })
	pipeline.FocusManager().Focus(render.InstanceKey("search-tower:input"))
	pipeline.PropagateStatus(&tree.Root)
	pipeline.PropagateFocus(&tree.Root)

	positioned, regions := layout.LayoutNode(&tree.Root, vp)

	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: render.InstanceKey("search-tower"), Region: r}
	}
	pipeline.UpdateTree(hits)
	ops := layout.BuildDrawOps(positioned)

	// Verify an input field draw op exists with HasFocus.
	found := false
	for _, op := range ops {
		if data, ok := op.Data.(layout.InputFieldData); ok {
			found = true
			if !data.HasFocus {
				t.Error("InputFieldData.HasFocus = false after focus propagation")
			}
			break
		}
	}
	if !found {
		t.Error("no InputFieldData found in draw ops")
	}
}

func TestIntegration_TextInputFiltersEntries(t *testing.T) {
	fm := &integrationFakeMode{
		name: "fake",
		entries: []searchtower.Entry{
			{ID: "1", Label: "Alpha"},
			{ID: "2", Label: "Beta"},
			{ID: "3", Label: "Gamma"},
		},
	}
	st := newTestApp(t, fm)
	st.Input.SetText("")
	defer st.Input.SetText("")

	vp := flex.Rect{Width: 640, Height: 480}
	node := st.Render(vp)
	tree, _ := ui.Convert(node, context.Background(), nil, nil)

	pipeline := core.NewEventPipeline()
	pipeline.FocusManager().Focus(render.InstanceKey("search-tower:input"))
	pipeline.SetHandlerMap(tree.HandlerMap)

	_, regions := layout.LayoutNode(&tree.Root, vp)
	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: render.InstanceKey("search-tower"), Region: r}
	}
	pipeline.UpdateTree(hits)
	pipeline.PropagateStatus(&tree.Root)
	pipeline.PropagateFocus(&tree.Root)

	pipeline.Process([]core.Event{{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "g", Rune: 'g'},
	}}, render.InstanceKey("search-tower"))

	e, ok := st.List.Selected()
	if !ok || e.Label != "Gamma" {
		t.Fatalf("selected after typing g = %q, want Gamma", e.Label)
	}
	if _, ok := st.List.EntryAtForTest(1); ok {
		t.Fatal("filtered list has more than one entry after typing g")
	}
}

func TestIntegration_EmptyStateRendersMessage(t *testing.T) {
	fm := &integrationFakeMode{
		name: "fake",
		entries: []searchtower.Entry{
			{ID: "1", Label: "Alpha"},
			{ID: "2", Label: "Beta"},
			{ID: "3", Label: "Gamma"},
		},
	}
	st := newTestApp(t, fm)
	defer st.Input.SetText("")

	vp := flex.Rect{Width: 640, Height: 480}
	node := st.Render(vp)
	tree, _ := ui.Convert(node, context.Background(), nil, nil)

	pipeline := core.NewEventPipeline()
	pipeline.FocusManager().Focus(render.InstanceKey("search-tower:input"))
	pipeline.SetHandlerMap(tree.HandlerMap)

	_, regions := layout.LayoutNode(&tree.Root, vp)
	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: render.InstanceKey("search-tower"), Region: r}
	}
	pipeline.UpdateTree(hits)
	pipeline.PropagateStatus(&tree.Root)
	pipeline.PropagateFocus(&tree.Root)

	// Type a query that matches no entry.
	pipeline.Process([]core.Event{{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "z", Rune: 'z'},
	}}, render.InstanceKey("search-tower"))

	// Re-render and look for the empty-state message.
	node = st.Render(vp)
	tree, _ = ui.Convert(node, context.Background(), nil, nil)
	positioned, _ := layout.LayoutNode(&tree.Root, vp)
	ops := layout.BuildDrawOps(positioned)

	found := false
	for _, op := range ops {
		if op.Kind == layout.DrawOpText && op.Data == "No matches" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("missing empty-state text op \"No matches\"")
	}
}

func TestIntegration_KeyDownDispatch(t *testing.T) {
	fm := &integrationFakeMode{
		name: "fake",
		entries: []searchtower.Entry{
			{ID: "1", Label: "Alpha"},
			{ID: "2", Label: "Beta"},
			{ID: "3", Label: "Gamma"},
		},
	}
	st := newTestApp(t, fm)

	// Render, convert, layout, propagate focus (same as CaretOnFocus).
	vp := flex.Rect{Width: 640, Height: 480}
	node := st.Render(vp)
	tree, _ := ui.Convert(node, context.Background(), nil, nil)

	pipeline := core.NewEventPipeline()
	pipeline.FocusManager().Focus(render.InstanceKey("search-tower:input"))

	_, regions := layout.LayoutNode(&tree.Root, vp)
	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: render.InstanceKey("search-tower"), Region: r}
	}
	pipeline.SetHandlerMap(tree.HandlerMap)
	pipeline.UpdateTree(hits)

	pipeline.PropagateStatus(&tree.Root)
	pipeline.PropagateFocus(&tree.Root)

	// Verify selection starts at first entry.
	rl := st.List
	e, ok := rl.Selected()
	if !ok || e.Label != "Alpha" {
		t.Fatalf("initial selection: %q, want Alpha", e.Label)
	}

	// Dispatch ArrowDown key event.
	downEvt := core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "ArrowDown"},
	}
	pipeline.Process([]core.Event{downEvt}, render.InstanceKey("search-tower"))

	e, ok = rl.Selected()
	if !ok || e.Label != "Beta" {
		t.Errorf("after ArrowDown: selected = %q, want Beta", e.Label)
	}

	// Dispatch ArrowUp — goes back to Alpha.
	upEvt := core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "ArrowUp"},
	}
	pipeline.Process([]core.Event{upEvt}, render.InstanceKey("search-tower"))

	e, ok = rl.Selected()
	if !ok || e.Label != "Alpha" {
		t.Errorf("after ArrowUp from Beta: selected = %q, want Alpha", e.Label)
	}
}

func TestIntegration_TabEntersPathMode(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	fm := &integrationFakeMode{
		name:    "fake",
		entries: []searchtower.Entry{{ID: "cmd", Label: "Runner"}},
	}
	st := newTestApp(t, fm)
	defer st.Input.SetText("")

	vp := flex.Rect{Width: 640, Height: 480}
	node := st.Render(vp)
	tree, _ := ui.Convert(node, context.Background(), nil, nil)

	pipeline := core.NewEventPipeline()
	pipeline.FocusManager().Focus(render.InstanceKey("search-tower:input"))
	pipeline.SetHandlerMap(tree.HandlerMap)

	_, regions := layout.LayoutNode(&tree.Root, vp)
	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: render.InstanceKey("search-tower"), Region: r}
	}
	pipeline.UpdateTree(hits)
	pipeline.PropagateStatus(&tree.Root)
	pipeline.PropagateFocus(&tree.Root)

	pipeline.Process([]core.Event{{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Tab"},
	}}, render.InstanceKey("search-tower"))

	if got := st.Input.Text(); got != "~/" {
		t.Fatalf("input after Tab = %q, want path-mode prompt ~/", got)
	}
}

func TestIntegration_ResultRowsEmitVisibleTextAndImageOps(t *testing.T) {
	iconPath, err := filepath.Abs(filepath.Join("..", "..", "..", "image", "testdata", "icon.svg"))
	if err != nil {
		t.Fatalf("icon path: %v", err)
	}
	fm := &integrationFakeMode{
		name: "fake",
		entries: []searchtower.Entry{
			{ID: "1", Label: "First App", Icon: iconPath},
		},
	}
	st := newTestApp(t, fm)

	vp := flex.Rect{Width: 640, Height: 480}
	deadline := time.Now().Add(2 * time.Second)
	for {
		tree, _ := ui.Convert(st.Render(vp), context.Background(), nil, nil)
		positioned, _ := layout.LayoutNode(&tree.Root, vp)
		ops := layout.BuildDrawOps(positioned)

		foundText := false
		foundImage := false
		for _, op := range ops {
			if op.Kind == layout.DrawOpText && op.Data == "First App" {
				foundText = true
				if op.Rect.Height <= 0 {
					t.Fatalf("text op height = %.0f, want > 0", op.Rect.Height)
				}
			}
			if op.Kind == layout.DrawOpImage {
				foundImage = true
				if op.Rect.Width <= 0 || op.Rect.Height <= 0 {
					t.Fatalf("image op rect = %+v, want non-zero", op.Rect)
				}
			}
		}
		if !foundText {
			t.Fatal("missing text op for First App")
		}
		if foundImage {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("missing image op for result icon")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestIntegration_ListHasSelection(t *testing.T) {
	fm := &integrationFakeMode{
		name: "fake",
		entries: []searchtower.Entry{
			{ID: "1", Label: "Selected App"},
		},
	}
	st := newTestApp(t, fm)

	rl := st.List
	e, ok := rl.Selected()
	if !ok {
		t.Fatal("no selection after init")
	}
	if e.Label != "Selected App" {
		t.Errorf("selected = %q, want Selected App", e.Label)
	}
}

func TestIntegration_ArrowDownThenEnterExecutesEntry(t *testing.T) {
	h := testkit.NewHarness(640, 480)
	fm := &integrationFakeMode{
		name: "fake",
		entries: []searchtower.Entry{
			{ID: "1", Label: "Alpha"},
			{ID: "2", Label: "Beta"},
			{ID: "3", Label: "Gamma"},
		},
	}
	st := newTestApp(t, fm)

	vp := flex.Rect{Width: 640, Height: 480}
	node := st.Render(vp)
	tree, _ := ui.Convert(node, context.Background(), nil, nil)

	pipeline := core.NewEventPipeline()
	pipeline.FocusManager().Focus(render.InstanceKey("search-tower:input"))
	pipeline.SetHandlerMap(tree.HandlerMap)

	_, regions := layout.LayoutNode(&tree.Root, vp)
	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: render.InstanceKey("search-tower"), Region: r}
	}
	pipeline.UpdateTree(hits)
	pipeline.PropagateStatus(&tree.Root)
	pipeline.PropagateFocus(&tree.Root)

	// ArrowDown to select Beta.
	pipeline.Process([]core.Event{{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "ArrowDown"}}}, render.InstanceKey("search-tower"))
	e, ok := st.List.Selected()
	if !ok || e.Label != "Beta" {
		t.Fatalf("after ArrowDown: selected = %q, want Beta", e.Label)
	}

	// Enter key to execute.
	pipeline.Process([]core.Event{{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Return"},
	}}, render.InstanceKey("search-tower"))

	if len(fm.execLog) != 1 || fm.execLog[0] != "2" {
		t.Fatalf("execLog = %v, want [2]", fm.execLog)
	}

	// Snapshot post-event state.
	err := automation.Snapshot(h, st, automation.SnapshotOpts{
		Golden: goldenPath("searchtower_entered"),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestIntegration_EnterKeyNameExecutesEntry(t *testing.T) {
	fm := &integrationFakeMode{
		name: "fake",
		entries: []searchtower.Entry{
			{ID: "1", Label: "Alpha"},
			{ID: "2", Label: "Beta"},
		},
	}
	st := newTestApp(t, fm)

	vp := flex.Rect{Width: 640, Height: 480}
	node := st.Render(vp)
	tree, _ := ui.Convert(node, context.Background(), nil, nil)

	pipeline := core.NewEventPipeline()
	pipeline.FocusManager().Focus(render.InstanceKey("search-tower:input"))
	pipeline.SetHandlerMap(tree.HandlerMap)

	_, regions := layout.LayoutNode(&tree.Root, vp)
	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: render.InstanceKey("search-tower"), Region: r}
	}
	pipeline.UpdateTree(hits)
	pipeline.PropagateStatus(&tree.Root)
	pipeline.PropagateFocus(&tree.Root)

	// Enter key (X11 keysym uses "Enter" not "Return").
	pipeline.Process([]core.Event{{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Enter"},
	}}, render.InstanceKey("search-tower"))

	// First entry should be selected and executed.
	if len(fm.execLog) != 1 || fm.execLog[0] != "1" {
		t.Fatalf("execLog = %v, want [1]", fm.execLog)
	}
}

func TestIntegration_BlurClosesApp(t *testing.T) {
	fm := &integrationFakeMode{
		name:    "fake",
		entries: []searchtower.Entry{{ID: "1", Label: "App"}},
	}
	st := newTestApp(t, fm)

	closed := make(chan struct{})
	st.SetRequestClose(func() { close(closed) })

	vp := flex.Rect{Width: 640, Height: 480}
	node := st.Render(vp)
	node.InstanceKey = ui.InstanceKey(st.NodeIdentity())
	tree, _ := ui.Convert(node, context.Background(), nil, nil)

	pipeline := core.NewEventPipeline()
	pipeline.SetHandlerMap(tree.HandlerMap)

	_, regions := layout.LayoutNode(&tree.Root, vp)
	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: render.InstanceKey(st.NodeIdentity()), Region: r}
	}
	pipeline.UpdateTree(hits)
	pipeline.PropagateStatus(&tree.Root)
	pipeline.PropagateFocus(&tree.Root)

	pipeline.Process([]core.Event{{Type: core.EventBlur}}, render.InstanceKey(st.NodeIdentity()))

	select {
	case <-closed:
		// blur triggered requestClose
	case <-time.After(time.Second):
		t.Fatal("blur event did not trigger requestClose")
	}
}

func TestIntegration_ClickEntryExecutesAndCloses(t *testing.T) {
	fm := &integrationFakeMode{
		name: "fake",
		entries: []searchtower.Entry{
			{ID: "1", Label: "Alpha"},
			{ID: "2", Label: "Beta"},
		},
	}
	st := newTestApp(t, fm)

	closed := make(chan struct{})
	st.SetRequestClose(func() { close(closed) })

	vp := flex.Rect{Width: 640, Height: 480}
	node := st.Render(vp)
	node.InstanceKey = ui.InstanceKey(st.NodeIdentity())
	tree, _ := ui.Convert(node, context.Background(), nil, nil)

	pipeline := core.NewEventPipeline()
	pipeline.FocusManager().Focus(render.InstanceKey("search-tower:input"))
	pipeline.SetHandlerMap(tree.HandlerMap)

	_, regions := layout.LayoutNode(&tree.Root, vp)
	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: render.InstanceKey(st.NodeIdentity()), Region: r}
	}
	pipeline.UpdateTree(hits)
	pipeline.PropagateStatus(&tree.Root)
	pipeline.PropagateFocus(&tree.Root)

	// Find a clickable result row region.
	var rowRegion layout.HitRegion
	for _, r := range regions {
		if _, ok := r.EventActions["click"]; ok {
			rowRegion = r
			break
		}
	}
	if rowRegion.Rect.Width == 0 && rowRegion.Rect.Height == 0 {
		t.Fatal("no clickable result row region found")
	}

	// Simulate a click on the row.
	cx := rowRegion.Rect.X + rowRegion.Rect.Width/2
	cy := rowRegion.Rect.Y + rowRegion.Rect.Height/2
	pipeline.Process([]core.Event{{
		Type: core.EventClick,
		Data: core.PointerEventData{X: cx, Y: cy, Button: 1},
	}}, render.InstanceKey(st.NodeIdentity()))

	if len(fm.execLog) != 1 || fm.execLog[0] != "1" {
		t.Fatalf("execLog = %v, want [1]", fm.execLog)
	}

	select {
	case <-closed:
		// click triggered requestClose
	case <-time.After(time.Second):
		t.Fatal("click on entry did not trigger requestClose")
	}
}
