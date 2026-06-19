package app

import (
	"os/exec"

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

type towerMode int

const (
	modeCommand towerMode = iota
	modePath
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

	// Path mode state.
	mode             towerMode
	lockedCommand    Entry
	pathMode         *PathMode
	cacheUpdaterPath string
}

// New creates a search tower app.
func New(cfg Config) (*App, error) {
	history, err := NewPathHistory()
	if err != nil {
		return nil, err
	}
	pm, err := NewPathMode(history)
	if err != nil {
		return nil, err
	}

	t := &App{
		Input:            NewSearchInput("Type to search..."),
		List:             NewResultList(),
		modes:            NewModeRegistry(cfg.Modes...),
		query:            signal.New(""),
		dirtyTick:        signal.New(0),
		mode:             modeCommand,
		pathMode:         pm,
		cacheUpdaterPath: FindCacheUpdater(),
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
		switch t.mode {
		case modeCommand:
			//nolint:errcheck,gosec // non-critical: entry may not match any mode
			t.modes.Execute(entry)
			t.requestClose()
		case modePath:
			t.executePathSelection()
		}
	}
	t.List.onDirty = func() {
		t.markDirty()
	}

	// Initial load.
	t.rebuildFiltered()

	// Refresh file cache asynchronously on startup.
	if t.cacheUpdaterPath != "" {
		t.pathMode.RefreshCache(t.cacheUpdaterPath)
	}

	return t, nil
}

// DefaultSize returns default window dimensions.
func (t *App) DefaultSize() (string, string) { return "600px", "600px" }

// WindowPlacement returns PlaceFloatingCentered for an undecorated floating popup.
func (t *App) WindowPlacement() core.WindowPlacement { return core.PlaceFloatingCentered }

// NodeIdentity returns the app identity for event routing.
func (t *App) NodeIdentity() string { return towerKey }

// Close releases resources and persists state.
func (t *App) Close() error {
	// Refresh the file cache on exit.
	if t.cacheUpdaterPath != "" {
		//nolint:errcheck,gosec // best-effort cache refresh on exit
		exec.Command(t.cacheUpdaterPath, "update").Run()
	}
	//nolint:errcheck,gosec // best-effort history save on exit
	t.pathMode.history.Save()
	return nil
}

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

	barStyle := inputBar
	if t.mode == modePath {
		barStyle = inputDim
	}

	return ui.Col([]ui.Option{
		ui.JustifyContent(flex.JustifyFlexStart),
		ui.AlignItems(flex.AlignItemsStretch),
		ui.OnBlur(func(evt render.Event) { t.requestClose() }),
	},
		// Input bar area
		ui.Row([]ui.Option{
			ui.WithStyle(barStyle),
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

	switch kd.Key {
	case "Escape":
		if t.mode == modePath {
			t.switchToCommandMode()
		} else {
			t.requestClose()
		}
	case "Tab":
		t.handleTab()
	case "Return", "KP_Enter", "Enter":
		t.executeSelection()
	case "ArrowUp":
		t.List.MoveSelection(-1)
	case "ArrowDown":
		t.List.MoveSelection(1)
	}
}

func (t *App) handleTab() {
	switch t.mode {
	case modeCommand:
		t.switchToPathMode()
	case modePath:
		t.switchToCommandMode()
	}
}

func (t *App) switchToPathMode() {
	entry, ok := t.List.Selected()
	if !ok {
		return
	}
	t.lockedCommand = entry
	t.mode = modePath

	// Lock input.
	t.Input.SetReadOnly(true)
	t.Input.SetPlaceholder(entry.Label)

	// Load path entries.
	entries, err := t.pathMode.LoadEntries(entry.ID)
	if err != nil {
		entries = nil
	}
	t.query.Set("")
	ranked := Filter("", entries)
	t.List.SetEntries(ranked)

	t.markDirty()
}

func (t *App) switchToCommandMode() {
	t.mode = modeCommand
	t.lockedCommand = Entry{}

	t.Input.SetReadOnly(false)
	t.Input.SetPlaceholder("Type to search...")

	t.rebuildFiltered()
	t.markDirty()
}

// executePathSelection runs the locked command with the selected path.
func (t *App) executePathSelection() {
	pathEntry, ok := t.List.Selected()
	if !ok {
		return
	}

	// Save to history.
	t.pathMode.SaveHistory(t.lockedCommand.ID, pathEntry.Meta)

	// Execute: command + path.
	execStr := t.lockedCommand.Meta
	if pathEntry.Meta != "" {
		execStr = execStr + " " + pathEntry.Meta
	}

	cmd := exec.Command("sh", "-c", execStr)
	//nolint:errcheck // non-critical: Start is fire-and-forget
	_ = cmd.Start()
	t.requestClose()
}

// rebuildFiltered loads entries from all modes and re-filters.
func (t *App) rebuildFiltered() {
	if t.rebuilding {
		return
	}
	t.rebuilding = true
	defer func() { t.rebuilding = false }()

	if t.mode == modePath {
		// In path mode, filter the already-loaded path entries.
		entries, err := t.pathMode.LoadEntries(t.lockedCommand.ID)
		if err != nil {
			return
		}
		query := t.query.Get()
		ranked := Filter(query, entries)
		t.List.SetEntries(ranked)
		return
	}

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
	if t.mode == modePath {
		t.executePathSelection()
		return
	}

	entry, ok := t.List.Selected()
	if !ok {
		return
	}
	//nolint:errcheck,gosec // non-critical: entry may not match any mode
	t.modes.Execute(entry)
	t.requestClose()
}
