package app

import (
	"os"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/signal"
	"toolkit/ui"
)

const (
	towerKey       = "search-tower"
	inputBarHeight = 50
)

// SearchTower is the main app component implementing AppDefinition.
type SearchTower struct {
	input      *SearchInput
	list       *ResultList
	modes      *ModeRegistry
	query      *signal.Signal[string]
	dirtyTick  *signal.Signal[int]
	rebuilding bool // re-entrancy guard for rebuildFiltered
}

// NewSearchTower creates a new search tower with the given modes.
func NewSearchTower(modes ...Mode) *SearchTower {
	t := &SearchTower{
		input:     NewSearchInput("Type to search..."),
		list:      NewResultList(400),
		modes:     NewModeRegistry(modes...),
		query:     signal.New(""),
		dirtyTick: signal.New(0),
	}

	// Wire input callbacks.
	t.input.onChanged = func(q string) {
		t.query.Set(q)
		t.rebuildFiltered()
		t.markDirty()
	}
	t.input.onKeyEvent = func(evt render.Event) {
		t.handleKeyEvent(evt)
	}

	// Wire list callbacks.
	t.list.onSelect = func(entry Entry) {
		//nolint:errcheck,gosec // non-critical: entry may not match any mode
		t.modes.Execute(entry)
	}
	t.list.onDirty = func() {
		t.markDirty()
	}

	// Initial load.
	t.rebuildFiltered()

	return t
}

// DefaultSize returns default window dimensions.
func (t *SearchTower) DefaultSize() (string, string) { return "600px", "600px" }

// WindowPlacement returns PlaceFloatingCentered for an undecorated floating popup.
func (t *SearchTower) WindowPlacement() core.WindowPlacement { return core.PlaceFloatingCentered }

// NodeIdentity returns the app identity for event routing.
func (t *SearchTower) NodeIdentity() string { return towerKey }

// TargetForRegion maps hit regions back to component identity.
func (t *SearchTower) TargetForRegion(r layout.HitRegion) render.InstanceKey {
	if r.InputBinding != nil && r.InputBinding == t.input.binding {
		return render.InstanceKey(t.input.NodeIdentity())
	}
	if r.InstanceKey == render.InstanceKey(listKey) {
		return render.InstanceKey(t.list.NodeIdentity())
	}
	return render.InstanceKey(towerKey)
}

// Close releases resources.
func (t *SearchTower) Close() error { return nil }

// Input returns the search input component.
func (t *SearchTower) Input() *SearchInput { return t.input }

// List returns the result list component.
func (t *SearchTower) List() *ResultList { return t.list }

// Render returns the UI tree for the current viewport.
func (t *SearchTower) Render(vp flex.Rect) *ui.Node {
	_ = t.dirtyTick.Get()
	listHeight := vp.Height - inputBarHeight
	if listHeight < 0 {
		listHeight = 0
	}
	t.list.SetViewHeight(listHeight)
	return ui.Col([]ui.Option{
		ui.JustifyContent(flex.JustifyFlexStart),
		ui.AlignItems(flex.AlignItemsStretch),
	},
		// Input bar area
		ui.Row([]ui.Option{
			ui.WithStyle(inputBar),
			ui.AlignItems(flex.AlignItemsCenter),
			ui.ItemHeight(inputBarHeight),
		},
			ui.Child(t.input),
		),

		// Results list
		ui.View([]ui.NodeChild{
			ui.Child(t.list),
		}, ui.WithStyle(listContainer), ui.Grow(1)),
	)
}

// handleKeyEvent processes keyboard events from the input OnKeyDown handler.
func (t *SearchTower) markDirty() {
	t.dirtyTick.Set(t.dirtyTick.Get() + 1)
}

func (t *SearchTower) handleKeyEvent(evt render.Event) {
	ce, ok := evt.(core.Event)
	if !ok || ce.Type != core.EventKeyDown {
		return
	}
	kd, ok := ce.Data.(core.KeyEventData)
	if !ok {
		return
	}

	// Skip keys that the input binding handles (text, backspace, cursor).
	// Only intercept navigation/action keys.
	switch kd.Key {
	case "Escape":
		os.Exit(0)
	case "Return", "KP_Enter":
		t.executeSelection()
	case "ArrowUp":
		t.list.MoveSelection(-1)
	case "ArrowDown":
		t.list.MoveSelection(1)
	}
}

// rebuildFiltered loads entries from all modes and re-filters.
func (t *SearchTower) rebuildFiltered() {
	if t.rebuilding {
		return
	}
	t.rebuilding = true
	defer func() { t.rebuilding = false }()

	entries, err := t.modes.Entries()
	if err != nil {
		return
	}
	query := t.query.Get()
	ranked := Filter(query, entries)
	t.list.SetEntries(ranked)
}

// executeSelection runs the currently selected entry.
func (t *SearchTower) executeSelection() {
	entry, ok := t.list.Selected()
	if !ok {
		return
	}
	//nolint:errcheck,gosec // non-critical: entry may not match any mode
	t.modes.Execute(entry)
	os.Exit(0)
}
