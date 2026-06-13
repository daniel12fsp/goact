package app

import (
	"os"

	"toolkit/core"
	"toolkit/flex"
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
	Input      *SearchInput
	List       *ResultList
	modes      *ModeRegistry
	query      *signal.Signal[string]
	dirtyTick  *signal.Signal[int]
	rebuilding bool // re-entrancy guard for rebuildFiltered
}

// NewSearchTower creates a new search tower with the given modes.
func NewSearchTower(modes ...Mode) *SearchTower {
	t := &SearchTower{
		Input:     NewSearchInput("Type to search..."),
		List:      NewResultList(),
		modes:     NewModeRegistry(modes...),
		query:     signal.New(""),
		dirtyTick: signal.New(0),
	}

	// Wire input callbacks.
	t.Input.onChanged = func(q string) {
		t.query.Set(q)
		t.rebuildFiltered()
		t.markDirty()
	}
	t.Input.onKeyEvent = func(evt render.Event) {
		t.handleKeyEvent(evt)
	}

	// Wire list callbacks.
	t.List.onSelect = func(entry Entry) {
		//nolint:errcheck,gosec // non-critical: entry may not match any mode
		t.modes.Execute(entry)
	}
	t.List.onDirty = func() {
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

// Close releases resources.
func (t *SearchTower) Close() error { return nil }

// Render returns the UI tree for the current viewport.
func (t *SearchTower) Render(vp flex.Rect) *ui.Node {
	_ = t.dirtyTick.Get()
	listHeight := vp.Height - inputBarHeight
	if listHeight < 0 {
		listHeight = 0
	}
	t.List.Viewport.Set(flex.Rect{Width: vp.Width, Height: listHeight})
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
			ui.Child(t.Input),
		),

		// Results list
		ui.View([]ui.NodeChild{
			ui.Child(t.List),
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
		t.List.MoveSelection(-1)
	case "ArrowDown":
		t.List.MoveSelection(1)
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
	t.List.SetEntries(ranked)
}

// executeSelection runs the currently selected entry.
func (t *SearchTower) executeSelection() {
	entry, ok := t.List.Selected()
	if !ok {
		return
	}
	//nolint:errcheck,gosec // non-critical: entry may not match any mode
	t.modes.Execute(entry)
	os.Exit(0)
}
