package app

import (
	"context"
	"strings"
	"testing"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/input"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/ui"
)

// newShortTower builds a tower with a ShortMode whose enumerate path is
// stubbed so tests never shell out. runCommand is left as the default and
// can be overridden per-test.
func newShortTower(t *testing.T, actions []shortAction) (*App, *bool) {
	t.Helper()
	sm := NewShortMode("/tmp/unused")
	sm.enumerate = func() ([]shortAction, error) { return actions, nil }

	closed := false
	app, err := New(Config{Modes: []Mode{sm}})
	if err != nil {
		t.Fatalf("New error: %v", err)
	}
	app.SetRequestClose(func() { closed = true })

	// Force cache population so Options() works before any render.
	if _, err := sm.Entries(); err != nil {
		t.Fatalf("seed enumerate: %v", err)
	}
	return app, &closed
}

func TestOpenShortEditorSetsState(t *testing.T) {
	actions := []shortAction{{
		Name:        "transcription/txt",
		Description: "Transcribe WAV",
		Options: []shortOption{
			{Name: "file", Flag: "--file", Type: "path", Required: true},
			{Name: "language", Flag: "--language", Type: "string", Default: "en"},
			{Name: "dry-run", Flag: "--dry-run", Type: "bool"},
		},
	}}
	app, _ := newShortTower(t, actions)

	entry := Entry{ID: "transcription/txt", Label: "transcription/txt - Transcribe WAV", Kind: kindShort}
	app.openShortEditor(entry)

	if app.mode.Get() != modeShortEditor {
		t.Errorf("mode = %v, want modeShortEditor", app.mode.Get())
	}
	if app.shortAction.ID != "transcription/txt" {
		t.Errorf("shortAction = %+v", app.shortAction)
	}
	if len(app.shortOptions) != 3 {
		t.Errorf("shortOptions len = %d, want 3", len(app.shortOptions))
	}
	// Required "file" has no default -> empty; "language" prefilled from default.
	if app.shortValues["file"] != "" {
		t.Errorf("required file should prefill empty, got %q", app.shortValues["file"])
	}
	if app.shortValues["language"] != "en" {
		t.Errorf("language should prefill 'en', got %q", app.shortValues["language"])
	}
	if app.focusedOption.Get() != 0 {
		t.Errorf("focusedOption = %d, want 0", app.focusedOption.Get())
	}

	// Render must not panic and must switch layout (no input bar).
	node := app.Render(flex.Rect{Width: 600, Height: 600})
	if node == nil {
		t.Fatal("Render returned nil")
	}
}

func TestRenderShortEditorAndOutputNoPanic(t *testing.T) {
	actions := []shortAction{{Name: "timestamp", Options: []shortOption{
		{Name: "dry-run", Flag: "--dry-run", Type: "bool"},
	}}}
	app, _ := newShortTower(t, actions)
	app.openShortEditor(Entry{ID: "timestamp", Kind: kindShort})
	if node := app.renderShortEditor(flex.Rect{Width: 600, Height: 600}); node == nil {
		t.Fatal("renderShortEditor nil")
	}

	app.switchToShortOutput("workdir: .\ncommand: date\nargv: [\"date\"]")
	if app.mode.Get() != modeShortOutput {
		t.Fatal("expected modeShortOutput")
	}
	if node := app.renderShortOutput(flex.Rect{Width: 600, Height: 600}); node == nil {
		t.Fatal("renderShortOutput nil")
	}
}

func TestRenderShortFieldUsesTableLayout(t *testing.T) {
	actions := []shortAction{{Name: "timestamp", Options: []shortOption{
		{Name: "format", Flag: "--format", Description: "strftime output format", Type: "string"},
	}}}
	app, _ := newShortTower(t, actions)
	app.openShortEditor(Entry{ID: "timestamp", Kind: kindShort})

	row := app.renderShortField(0, actions[0].Options[0])
	if row.Kind != ui.KindRow {
		t.Fatalf("short field kind = %v, want row", row.Kind)
	}
	if len(row.Children) != 2 {
		t.Fatalf("short field children = %d, want label cell + input cell", len(row.Children))
	}

	labelCell, ok := row.Children[0].(*ui.Node)
	if !ok || labelCell.Kind != ui.KindView || len(labelCell.Children) != 1 {
		t.Fatalf("label cell = %#v, want one-child view", row.Children[0])
	}
	if labelCell.Item == nil || labelCell.Item.Width != shortFieldLabelWidth {
		t.Fatalf("label width = %#v, want %d", labelCell.Item, shortFieldLabelWidth)
	}
	label, ok := labelCell.Children[0].(*ui.Node)
	if !ok || label.Kind != ui.KindText {
		t.Fatalf("label = %#v, want text node", labelCell.Children[0])
	}
	labelProps, ok := label.Props.(*ui.TextProps)
	if !ok || labelProps.Content != "format" {
		t.Fatalf("label content = %#v, want format", label.Props)
	}

	inputWrapper, ok := row.Children[1].(*ui.Node)
	if !ok || inputWrapper.Kind != ui.KindCol || len(inputWrapper.Children) != 1 {
		t.Fatalf("input wrapper = %#v, want one-child col", row.Children[1])
	}
	inputFieldWrapper, ok := inputWrapper.Children[0].(*ui.Node)
	if !ok || inputFieldWrapper.Kind != ui.KindCol || len(inputFieldWrapper.Children) != 1 {
		t.Fatalf("input field wrapper = %#v, want one-child col", inputWrapper.Children[0])
	}
	inputNode, ok := inputFieldWrapper.Children[0].(*ui.Node)
	if !ok || inputNode.Kind != ui.KindInputField {
		t.Fatalf("input node = %#v, want input field", inputFieldWrapper.Children[0])
	}
	inputProps, ok := inputNode.Props.(*ui.InputProps)
	if !ok || inputProps.Placeholder != "--format" {
		t.Fatalf("input placeholder = %#v, want --format", inputNode.Props)
	}
}

func TestSubmitShortFormRequiredMissingSetsErrorStays(t *testing.T) {
	actions := []shortAction{{
		Name: "transcription/txt",
		Options: []shortOption{
			{Name: "file", Flag: "--file", Type: "path", Required: true},
			{Name: "dry-run", Flag: "--dry-run", Type: "bool"},
		},
	}}
	app, _ := newShortTower(t, actions)
	app.openShortEditor(Entry{ID: "transcription/txt", Kind: kindShort})

	// "file" required and unfilled (empty) -> must error and stay open.
	app.submitShortForm()
	if app.shortError.Get() == "" {
		t.Fatal("expected required-missing error, got empty")
	}
	if app.mode.Get() != modeShortEditor {
		t.Errorf("mode = %v, want to stay in modeShortEditor", app.mode.Get())
	}
}

func TestSubmitShortFormDryRunTransitionsToOutput(t *testing.T) {
	actions := []shortAction{{
		Name: "timestamp",
		Options: []shortOption{
			{Name: "format", Flag: "--format", Type: "string", Default: "%s"},
			{Name: "dry-run", Flag: "--dry-run", Type: "bool"},
		},
	}}
	app, _ := newShortTower(t, actions)

	called := false
	app.shortMode.runCommand = func(args []string, dryRun bool) ([]byte, error) {
		called = true
		if !dryRun {
			t.Errorf("expected dryRun=true, got false")
		}
		return []byte("workdir: .\ncommand: date\nargv: [\"date\"]"), nil
	}

	app.openShortEditor(Entry{ID: "timestamp", Kind: kindShort})

	// Render once so the InputField bindings exist, then drive the dry-run
	// field the way a real keystroke would (via the registry binding).
	app.Render(flex.Rect{Width: 600, Height: 600})
	input.GetOrCreateBinding(
		string(shortFieldKey("timestamp", "dry-run")), input.Props{}).SetText("true")

	app.submitShortForm()
	if !called {
		t.Fatal("runCommand not called")
	}
	if app.mode.Get() != modeShortOutput {
		t.Errorf("mode = %v, want modeShortOutput", app.mode.Get())
	}
	if app.shortOutput == "" {
		t.Error("shortOutput empty")
	}
}

func TestRunShortForRealClosesTower(t *testing.T) {
	actions := []shortAction{{
		Name: "timestamp",
		Options: []shortOption{
			{Name: "dry-run", Flag: "--dry-run", Type: "bool"},
		},
	}}
	app, closed := newShortTower(t, actions)
	app.shortMode.runCommand = func(args []string, dryRun bool) ([]byte, error) {
		if dryRun {
			t.Errorf("real run must be dryRun=false")
		}
		return nil, nil
	}

	app.openShortEditor(Entry{ID: "timestamp", Kind: kindShort})
	app.switchToShortOutput("preview")
	app.runShortForReal()

	if !*closed {
		t.Error("tower should have requested close after real run")
	}
}

func TestHandleShortEditorKeyEscapeBack(t *testing.T) {
	actions := []shortAction{{Name: "x", Options: nil}}
	app, _ := newShortTower(t, actions)
	app.openShortEditor(Entry{ID: "x", Kind: kindShort})

	app.handleShortEditorKey(core.KeyEventData{Key: "Escape"})
	if app.mode.Get() != modeShortActions {
		t.Errorf("Escape from editor should return to modeShortActions, got %v", app.mode.Get())
	}
}

func TestHandleShortEditorKeyArrowsCycleFields(t *testing.T) {
	actions := []shortAction{{Name: "x", Options: []shortOption{
		{Name: "a", Flag: "--a"},
		{Name: "b", Flag: "--b"},
		{Name: "dry-run", Flag: "--dry-run", Type: "bool"},
	}}}
	app, _ := newShortTower(t, actions)
	app.openShortEditor(Entry{ID: "x", Kind: kindShort})
	if app.focusedOption.Get() != 0 {
		t.Fatalf("initial focus = %d", app.focusedOption.Get())
	}

	// ArrowDown moves focus forward and wraps back to 0.
	app.handleShortEditorKey(core.KeyEventData{Key: "ArrowDown"})
	if app.focusedOption.Get() != 1 {
		t.Errorf("after ArrowDown focus = %d, want 1", app.focusedOption.Get())
	}
	app.handleShortEditorKey(core.KeyEventData{Key: "ArrowDown"})
	app.handleShortEditorKey(core.KeyEventData{Key: "ArrowDown"})
	if app.focusedOption.Get() != 0 {
		t.Errorf("ArrowDown should wrap to 0, got %d", app.focusedOption.Get())
	}

	// ArrowUp moves focus backward and wraps from 0 to last.
	app.handleShortEditorKey(core.KeyEventData{Key: "ArrowUp"})
	if app.focusedOption.Get() != 2 {
		t.Errorf("after ArrowUp from 0 focus = %d, want 2 (wrap)", app.focusedOption.Get())
	}
}

func TestHandleShortEditorKeyTabIsNoOp(t *testing.T) {
	actions := []shortAction{{Name: "x", Options: []shortOption{
		{Name: "a", Flag: "--a"},
		{Name: "b", Flag: "--b"},
	}}}
	app, _ := newShortTower(t, actions)
	app.openShortEditor(Entry{ID: "x", Kind: kindShort})

	app.handleShortEditorKey(core.KeyEventData{Key: "Tab"})
	if app.focusedOption.Get() != 0 {
		t.Errorf("Tab must be a no-op in the editor; focus moved to %d", app.focusedOption.Get())
	}
}

func TestHandleShortEditorKeyArrowsNoOptions(t *testing.T) {
	// Zero-option action: arrows must not panic and must leave focus at 0.
	actions := []shortAction{{Name: "x", Options: nil}}
	app, _ := newShortTower(t, actions)
	app.openShortEditor(Entry{ID: "x", Kind: kindShort})

	app.handleShortEditorKey(core.KeyEventData{Key: "ArrowDown"})
	app.handleShortEditorKey(core.KeyEventData{Key: "ArrowUp"})
	if app.focusedOption.Get() != 0 {
		t.Errorf("focus = %d, want 0 with no options", app.focusedOption.Get())
	}
}

func TestHandleShortOutputKeyEscapeBackToEditor(t *testing.T) {
	actions := []shortAction{{Name: "x"}}
	app, _ := newShortTower(t, actions)
	app.openShortEditor(Entry{ID: "x", Kind: kindShort})
	app.switchToShortOutput("preview")

	app.handleShortOutputKey(core.KeyEventData{Key: "Escape"})
	if app.mode.Get() != modeShortEditor {
		t.Errorf("Escape from output -> modeShortEditor, got %v", app.mode.Get())
	}
}

func TestHandleShortOutputKeyArrowsScroll(t *testing.T) {
	// 20 lines, viewport sized for 10 visible rows -> max offset 10.
	actions := []shortAction{{Name: "x"}}
	app, _ := newShortTower(t, actions)
	app.openShortEditor(Entry{ID: "x", Kind: kindShort})

	var sb strings.Builder
	for i := 0; i < 20; i++ {
		sb.WriteString("line\n")
	}
	app.switchToShortOutput(sb.String())
	app.shortOutputVpH = 160 // 160 / 16 = 10 visible rows

	app.handleShortOutputKey(core.KeyEventData{Key: "ArrowDown"})
	if app.shortOutputScroll.Get() != 3 {
		t.Errorf("after ArrowDown scroll = %d, want 3", app.shortOutputScroll.Get())
	}
	app.handleShortOutputKey(core.KeyEventData{Key: "ArrowDown"})
	if app.shortOutputScroll.Get() != 6 {
		t.Errorf("after 2x ArrowDown scroll = %d, want 6", app.shortOutputScroll.Get())
	}
	// Overscroll clamps to max (10).
	for i := 0; i < 10; i++ {
		app.handleShortOutputKey(core.KeyEventData{Key: "ArrowDown"})
	}
	if app.shortOutputScroll.Get() != 10 {
		t.Errorf("scroll should clamp at 10, got %d", app.shortOutputScroll.Get())
	}
	// ArrowUp moves back, then clamps at 0.
	app.handleShortOutputKey(core.KeyEventData{Key: "ArrowUp"})
	if app.shortOutputScroll.Get() != 7 {
		t.Errorf("after ArrowUp scroll = %d, want 7", app.shortOutputScroll.Get())
	}
	for i := 0; i < 20; i++ {
		app.handleShortOutputKey(core.KeyEventData{Key: "ArrowUp"})
	}
	if app.shortOutputScroll.Get() != 0 {
		t.Errorf("scroll should clamp at 0, got %d", app.shortOutputScroll.Get())
	}
}

func TestHandleShortOutputKeyArrowsShortContent(t *testing.T) {
	// Fewer lines than visible: arrows are a no-op.
	actions := []shortAction{{Name: "x"}}
	app, _ := newShortTower(t, actions)
	app.openShortEditor(Entry{ID: "x", Kind: kindShort})
	app.switchToShortOutput("only one line\n")
	app.shortOutputVpH = 160

	app.handleShortOutputKey(core.KeyEventData{Key: "ArrowDown"})
	if app.shortOutputScroll.Get() != 0 {
		t.Errorf("scroll = %d, want 0 (content fits viewport)", app.shortOutputScroll.Get())
	}
}

func TestShortEditorBlurCloses(t *testing.T) {
	actions := []shortAction{{Name: "x", Options: []shortOption{
		{Name: "a", Flag: "--a"},
	}}}
	app, _ := newShortTower(t, actions)
	app.openShortEditor(Entry{ID: "x", Kind: kindShort})

	closed := false
	app.SetRequestClose(func() { closed = true })

	dispatchShortBlur(t, app)
	if !closed {
		t.Fatal("blur in short editor did not trigger requestClose")
	}
}

func TestShortOutputBlurCloses(t *testing.T) {
	actions := []shortAction{{Name: "x"}}
	app, _ := newShortTower(t, actions)
	app.openShortEditor(Entry{ID: "x", Kind: kindShort})
	app.switchToShortOutput("preview")

	closed := false
	app.SetRequestClose(func() { closed = true })

	dispatchShortBlur(t, app)
	if !closed {
		t.Fatal("blur in short output did not trigger requestClose")
	}
}

// dispatchShortBlur renders the app, wires the event pipeline, and fires an
// EventBlur at the app's identity. Mirrors TestApp_BlurClosesApp (package
// app_test); lives here so the internal short modes can exercise blur.
func dispatchShortBlur(t *testing.T, app *App) {
	t.Helper()
	vp := flex.Rect{Width: 640, Height: 480}
	node := app.Render(vp)
	node.InstanceKey = ui.InstanceKey(app.NodeIdentity())
	tree, _ := ui.Convert(node, context.Background(), nil, nil)

	_, regions := layout.LayoutNode(&tree.Root, vp)
	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: render.InstanceKey(app.NodeIdentity()), Region: r}
	}
	pipeline := core.NewEventPipeline()
	pipeline.SetHandlerMap(tree.HandlerMap)
	pipeline.UpdateTree(hits)
	pipeline.PropagateStatus(&tree.Root)
	pipeline.PropagateFocus(&tree.Root)
	pipeline.Process([]core.Event{{Type: core.EventBlur}}, render.InstanceKey(app.NodeIdentity()))
}

func TestDrillInGroupToActionsToEditorAndBack(t *testing.T) {
	actions := []shortAction{
		{Name: "timestamp", Description: "ts", Options: []shortOption{{Name: "format", Flag: "--format"}}},
		{Name: "transcription/txt", Description: "transcribe", Options: []shortOption{{Name: "file", Flag: "--file", Required: true}}},
	}
	app, _ := newShortTower(t, actions)

	// Step 1: selecting the group entry opens the action list.
	app.switchToShortActions()
	if app.mode.Get() != modeShortActions {
		t.Fatalf("step1 mode = %v, want modeShortActions", app.mode.Get())
	}
	sel, ok := app.List.Selected()
	if !ok {
		t.Fatal("step1: no entry selected in action list")
	}
	if sel.Kind != kindShort {
		t.Errorf("step1: action list entry kind = %q, want %q", sel.Kind, kindShort)
	}

	// Step 2: selecting an action opens the editor.
	app.openShortEditor(Entry{ID: "timestamp", Kind: kindShort})
	if app.mode.Get() != modeShortEditor {
		t.Fatalf("step2 mode = %v, want modeShortEditor", app.mode.Get())
	}

	// Step 3: Escape from editor returns to the action list (not command).
	app.handleShortEditorKey(core.KeyEventData{Key: "Escape"})
	if app.mode.Get() != modeShortActions {
		t.Errorf("step3 mode = %v, want modeShortActions", app.mode.Get())
	}

	// Step 4: Escape from the action list returns to command mode.
	app.handleKeyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Escape"},
	})
	if app.mode.Get() != modeCommand {
		t.Errorf("step4 mode = %v, want modeCommand", app.mode.Get())
	}
}

func TestShortActionsFilter(t *testing.T) {
	actions := []shortAction{
		{Name: "timestamp", Description: "ts"},
		{Name: "transcription/txt", Description: "transcribe"},
	}
	app, _ := newShortTower(t, actions)
	app.switchToShortActions()

	// Type a filter; rebuildFiltered drives the list via onChanged normally,
	// here we call it directly to simulate the keystroke pipeline.
	app.Input.SetText("trans")
	app.rebuildFiltered()

	count := 0
	for i := 0; ; i++ {
		e, ok := app.List.EntryAtForTest(i)
		if !ok {
			break
		}
		if e.ID != "transcription/txt" {
			t.Errorf("unexpected entry after filter: %+v", e)
		}
		count++
	}
	if count != 1 {
		t.Errorf("filter result count = %d, want 1", count)
	}
}

func TestAutoOpenShortLandsOnActionList(t *testing.T) {
	actions := []shortAction{
		{Name: "timestamp", Description: "ts"},
		{Name: "transcription/txt", Description: "transcribe"},
	}
	sm := NewShortMode("/tmp/unused")
	sm.enumerate = func() ([]shortAction, error) { return actions, nil }

	app, err := New(Config{Modes: []Mode{sm}, AutoOpenShort: true})
	if err != nil {
		t.Fatalf("New error: %v", err)
	}
	if app.mode.Get() != modeShortActions {
		t.Errorf("mode = %v, want modeShortActions", app.mode.Get())
	}
	if _, ok := app.List.Selected(); !ok {
		t.Error("expected an entry selected in the action list")
	}
}

func TestAutoOpenShortNoShortModeStaysInCommand(t *testing.T) {
	// AutoOpenShort set but no ShortMode registered: must not crash, must
	// stay in command mode.
	app, err := New(Config{Modes: []Mode{&fakeInternalMode{}}, AutoOpenShort: true})
	if err != nil {
		t.Fatalf("New error: %v", err)
	}
	if app.mode.Get() != modeCommand {
		t.Errorf("mode = %v, want modeCommand", app.mode.Get())
	}
}
