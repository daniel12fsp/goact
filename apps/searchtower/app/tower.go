package app

import (
	"os/exec"
	"path/filepath"
	"strings"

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
	mode          towerMode
	lockedCommand Entry
	pathMode      *PathMode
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
		Input:     NewSearchInput("Type to search..."),
		List:      NewResultList(),
		modes:     NewModeRegistry(cfg.Modes...),
		query:     signal.New(""),
		dirtyTick: signal.New(0),
		mode:      modeCommand,
		pathMode:  pm,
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
	case "ArrowLeft":
		if t.mode == modePath {
			t.descendInto()
		}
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

	// Allow typing in path mode.
	t.Input.SetReadOnly(false)
	t.Input.SetPlaceholder("~")
	t.Input.SetText("")

	// Load path entries from HOME.
	entries, err := t.pathMode.LoadEntries(entry.ID, "")
	if err != nil {
		entries = nil
	}
	t.query.Set("")
	ranked := entriesToRanked(PrefixFilter("", entries))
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

// descendInto enters the selected folder in path mode.
func (t *App) descendInto() {
	if t.mode != modePath {
		return
	}
	entry, ok := t.List.Selected()
	if !ok {
		return
	}
	if !strings.HasSuffix(entry.Label, "/") {
		return // not a folder
	}
	// Build the new path and reload.
	newPath := filepath.Join(t.pathMode.CurrentDir(t.Input.Text()), entry.Label[:len(entry.Label)-1])
	t.Input.SetText(newPath + "/")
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
		// In path mode, resolve directory from input text.
		input := t.Input.Text()
		entries, err := t.pathMode.LoadEntries(t.lockedCommand.ID, input)
		if err != nil {
			return
		}
		ranked := entriesToRanked(PrefixFilter("", entries))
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
func entriesToRanked(entries []Entry) []RankedEntry {
	ranked := make([]RankedEntry, len(entries))
	for i, e := range entries {
		ranked[i] = RankedEntry{Entry: e}
	}
	return ranked
}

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
