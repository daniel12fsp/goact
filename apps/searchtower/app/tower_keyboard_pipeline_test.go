package app_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	searchtower "toolkit/apps/searchtower/app"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/signal"
	"toolkit/ui"
)

const kbIntVPWidth = 640.0

var kbIntVP = flex.Rect{Width: kbIntVPWidth, Height: 480}

// frameLoop mimics the per-frame state core.Run keeps alive across ticks:
// a persistent signal.Tracker (so signal reads register re-render deps) and
// a persistent ui.MountScope (so components mount once, as in the live app).
// No other test harness in the repo combines these, so this is the faithful
// reproduction of the path the keyboard keys depend on.
type frameLoop struct {
	tracker    *signal.Tracker
	mountScope *ui.MountScope
	dirty      bool
}

func newFrameLoop() *frameLoop {
	f := &frameLoop{mountScope: ui.NewMountScope()}
	f.tracker = signal.NewTracker(func() { f.dirty = true })
	return f
}

// renderFrame mirrors core.Run processFrame: app.Render + ConvertWithMountScope
// run inside the tracker, with the persistent mount scope.
func (f *frameLoop) renderFrame(t *testing.T, app core.AppDefinition) render.RenderTree {
	t.Helper()
	var tree render.RenderTree
	f.tracker.Track(func() {
		node := app.Render(kbIntVP)
		if node.InstanceKey == "" {
			node.InstanceKey = ui.InstanceKey(app.NodeIdentity())
		}
		tree, _, _ = ui.ConvertWithMountScope(node, context.Background(), nil, nil, f.mountScope)
	})
	return tree
}

// pressKey arms the pipeline exactly like core.Run handleTick (handler map,
// hit regions, focus, propagate), then processes one key event. Returns true
// if the key scheduled a re-render via the signal tracker.
func (f *frameLoop) pressKey(t *testing.T, app core.AppDefinition, tree render.RenderTree, key string) bool {
	t.Helper()
	pipe := core.NewEventPipeline()
	pipe.SetHandlerMap(tree.HandlerMap)
	_, regions := layout.LayoutNode(&tree.Root, kbIntVP)
	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: render.InstanceKey(app.NodeIdentity()), Region: r}
	}
	pipe.UpdateTree(hits)
	pipe.FocusManager().Focus(render.InstanceKey("search-tower:input"))
	pipe.PropagateStatus(&tree.Root)
	pipe.PropagateFocus(&tree.Root)

	f.dirty = false
	pipe.Process([]core.Event{{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: key},
	}}, render.InstanceKey(app.NodeIdentity()))
	return f.dirty
}

func kbEntryMode() *integrationFakeMode {
	return &integrationFakeMode{name: "fake", entries: []searchtower.Entry{
		{ID: "1", Label: "Alpha"},
		{ID: "2", Label: "Beta"},
		{ID: "3", Label: "Gamma"},
	}}
}

// TestIntegration_ArrowDownSchedulesReRender is the faithful reproduction:
// under a persistent mount scope + signal tracker (as in core.Run), ArrowDown
// must schedule a re-render and move selection, then Enter must execute the
// newly selected entry.
func TestIntegration_ArrowDownSchedulesReRender(t *testing.T) {
	fm := kbEntryMode()
	st := newTestApp(t, fm)
	defer st.Input.SetText("") // isolate the shared input binding
	fl := newFrameLoop()

	tree := fl.renderFrame(t, st)
	if !fl.pressKey(t, st, tree, "ArrowDown") {
		t.Fatal("ArrowDown did not schedule a re-render via the signal tracker")
	}
	if e, _ := st.List.Selected(); e.Label != "Beta" {
		t.Fatalf("after ArrowDown: selected = %q, want Beta", e.Label)
	}

	// Re-render (core.Run's next frame) and Enter the new selection.
	tree = fl.renderFrame(t, st)
	fl.pressKey(t, st, tree, "Return")
	if len(fm.execLog) != 1 || fm.execLog[0] != "2" {
		t.Fatalf("execLog = %v, want [2] (Beta)", fm.execLog)
	}
}

func TestIntegration_ArrowUpSchedulesReRender(t *testing.T) {
	st := newTestApp(t, kbEntryMode())
	defer st.Input.SetText("") // isolate the shared input binding
	fl := newFrameLoop()

	tree := fl.renderFrame(t, st)
	if !fl.pressKey(t, st, tree, "ArrowUp") {
		t.Fatal("ArrowUp did not schedule a re-render via the signal tracker")
	}
	// ArrowUp from Alpha wraps to Gamma.
	if e, _ := st.List.Selected(); e.Label != "Gamma" {
		t.Fatalf("after ArrowUp: selected = %q, want Gamma", e.Label)
	}
}

func TestIntegration_TabSchedulesReRenderToPathMode(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	st := newTestApp(t, &integrationFakeMode{name: "fake", entries: []searchtower.Entry{
		{ID: "cmd", Label: "Runner"},
	}})
	defer st.Input.SetText("") // isolate the shared input binding
	fl := newFrameLoop()

	tree := fl.renderFrame(t, st)
	if !fl.pressKey(t, st, tree, "Tab") {
		t.Fatal("Tab did not schedule a re-render via the signal tracker")
	}
	if got := st.Input.Text(); got != "~/" {
		t.Fatalf("input after Tab = %q, want path-mode prompt ~/", got)
	}
}

func TestIntegration_EscapeFromPathSchedulesReRender(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	st := newTestApp(t, &integrationFakeMode{name: "fake", entries: []searchtower.Entry{
		{ID: "cmd", Label: "Runner"},
	}})
	defer st.Input.SetText("") // isolate the shared input binding
	fl := newFrameLoop()

	// Enter path mode first.
	tree := fl.renderFrame(t, st)
	fl.pressKey(t, st, tree, "Tab")
	if got := st.Input.Text(); got != "~/" {
		t.Fatalf("precondition: input = %q, want ~/", got)
	}

	// Re-render in path mode, then Escape back to command mode.
	tree = fl.renderFrame(t, st)
	if !fl.pressKey(t, st, tree, "Escape") {
		t.Fatal("Escape did not schedule a re-render via the signal tracker")
	}
	// Verify the mode actually changed by re-rendering and checking the
	// header breadcrumb returned to COMMAND PALETTE.
	tree = fl.renderFrame(t, st)
	if !containsText(tree, "COMMAND PALETTE") {
		t.Fatalf("Escape did not return to command mode; header texts = %v", textContents(tree))
	}
}

// textContents collects all text content from a render tree.
func textContents(tree render.RenderTree) []string {
	var out []string
	var walk func(*render.RenderNode)
	walk = func(n *render.RenderNode) {
		if n.Text != "" {
			out = append(out, n.Text)
		}
		for i := range n.Children {
			walk(&n.Children[i])
		}
	}
	walk(&tree.Root)
	return out
}

func containsText(tree render.RenderTree, want string) bool {
	for _, s := range textContents(tree) {
		if s == want {
			return true
		}
	}
	return false
}

// TestIntegration_PathArrowKeysScheduleReRender exercises ArrowRight (into a
// directory) and ArrowLeft (back to parent) in path mode, verifying both
// schedule a re-render.
func TestIntegration_PathArrowKeysScheduleReRender(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.Mkdir(filepath.Join(home, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "readme.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	st := newTestApp(t, &integrationFakeMode{name: "fake", entries: []searchtower.Entry{
		{ID: "cmd", Label: "Runner"},
	}})
	defer st.Input.SetText("") // isolate the shared input binding
	fl := newFrameLoop()

	// Command mode -> path mode.
	tree := fl.renderFrame(t, st)
	if !fl.pressKey(t, st, tree, "Tab") {
		t.Fatal("Tab into path mode did not schedule a re-render")
	}

	// Ensure the directory entry is selected before ArrowRight.
	tree = fl.renderFrame(t, st)
	if e, ok := st.List.Selected(); !ok || !strings.HasSuffix(e.Label, "/") {
		// Walk down to a directory entry if the first one isn't a folder.
		for i := 0; i < 8; i++ {
			fl.pressKey(t, st, tree, "ArrowDown")
			if e, ok := st.List.Selected(); ok && strings.HasSuffix(e.Label, "/") {
				break
			}
		}
	}
	selected, ok := st.List.Selected()
	if !ok || !strings.HasSuffix(selected.Label, "/") {
		t.Fatalf("precondition: selected entry = %+v, want directory", selected)
	}
	tree = fl.renderFrame(t, st)
	if !fl.pressKey(t, st, tree, "ArrowRight") {
		t.Fatal("ArrowRight (navigateInto) did not schedule a re-render")
	}
	if got := st.Input.Text(); got != "~/docs/" {
		t.Fatalf("after ArrowRight: input = %q, want ~/docs/", got)
	}

	// ArrowLeft returns to the parent directory.
	tree = fl.renderFrame(t, st)
	if !fl.pressKey(t, st, tree, "ArrowLeft") {
		t.Fatal("ArrowLeft (navigateUp) did not schedule a re-render")
	}
	if got := st.Input.Text(); got != "~" {
		t.Fatalf("after ArrowLeft: input = %q, want ~", got)
	}
}
