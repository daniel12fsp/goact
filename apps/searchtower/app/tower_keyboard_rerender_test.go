package app

import (
	"context"
	"testing"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/signal"
	"toolkit/ui"
)

const keyboardTestVPWidth = 640.0

var keyboardTestVP = flex.Rect{Width: keyboardTestVPWidth, Height: 480}

// renderTracked mirrors core.Run's processFrame: it renders the app and
// resolves child components inside an active signal.Tracker so that signal
// reads register re-render dependencies. No other test in this package
// activates a tracker, so this is the only place the signal->re-render
// contract (which the real app relies on) is exercised.
func renderTracked(t *testing.T, app *App, tr *signal.Tracker) render.RenderTree {
	t.Helper()
	var tree render.RenderTree
	tr.Track(func() {
		node := app.Render(keyboardTestVP)
		if node.InstanceKey == "" {
			node.InstanceKey = ui.InstanceKey(app.NodeIdentity())
		}
		tree, _ = ui.Convert(node, context.Background(), nil, nil)
	})
	return tree
}

// focusedPipeline wires an EventPipeline over the tree with the search
// input focused, matching how core.Run arms the pipeline each frame before
// dispatching key events.
func focusedPipeline(t *testing.T, tree render.RenderTree) *core.EventPipeline {
	t.Helper()
	pipe := core.NewEventPipeline()
	pipe.SetHandlerMap(tree.HandlerMap)
	_, regions := layout.LayoutNode(&tree.Root, keyboardTestVP)
	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: render.InstanceKey(towerKey), Region: r}
	}
	pipe.UpdateTree(hits)
	pipe.FocusManager().Focus(render.InstanceKey(inputKey))
	pipe.PropagateStatus(&tree.Root)
	pipe.PropagateFocus(&tree.Root)
	return pipe
}

func keyEvent(key string) core.Event {
	return core.Event{Type: core.EventKeyDown, Data: core.KeyEventData{Key: key}}
}

func threeEntryFakeMode() *execRecorder {
	return &execRecorder{
		name: "fake",
		entries: []Entry{
			{ID: "1", Label: "Alpha"},
			{ID: "2", Label: "Beta"},
			{ID: "3", Label: "Gamma"},
		},
	}
}

// TestKeyboard_NonTextKeysScheduleReRender asserts that each navigation key
// schedules a re-render via the signal tracker. The pipeline returns
// inputHandled=false for non-text keys, so it does not mark the runtime
// dirty itself; the re-render must come from the signal the handler mutates
// (selected/mode). If this fails, the key works at the state level but the
// UI never refreshes — which is exactly "keyboard does nothing" in the live app.
func TestKeyboard_NonTextKeysScheduleReRender(t *testing.T) {
	cases := []struct {
		name  string
		key   string
		setup func(t *testing.T, app *App)
	}{
		{name: "ArrowDown", key: "ArrowDown"},
		{name: "ArrowUp", key: "ArrowUp"},
		{name: "Tab_enters_path_mode", key: "Tab"},
		{name: "ArrowRight_enters_path_mode", key: "ArrowRight"},
		{
			name: "Escape_returns_from_path_to_command",
			key:  "Escape",
			setup: func(t *testing.T, app *App) {
				// Escape routes through switchToCommandMode (which sets the
				// mode signal) only when already in path/short-actions mode.
				// Isolate HOME so path rendering does not touch the real FS.
				t.Setenv("HOME", t.TempDir())
				if e, ok := app.List.Selected(); ok {
					app.lockedCommand = e
				}
				app.mode.Set(modePath)
				app.Input.SetReadOnly(false)
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			app := newInternalTestApp(t, threeEntryFakeMode())
			defer app.Input.SetText("") // isolate the shared input binding
			if c.setup != nil {
				c.setup(t, app)
			}

			tr := signal.NewTracker(nil)
			tree := renderTracked(t, app, tr)
			pipe := focusedPipeline(t, tree)

			// Clear tracker state accumulated during setup/render; signal
			// subscriptions persist (Reset does not unsubscribe), so a Set
			// after this point still fires the tracker.
			tr.Reset()

			pipe.Process([]core.Event{keyEvent(c.key)}, render.InstanceKey(towerKey))

			if !tr.Dirty() {
				t.Errorf("%s: no re-render scheduled via the signal tracker; "+
					"the UI would not update after this key", c.key)
			}
		})
	}
}

// TestKeyboard_ArrowDownSingleEntryIsNoOp guards against spurious re-renders:
// with one entry, ArrowDown cannot move selection, so no signal changes and
// no re-render should be scheduled.
func TestKeyboard_ArrowDownSingleEntryIsNoOp(t *testing.T) {
	t.Parallel()
	app := newInternalTestApp(t, &execRecorder{
		name:    "fake",
		entries: []Entry{{ID: "1", Label: "Only"}},
	})

	tr := signal.NewTracker(nil)
	tree := renderTracked(t, app, tr)
	pipe := focusedPipeline(t, tree)
	tr.Reset()

	pipe.Process([]core.Event{keyEvent("ArrowDown")}, render.InstanceKey(towerKey))

	if tr.Dirty() {
		t.Errorf("ArrowDown on a single-entry list scheduled a spurious re-render")
	}
}

// TestKeyboard_EnterExecutesEntry confirms Enter still dispatches execution.
// Enter is intentionally excluded from the re-render table: it closes the
// tower rather than re-rendering, so the observable contract is execution.
func TestKeyboard_EnterExecutesEntry(t *testing.T) {
	t.Parallel()
	mode := &execRecorder{
		name:    "fake",
		entries: []Entry{{ID: "1", Label: "Alpha"}, {ID: "2", Label: "Beta"}},
	}
	app := newInternalTestApp(t, mode)

	tr := signal.NewTracker(nil)
	tree := renderTracked(t, app, tr)
	pipe := focusedPipeline(t, tree)

	pipe.Process([]core.Event{keyEvent("Return")}, render.InstanceKey(towerKey))

	if len(mode.execs) != 1 || mode.execs[0] != "1" {
		t.Errorf("Enter executed %v, want [1]", mode.execs)
	}
}

// execRecorder is a fakeMode that records Execute calls.
type execRecorder struct {
	name    string
	entries []Entry
	execs   []string
}

func (m *execRecorder) Name() string              { return m.name }
func (m *execRecorder) Entries() ([]Entry, error) { return m.entries, nil }
func (m *execRecorder) Execute(entry Entry) error { m.execs = append(m.execs, entry.ID); return nil }
