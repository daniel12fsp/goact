package app

import (
	"fmt"
	"math"
	"os/exec"
	"path/filepath"
	"strings"

	"toolkit/core"
	"toolkit/ferror"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/signal"
	"toolkit/ui"
)

const (
	towerKey            = "search-tower"
	inputBarHeight      = 76
	headerHeight        = 50
	footerHeight        = 46
	dividerHeight       = 1
	resultSectionHeight = 30
)

type towerMode int

const (
	modeCommand towerMode = iota
	modePath
	modeShortActions
	modeShortEditor
	modeShortOutput
)

// Config configures the search tower app.
type Config struct {
	Modes []Mode

	// AutoOpenShort opens the short action list on launch instead of the
	// default command-mode search. No-op when no ShortMode is registered.
	AutoOpenShort bool
}

// DefaultConfig returns the default search tower app configuration.
func DefaultConfig() Config {
	return Config{Modes: []Mode{NewDrunMode()}}
}

// App is the main app component implementing AppDefinition.
//
// Render-affecting state is held in signals so the framework's tracker drives
// re-rendering: any signal read during Render registers a dependency, and a
// later Set re-renders the app. Non-comparable collection state (shortOptions,
// shortValues, shortOutput) stays plain because it is always mutated together
// with a signal change (e.g. entering a mode) that already triggers a render.
type App struct {
	Input       *SearchInput
	List        *ResultList
	modes       *ModeRegistry
	query       *signal.Signal[string]
	rebuilding  bool // re-entrancy guard for rebuildFiltered
	requestStop func()

	// Path mode state.
	mode          *signal.Signal[towerMode]
	lockedCommand Entry
	pathMode      *PathMode

	// Short mode state.
	shortMode         *ShortMode
	shortAction       Entry
	shortOptions      []shortOption
	shortValues       map[string]string
	focusedOption     *signal.Signal[int]
	shortOutput       string
	shortError        *signal.Signal[string]
	shortOutputScroll *signal.Signal[int]

	// shortOutputVpH holds the last rendered viewport height so the key
	// handler can clamp scrolling without viewport access.
	shortOutputVpH float64

	// autoOpenShort opens the short action list on launch.
	autoOpenShort bool

	// clipboard copies calc results to the system clipboard on execute.
	clipboard clipboardWriter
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
		Input:             NewSearchInput("Type to search applications, files, or commands..."),
		List:              NewResultList(),
		modes:             NewModeRegistry(cfg.Modes...),
		query:             signal.New(""),
		mode:              signal.New(modeCommand),
		focusedOption:     signal.New(0),
		shortError:        signal.New(""),
		shortOutputScroll: signal.New(0),
		pathMode:          pm,
		autoOpenShort:     cfg.AutoOpenShort,
		clipboard:         newClipboardWriter(),
	}

	// Discover a ShortMode, if one was registered, so the tower can open
	// the parameter editor for short entries.
	for _, m := range cfg.Modes {
		if sm, ok := m.(*ShortMode); ok && sm != nil {
			t.shortMode = sm
			break
		}
	}
	// Wire input callbacks.
	t.Input.onChanged = func(q string) {
		t.query.Set(q)
		t.rebuildFiltered()
	}
	t.Input.onKeyEvent = func(evt render.Event) {
		t.handleKeyEvent(evt)
	}

	// Wire list callbacks.
	t.List.onSelect = func(entry Entry) {
		switch t.mode.Get() {
		case modeCommand:
			t.executeCommandEntry(entry)
		case modePath:
			t.executePathSelection()
		default:
			// Short editor/output views have no list selection.
		}
	}
	t.List.onNavigateUp = func() { t.navigateUp() }
	t.List.onNavigateInto = func() { t.navigateInto() }

	// Initial load.
	t.rebuildFiltered()

	// Optional launch-time shortcut: skip command mode and land directly
	// on the short action list. Only when a ShortMode is registered.
	if t.autoOpenShort && t.shortMode != nil {
		t.switchToShortActions()
	}

	return t, nil
}

// DefaultSize returns default window dimensions.
func (t *App) DefaultSize() (string, string) { return "640px", "590px" }

// WindowPlacement returns PlaceFloatingCentered for an undecorated floating popup.
func (t *App) WindowPlacement() core.WindowPlacement { return core.PlaceFloatingCentered }

// NodeIdentity returns the app identity for event routing.
func (t *App) NodeIdentity() string { return towerKey }

// Close releases resources and persists state.
func (t *App) Close() error {
	if err := t.pathMode.history.Save(); err != nil {
		core.EmitError("path history save", err)
	}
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
	mode := t.mode.Get()

	// Reserve the chrome (header + footer + dividers) and hand the
	// remaining area to the mode-specific content builder.
	contentHeight := vp.Height - headerHeight - footerHeight - 2*dividerHeight
	if contentHeight < 0 {
		contentHeight = 0
	}
	contentVp := flex.Rect{Width: vp.Width, Height: contentHeight}

	var content *ui.Node
	switch mode {
	case modeShortEditor:
		content = t.renderShortEditor(contentVp)
	case modeShortOutput:
		content = t.renderShortOutput(contentVp)
	default:
		// command/path/short-actions share the search bar + list layout.
		content = t.renderSearchContent(contentVp)
	}
	return t.renderChrome(content)
}

// renderChrome wraps mode content in a header breadcrumb + key-hint footer.
// OnBlur lives here so every mode shares one close-on-blur contract.
func (t *App) renderChrome(content *ui.Node) *ui.Node {
	header := ui.Row([]ui.Option{
		ui.WithStyle(headerBar),
		ui.ItemHeight(headerHeight),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.Gap(10),
	},
		ui.Row([]ui.Option{
			ui.WithStyle(headerKeycap),
			ui.ItemWidth(20),
			ui.ItemHeight(20),
			ui.AlignItems(flex.AlignItemsCenter),
			ui.JustifyContent(flex.JustifyCenter),
		}, commandKeycapIcon()),
		ui.Text(t.modeLabel(), ui.WithStyle(headerLabel)),
	)

	footerChildren := t.keyHintNodes()
	footerChildren = append(footerChildren,
		ui.Spacer(ui.Grow(1), ui.ItemHeight(1)),
		ui.Text(t.resultCountLabel(), ui.WithStyle(footerCountLabel)),
	)
	footer := ui.Row([]ui.Option{
		ui.WithStyle(footerBar),
		ui.ItemHeight(footerHeight),
		ui.AlignItems(flex.AlignItemsCenter),
	},
		footerChildren...,
	)

	return ui.Col([]ui.Option{
		ui.WithStyle(panelChrome),
		ui.JustifyContent(flex.JustifyFlexStart),
		ui.AlignItems(flex.AlignItemsStretch),
		ui.OnBlur(func(evt render.Event) { t.requestClose() }),
	},
		header,
		ui.Separator(ui.WithStyle(dividerStyle), ui.ItemHeight(dividerHeight)),
		content,
		ui.Separator(ui.WithStyle(dividerStyle), ui.ItemHeight(dividerHeight)),
		footer,
	)
}

// renderSearchContent renders the search input + result list shared by
// command, path, and short-actions modes.
func (t *App) renderSearchContent(vp flex.Rect) *ui.Node {
	listHeight := vp.Height - inputBarHeight
	if listHeight < 0 {
		listHeight = 0
	}
	resultViewportHeight := listHeight - resultSectionHeight
	if resultViewportHeight < 0 {
		resultViewportHeight = 0
	}
	t.List.Viewport.Set(flex.Rect{Width: vp.Width, Height: resultViewportHeight})
	t.List.SetShowIcons(t.mode.Get() != modePath)

	barStyle := inputBar
	if t.mode.Get() == modePath {
		barStyle = inputDim
	}

	return ui.Col([]ui.Option{
		ui.Grow(1),
		ui.JustifyContent(flex.JustifyFlexStart),
		ui.AlignItems(flex.AlignItemsStretch),
	},
		// Input bar area
		ui.Row([]ui.Option{
			ui.WithStyle(barStyle),
			ui.AlignItems(flex.AlignItemsCenter),
			ui.ItemHeight(inputBarHeight),
		},
			ui.Child(t.Input),
		),

		// Results section heading.
		ui.Row([]ui.Option{
			ui.WithStyle(listContainer),
			ui.ItemHeight(resultSectionHeight),
			ui.AlignItems(flex.AlignItemsCenter),
			ui.Gap(10),
		},
			ui.Text(t.sectionLabel(), ui.WithStyle(sectionLabelStyle)),
			ui.Separator(ui.WithStyle(sectionDivider), ui.Grow(1), ui.ItemHeight(1)),
		),

		// Results list.
		ui.View([]ui.NodeChild{
			ui.Child(t.List),
		}, ui.WithStyle(listContainer), ui.Grow(1)),
	)
}

// modeLabel returns the header breadcrumb text for the current mode.
func (t *App) modeLabel() string {
	switch t.mode.Get() {
	case modeCommand:
		return "COMMAND PALETTE"
	case modePath:
		name := t.lockedCommand.Label
		if name == "" {
			name = "command"
		}
		return "PATH > " + name
	case modeShortActions:
		return "SHORT ACTIONS"
	case modeShortEditor:
		return "EDIT > " + t.shortAction.ID
	case modeShortOutput:
		return "OUTPUT > " + t.shortAction.ID
	}
	return ""
}

func (t *App) sectionLabel() string {
	switch t.mode.Get() {
	case modePath:
		return "PATHS"
	case modeShortActions:
		return "SHORTCUTS"
	default:
		return "APPLICATIONS"
	}
}

func (t *App) resultCountLabel() string {
	if t.mode.Get() == modeShortEditor || t.mode.Get() == modeShortOutput {
		return ""
	}
	count := len(t.List.entries)
	if count == 1 {
		return "1 result"
	}
	return fmt.Sprintf("%d results", count)
}

const (
	keyHintEnter      = "enter"
	keyHintEsc        = "esc"
	keyHintActionBack = "back"
)

type keyHint struct {
	key    string
	action string
}

// keyHintNodes returns colored footer hint segments for the current mode's grammar.
func (t *App) keyHintNodes() []ui.NodeChild {
	hints := []keyHint{}
	switch t.mode.Get() {
	case modeCommand:
		hints = []keyHint{{keyHintEnter, "run"}, {"tab", "path"}, {keyHintEsc, "close"}}
	case modePath:
		hints = []keyHint{{keyHintEnter, "run"}, {"tab", "complete"}, {"left", "parent"}, {"right", "into"}, {keyHintEsc, keyHintActionBack}}
	case modeShortActions:
		hints = []keyHint{{keyHintEnter, "select"}, {keyHintEsc, keyHintActionBack}}
	case modeShortEditor:
		hints = []keyHint{{keyHintEnter, "submit"}, {"up/down", "field"}, {keyHintEsc, keyHintActionBack}}
	case modeShortOutput:
		hints = []keyHint{{keyHintEnter, "run"}, {"up/down", "scroll"}, {keyHintEsc, keyHintActionBack}}
	}
	return renderKeyHintNodes(hints)
}

func renderKeyHintNodes(hints []keyHint) []ui.NodeChild {
	children := make([]ui.NodeChild, 0, len(hints)*4)
	for i, hint := range hints {
		if i > 0 {
			children = append(children, ui.Spacer(ui.ItemWidth(12), ui.ItemHeight(1)))
		}
		children = append(children,
			ui.Text(hint.key, ui.WithStyle(footerKeyLabel), ui.ItemHeight(20)),
			ui.Spacer(ui.ItemWidth(6), ui.ItemHeight(1)),
			ui.Text(hint.action, ui.WithStyle(footerActionLabel)),
		)
	}
	return children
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
	mode := t.mode.Get()

	// Short editor and output views have their own key grammar.
	switch mode {
	case modeShortEditor:
		t.handleShortEditorKey(kd)
		return
	case modeShortOutput:
		t.handleShortOutputKey(kd)
		return
	default:
		// command/path: fall through to the shared key grammar below.
	}

	switch kd.Key {
	case "Escape":
		if mode == modePath || mode == modeShortActions {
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
		if mode == modePath {
			t.navigateUp()
		}
	case "ArrowRight":
		switch mode {
		case modeCommand:
			t.switchToPathMode()
		case modePath:
			t.navigateInto()
		case modeShortActions, modeShortEditor, modeShortOutput:
			return
		}
	}
}

// handleShortEditorKey handles keys while editing short parameters.
// Enter submits the form; ArrowUp/Down move field focus (wrapping);
// Escape returns to the short action list (the drill-in level above
// the editor). Tab is intentionally unused so the keyboard grammar
// matches the rest of the tower, where ArrowUp/Down always moves the
// selection.
func (t *App) handleShortEditorKey(kd core.KeyEventData) {
	switch kd.Key {
	case "Escape":
		t.switchToShortActions()
	case "ArrowUp":
		if len(t.shortOptions) == 0 {
			return
		}
		cur := t.focusedOption.Get()
		t.focusedOption.Set((cur - 1 + len(t.shortOptions)) % len(t.shortOptions))
	case "ArrowDown":
		if len(t.shortOptions) == 0 {
			return
		}
		cur := t.focusedOption.Get()
		t.focusedOption.Set((cur + 1) % len(t.shortOptions))
	case "Return", "KP_Enter", "Enter":
		t.submitShortForm()
	}
}

// handleShortOutputKey handles keys while viewing dry-run output.
// Enter runs for real; ArrowUp/Down scroll the output; Escape returns
// to the editor.
func (t *App) handleShortOutputKey(kd core.KeyEventData) {
	switch kd.Key {
	case "Escape":
		t.backToShortEditor()
	case "ArrowUp":
		t.scrollShortOutput(-scrollWheelRows)
	case "ArrowDown":
		t.scrollShortOutput(scrollWheelRows)
	case "Return", "KP_Enter", "Enter":
		t.runShortForReal()
	}
}

// scrollShortOutput moves the dry-run output view by delta lines, clamped
// to valid bounds. No-op at the bounds so the scroll signal is not set needlessly.
func (t *App) scrollShortOutput(delta int) {
	total := len(joinShortLines(t.shortOutput))
	visible := shortOutputVisibleRows(t.shortOutputVpH)
	cur := t.shortOutputScroll.Get()
	next := clampShortOutputOffset(cur+delta, total, visible)
	if next == cur {
		return
	}
	t.shortOutputScroll.Set(next)
}

func (t *App) handleTab() {
	switch t.mode.Get() {
	case modeCommand:
		t.switchToPathMode()
	case modePath:
		t.handlePathCompletion()
	default:
		// Short editor handles Tab in handleShortEditorKey.
	}
}

func (t *App) handlePathCompletion() {
	input := t.Input.Text()
	result, err := t.pathMode.Complete(input)
	if err != nil {
		return
	}
	if !result.Changed && len(result.Matches) == 0 {
		return
	}
	if result.Changed {
		t.Input.SetText(result.Completed)
	}
	// Rebuild the filtered list so the user sees the matches.
	t.rebuildFiltered()
}

func (t *App) switchToPathMode() {
	entry, ok := t.List.Selected()
	if !ok {
		return
	}
	t.lockedCommand = entry
	t.mode.Set(modePath)

	// Allow typing in path mode.
	t.Input.SetReadOnly(false)
	t.Input.SetPlaceholder("~/")
	t.Input.SetText("~/")

	// Load path entries through the shared path filtering path so initial
	// history rows get the same badges/ranking as rows after typing.
	t.query.Set("")
	t.rebuildFiltered()
}

func (t *App) switchToCommandMode() {
	t.mode.Set(modeCommand)
	t.lockedCommand = Entry{}

	t.Input.SetReadOnly(false)
	t.Input.SetPlaceholder("Type to search...")

	t.rebuildFiltered()
}

// switchToShortActions opens the drill-in list of short actions.
// Called when the user selects the short group entry.
func (t *App) switchToShortActions() {
	if t.shortMode == nil {
		return
	}
	t.mode.Set(modeShortActions)
	t.Input.SetReadOnly(false)
	t.Input.SetPlaceholder("Filter short actions...")
	t.Input.SetText("")
	t.List.SetEntries(Filter("", t.shortMode.actionEntries()))
}

// navigateInto enters the selected folder in path mode.
func (t *App) navigateInto() {
	if t.mode.Get() != modePath {
		return
	}
	entry, ok := t.List.Selected()
	if !ok {
		return
	}
	// Directory check: label has trailing "/" (os.ReadDir entries) or
	// ID has trailing "/" (history entries from pathToEntry).
	if !strings.HasSuffix(entry.Label, "/") && !strings.HasSuffix(entry.ID, "/") {
		return // not a folder
	}
	// Use ID (full path, strip trailing "/") as the new directory.
	d := strings.TrimSuffix(entry.ID, "/")
	t.Input.SetText(shorten(d + "/"))
	t.rebuildFiltered()
}

// navigateUp goes to the parent directory in path mode.
func (t *App) navigateUp() {
	if t.mode.Get() != modePath {
		return
	}
	parent := filepath.Dir(t.pathMode.CurrentDir(t.Input.Text()))
	t.Input.SetText(shorten(parent))
	t.rebuildFiltered()
}

// executePathSelection runs the locked command with the selected path.
func (t *App) executePathSelection() {
	pathEntry, ok := t.List.Selected()
	if !ok {
		return
	}

	// Save to history. ID holds the full path; strip trailing "/" for dirs.
	path := strings.TrimSuffix(pathEntry.ID, "/")
	t.pathMode.SaveHistory(t.lockedCommand.ID, path)

	// Execute: command + path.
	execStr := t.lockedCommand.Meta
	if path != "" {
		execStr = execStr + " " + path
	}

	cmd := exec.Command("sh", "-c", execStr)
	if err := cmd.Start(); err != nil {
		core.EmitError("command start", err)
	}
	t.requestClose()
}

// rebuildFiltered loads entries from all modes and re-filters.
func (t *App) rebuildFiltered() {
	if t.rebuilding {
		return
	}
	t.rebuilding = true
	defer func() { t.rebuilding = false }()

	if t.mode.Get() == modePath {
		// In path mode, resolve directory from input text, apply fuzzy filter.
		input := t.Input.Text()
		entries, err := t.pathMode.LoadEntries(t.lockedCommand.ID, input)
		if err != nil {
			return
		}
		dir, prefix, err := parseInput(input)
		if err != nil {
			// parseInput only fails on malformed input; path-mode input is
			// validated upstream before rebuild, so this is unreachable in
			// practice. Emit rather than swallow.
			core.EmitError("path parseInput", err)
			return
		}
		historyScope := pathHistoryScope(dir, prefix)

		// Split raw entries into history and directory entries.
		historyIDs := make(map[string]bool)
		for _, p := range t.pathMode.history.Get(t.lockedCommand.ID) {
			if id := normalizePathID(p); id != "" {
				historyIDs[id] = true
			}
		}
		var histEntries, dirEntries []Entry
		for _, e := range entries {
			id := normalizePathID(e.ID)
			if historyIDs[id] {
				// History must be inside the typed path scope, not just inside
				// the parent directory that was read for ordinary entries.
				if historyEntryInScope(id, dir, historyScope) {
					e.Badge = "history"
					histEntries = append(histEntries, e)
				}
			} else {
				dirEntries = append(dirEntries, e)
			}
		}

		// Filter directory entries and history entries by prefix.
		dirRanked := Filter(prefix, dirEntries)
		histRanked := Filter(prefix, histEntries)

		// Prepend history entries with max score so they stay on top.
		ranked := make([]RankedEntry, 0, len(histRanked)+len(dirRanked))
		for _, e := range histRanked {
			e.Score = math.MaxInt
			ranked = append(ranked, e)
		}
		ranked = append(ranked, dirRanked...)
		t.List.SetEntries(dedupeRankedByPath(ranked))
		return
	}

	if t.mode.Get() == modeShortActions {
		entries := t.shortMode.actionEntries()
		query := t.Input.Text()
		t.List.SetEntries(Filter(query, entries))
		return
	}

	entries, err := t.modes.Entries()
	if err != nil {
		return
	}
	query := t.query.Get()
	ranked := Filter(query, entries)

	// Prepend an arithmetic result when the query is a valid expression so
	// the answer is always the first list item.
	if result, ok := tryEvaluate(query); ok {
		expr := strings.TrimSpace(query)
		calc := RankedEntry{
			Entry: Entry{
				ID:    "calc:" + expr,
				Label: expr,
				Meta:  result,
				Kind:  kindCalc,
				Badge: "result",
			},
			Score: math.MaxInt,
		}
		ranked = append([]RankedEntry{calc}, ranked...)
	}

	t.List.SetEntries(ranked)
}

func historyEntryInScope(path, currentDir, scope string) bool {
	path = normalizePathID(path)
	cur := normalizePathID(currentDir)
	if path == "" || path == cur {
		return false
	}
	if isUnderDir(path, scope) {
		return true
	}
	// Also include direct children of the browsed directory, so
	// fuzzy-filtering can match them by leaf name even when the
	// typed prefix doesn't form a real subdirectory yet.
	return normalizePathID(filepath.Dir(path)) == cur
}

func pathHistoryScope(dir, prefix string) string {
	dir = normalizePathID(dir)
	if prefix == "" {
		return dir
	}
	return normalizePathID(filepath.Join(dir, prefix))
}

func dedupeRankedByPath(entries []RankedEntry) []RankedEntry {
	seen := make(map[string]bool, len(entries))
	result := make([]RankedEntry, 0, len(entries))
	for _, e := range entries {
		id := normalizePathID(e.ID)
		if id == "" {
			id = e.Label
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		result = append(result, e)
	}
	return result
}

// isUnderDir returns true if path is inside dir (equal or dir + separator prefix).
func isUnderDir(path, dir string) bool {
	path = normalizePathID(path)
	dir = normalizePathID(dir)
	if path == "" || dir == "" {
		return false
	}
	if path == dir {
		return true
	}
	p := dir + string(filepath.Separator)
	return strings.HasPrefix(path, p)
}

func (t *App) executeSelection() {
	if t.mode.Get() == modePath {
		t.executePathSelection()
		return
	}

	entry, ok := t.List.Selected()
	if !ok {
		return
	}

	// Short group entry drills into the action list; short action entries
	// open the parameter editor.
	if entry.Kind == kindShortGroup {
		t.switchToShortActions()
		return
	}
	if entry.Kind == kindShort {
		t.openShortEditor(entry)
		return
	}

	t.executeCommandEntry(entry)
}

// executeCommandEntry runs the action for a command-mode entry. A calculator
// result copies its value to the clipboard; every other entry delegates to
// the registered modes. The tower closes afterwards either way.
func (t *App) executeCommandEntry(entry Entry) {
	if entry.Kind == kindCalc {
		t.copyCalcResult(entry.Meta)
		t.requestClose()
		return
	}
	if err := t.modes.Execute(entry); err != nil {
		core.EmitError("searchtower command execute", &ferror.FrameError{
			Op:       "execute command entry",
			Cause:    err,
			Input:    entry.ID,
			Severity: ferror.SevWarn,
			Source:   sourceName,
		})
	}
	t.requestClose()
}

// copyCalcResult writes result to the clipboard. A nil adapter or write error
// emits a diagnostic but never panics; the tower still closes.
func (t *App) copyCalcResult(result string) {
	if t.clipboard == nil {
		return
	}
	if err := t.clipboard.WriteText(result); err != nil {
		core.EmitError("searchtower clipboard copy", &ferror.FrameError{
			Op:       "write clipboard",
			Cause:    err,
			Input:    result,
			Severity: ferror.SevWarn,
			Source:   sourceName,
		})
	}
}
