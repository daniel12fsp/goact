package app

import (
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

// Config configures the search tower app.
type Config struct {
	Modes []Mode
}

// DefaultConfig returns the default search tower app configuration.
func DefaultConfig() Config {
	return Config{Modes: []Mode{NewDrunMode()}}
}

// App is the main app component implementing AppDefinition.
type App struct {
	Input       *SearchInput
	List        *ResultList
	modes       *ModeRegistry
	query       *signal.Signal[string]
	dirtyTick   *signal.Signal[int]
	rebuilding  bool // re-entrancy guard for rebuildFiltered
	requestStop func()
}

// New creates a search tower app.
func New(cfg Config) (*App, error) {
	t := &App{
		Input:     NewSearchInput("Type to search..."),
		List:      NewResultList(),
		modes:     NewModeRegistry(cfg.Modes...),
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
		t.requestClose()
	}
	t.List.onDirty = func() {
		t.markDirty()
	}

	// Initial load.
	t.rebuildFiltered()

	return t, nil
}

// DefaultSize returns default window dimensions.
func (t *App) DefaultSize() (string, string) { return "600px", "600px" }

// WindowPlacement returns PlaceFloatingCentered for an undecorated floating popup.
func (t *App) WindowPlacement() core.WindowPlacement { return core.PlaceFloatingCentered }

// NodeIdentity returns the app identity for event routing.
func (t *App) NodeIdentity() string { return towerKey }

// Close releases resources.
func (t *App) Close() error { return nil }

// SetRequestClose receives the framework runtime close callback.
func (t *App) SetRequestClose(fn func()) { t.requestStop = fn }

func (t *App) requestClose() {
	if t.requestStop != nil {
		t.requestStop()
	}
}

// Render returns the UI tree for the current viewport.
func (t *App) Render(vp flex.Rect) *ui.Node {
	_ = t.dirtyTick.Get()
	listHeight := vp.Height - inputBarHeight
	if listHeight < 0 {
		listHeight = 0
	}
	t.List.Viewport.Set(flex.Rect{Width: vp.Width, Height: listHeight})
	return ui.Col([]ui.Option{
		ui.JustifyContent(flex.JustifyFlexStart),
		ui.AlignItems(flex.AlignItemsStretch),
		ui.OnBlur(func(evt render.Event) { t.requestClose() }),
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
func (t *App) markDirty() {
	t.dirtyTick.Set(t.dirtyTick.Get() + 1)
}

func (t *App) handleKeyEvent(evt render.Event) {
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
		t.requestClose()
	case "Return", "KP_Enter", "Enter":
		t.executeSelection()
	case "ArrowUp":
		t.List.MoveSelection(-1)
	case "ArrowDown":
		t.List.MoveSelection(1)
	}
}

// rebuildFiltered loads entries from all modes and re-filters.
func (t *App) rebuildFiltered() {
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
func (t *App) executeSelection() {
	entry, ok := t.List.Selected()
	if !ok {
		return
	}
	//nolint:errcheck,gosec // non-critical: entry may not match any mode
	t.modes.Execute(entry)
	t.requestClose()
}
