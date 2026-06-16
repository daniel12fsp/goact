package app

import (
	"fmt"
	"os"
	"path/filepath"

	"toolkit/components"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/signal"
	"toolkit/styles"
	"toolkit/ui"
)

// bufferSnapshot captures the mutable diff state for undo/redo.
type bufferSnapshot struct {
	leftLines    []string
	rightLines   []string
	result       *DiffResult
	offset       int
	selectedLine int
}

// FileInfo holds file metadata for the file picker tree.
type FileInfo struct {
	Name  string
	Path  string
	IsDir bool
}

// MeldView represents the current screen view.
type MeldView string

const (
	MeldViewPicker MeldView = "picker"
	MeldViewDiff   MeldView = "diff"
)

// Config configures the difftool app.
type Config struct {
	RootPath  string
	LeftPath  string
	RightPath string
	Result    *DiffResult
}

// DefaultConfig returns the default difftool app configuration.
func DefaultConfig() Config { return Config{RootPath: "."} }

// App is the top-level AppDefinition for the difftool.
type App struct {
	// --- diff view fields (populated on transition) ---
	engine       DiffEngine
	result       *DiffResult
	leftBuffer   []string
	rightBuffer  []string
	offset       *signal.Signal[int]
	selectedLine *signal.Signal[int]
	dirty        *signal.Signal[int]
	viewport     flex.Rect
	viewportH    int

	undoStack []bufferSnapshot
	redoStack []bufferSnapshot

	diffView *DiffView

	// --- picker view fields ---
	view            *signal.Signal[MeldView]
	leftPath        *signal.Signal[string]
	rightPath       *signal.Signal[string]
	confirmVisible  *signal.Signal[bool]
	leftTreeState   *components.TreeViewState[FileInfo]
	rightTreeState  *components.TreeViewState[FileInfo]
	activeTreeState *components.TreeViewState[FileInfo] // which tree receives nav events
	rootPath        string
}

// New creates a difftool app.
func New(cfg Config) (*App, error) {
	if cfg.Result != nil {
		return newWithResult(cfg.Result), nil
	}
	if cfg.LeftPath != "" || cfg.RightPath != "" {
		if cfg.LeftPath == "" || cfg.RightPath == "" {
			return nil, fmt.Errorf("difftool config: left and right paths must both be set")
		}
		return newFromFiles(cfg.LeftPath, cfg.RightPath)
	}
	rootPath := cfg.RootPath
	if rootPath == "" {
		rootPath = "."
	}
	return newPicker(rootPath), nil
}

func newFromFiles(leftPath, rightPath string) (*App, error) {
	engine := NewDiffEngine()
	result, err := engine.Diff(leftPath, rightPath)
	if err != nil {
		return nil, fmt.Errorf("diff: %w", err)
	}

	leftLines, err := readLines(leftPath)
	if err != nil {
		return nil, fmt.Errorf("read left: %w", err)
	}
	rightLines, err := readLines(rightPath)
	if err != nil {
		return nil, fmt.Errorf("read right: %w", err)
	}

	m := &App{
		engine:       engine,
		result:       result,
		leftBuffer:   leftLines,
		rightBuffer:  rightLines,
		offset:       signal.New(0),
		selectedLine: signal.New(result.FirstChunkLine(0)),
		dirty:        signal.New(0),
		view:         signal.New(MeldViewDiff),
	}
	m.diffView = NewDiffView(
		result,
		m.offset, m.selectedLine,
		m.mergeLineLR, m.mergeLineRL,
		m.handleDiffKey,
		m.scrollDown, m.scrollUp,
	)
	return m, nil
}

func newPicker(rootPath string) *App {
	view := signal.New(MeldViewPicker)
	leftPath := signal.New("")
	rightPath := signal.New("")
	confirmVisible := signal.New(false)

	m := &App{
		view:           view,
		leftPath:       leftPath,
		rightPath:      rightPath,
		confirmVisible: confirmVisible,
		dirty:          signal.New(0),
		offset:         signal.New(0),
		selectedLine:   signal.New(0),
		rootPath:       rootPath,
	}

	fi := FileInfo{Name: rootPath, Path: rootPath, IsDir: true}

	_, m.leftTreeState = components.TreeView(components.TreeViewConfig[FileInfo]{
		RenderFn: m.renderFileNode("L"),
		LoadFn:   m.loadDirectory,
	})
	m.leftTreeState.SetData([]*components.TreeNode[FileInfo]{{ID: rootPath, Data: fi}})
	m.leftTreeState.SetSelected([]string{rootPath})
	m.leftTreeState.SetDirtyCallback(func() { m.markDirty() })

	_, m.rightTreeState = components.TreeView(components.TreeViewConfig[FileInfo]{
		RenderFn: m.renderFileNode("R"),
		LoadFn:   m.loadDirectory,
	})
	m.rightTreeState.SetData([]*components.TreeNode[FileInfo]{{ID: rootPath, Data: fi}})
	m.rightTreeState.SetSelected([]string{rootPath})
	m.rightTreeState.SetDirtyCallback(func() { m.markDirty() })

	m.activeTreeState = m.leftTreeState

	return m
}

func newWithResult(result *DiffResult) *App {
	m := &App{
		engine:       NewDiffEngine(),
		result:       result,
		leftBuffer:   nil,
		rightBuffer:  nil,
		offset:       signal.New(0),
		selectedLine: signal.New(result.FirstChunkLine(0)),
		dirty:        signal.New(0),
		view:         signal.New(MeldViewDiff),
	}
	m.diffView = NewDiffView(
		result,
		m.offset, m.selectedLine,
		m.mergeLineLR, m.mergeLineRL,
		m.handleDiffKey,
		m.scrollDown, m.scrollUp,
	)
	return m
}

// DefaultSize returns the preferred 16:9 dimensions.
func (m *App) DefaultSize() (string, string) {
	return "1280px", "720px"
}

// NodeIdentity returns the stable instance key for event routing.
func (m *App) NodeIdentity() string {
	return "meld"
}

// Render returns the current UI node tree.
func (m *App) Render(vp flex.Rect) *ui.Node {
	m.viewport = vp
	m.viewportH = int(vp.Height)

	if m.view.Get() == MeldViewPicker {
		return m.renderPicker(vp)
	}

	_ = m.offset.Get()
	_ = m.selectedLine.Get()
	_ = m.dirty.Get()

	if m.diffView != nil {
		m.diffView.Viewport.Set(vp)
		return ui.Col([]ui.Option{
			ui.WithStyle(ui.NewStyle(ui.Background(ui.RGB(appBgR, appBgG, appBgB)))),
			ui.ItemWidth(vp.Width),
			ui.ItemHeight(vp.Height),
			ui.OnScrollDown(m.scrollDown),
			ui.OnScrollUp(m.scrollUp),
		}, renderHeader(m.result), ui.Child(m.diffView), renderFooter())
	}
	return nil
}

// handleDiffKey processes keyboard events for the diff view.
func (m *App) handleDiffKey(evt render.Event) {
	ce, ok := evt.(core.Event)
	if !ok || ce.Type != core.EventKeyDown {
		return
	}
	data, ok := ce.Data.(core.KeyEventData)
	if !ok {
		return
	}
	fmt.Fprintf(os.Stderr, "[meld] handleDiffKey key=%q rune=%c mod=0x%x undo=%d redo=%d\n",
		data.Key, data.Rune, data.Modifiers, len(m.undoStack), len(m.redoStack))
	// Ctrl+Z / Ctrl+Y undo/redo.
	if data.Modifiers&core.CtrlMask != 0 {
		switch data.Key {
		case "z":
			m.undo()
			return
		case "y":
			m.redo()
			return
		}
	}
	// Alt+ArrowRight/Left: merge selected chunk.
	if data.Modifiers&core.AltMask != 0 {
		switch data.Key {
		case "ArrowRight":
			m.mergeAndAdvance(mergeLR)
			return
		case "ArrowLeft":
			m.mergeAndAdvance(mergeRL)
			return
		}
	}
	switch data.Key {
	case "Escape":
		if m.rootPath != "" {
			m.view.Set(MeldViewPicker)
			m.markDirty()
		}
	case "PageDown":
		m.scrollBy(m.visibleLines())
	case "PageUp":
		m.scrollBy(-m.visibleLines())
	case "Tab", "ArrowRight", "ArrowDown":
		m.selectNextChunk()
	case "ArrowLeft", "ArrowUp":
		m.selectPrevChunk()
	}
}

func (m *App) scrollDown() { m.scrollBy(1) }
func (m *App) scrollUp()   { m.scrollBy(-1) }

func (m *App) scrollBy(delta int) {
	m.setScrollOffset(m.offset.Get() + delta)
}

func (m *App) setScrollOffset(offset int) {
	lines := m.result.Lines
	visible := m.visibleLines()
	maxOff := len(lines) - visible
	if maxOff < 0 {
		maxOff = 0
	}
	if offset < 0 {
		offset = 0
	}
	if offset > maxOff {
		offset = maxOff
	}
	m.offset.Set(offset)
}

func (m *App) visibleLines() int {
	bodyH := m.viewportH - int(headerHeight) - int(footerHeight)
	if bodyH < 1 {
		return 1
	}
	v := bodyH / int(diffLineHeight)
	if v < 1 {
		return 1
	}
	return v
}

type mergeDirection int

const (
	mergeLR mergeDirection = iota
	mergeRL
)

// pushUndo saves the current buffer state onto the undo stack (before a merge).
func (m *App) pushUndo() {
	snap := bufferSnapshot{
		leftLines:    copyStringSlice(m.leftBuffer),
		rightLines:   copyStringSlice(m.rightBuffer),
		result:       cloneDiffResult(m.result),
		offset:       m.offset.Get(),
		selectedLine: m.selectedLine.Get(),
	}
	m.undoStack = append(m.undoStack, snap)
	m.redoStack = m.redoStack[:0]
	fmt.Fprintf(os.Stderr, "[meld] pushUndo undo=%d redo=%d left_lines=%d right_lines=%d\n",
		len(m.undoStack), len(m.redoStack), len(snap.leftLines), len(snap.rightLines))
}

// restoreSnapshot pops from src stack, pushes current state onto dst stack,
// and restores the popped snapshot. Both undo and redo delegate here.
func (m *App) restoreSnapshot(label string, src, dst *[]bufferSnapshot) {
	fmt.Fprintf(os.Stderr, "[meld] %s ENTER undo=%d redo=%d\n", label, len(m.undoStack), len(m.redoStack))
	if len(*src) == 0 {
		fmt.Fprintf(os.Stderr, "[meld] %s SKIP empty stack\n", label)
		return
	}
	// Push current state to dst stack.
	*dst = append(*dst, bufferSnapshot{
		leftLines:    copyStringSlice(m.leftBuffer),
		rightLines:   copyStringSlice(m.rightBuffer),
		result:       cloneDiffResult(m.result),
		offset:       m.offset.Get(),
		selectedLine: m.selectedLine.Get(),
	})
	// Pop from src and restore.
	snap := (*src)[len(*src)-1]
	*src = (*src)[:len(*src)-1]
	m.leftBuffer = snap.leftLines
	m.rightBuffer = snap.rightLines
	m.result = snap.result
	m.offset.Set(snap.offset)
	m.selectedLine.Set(snap.selectedLine)
	m.recomputeDiff()
	fmt.Fprintf(os.Stderr, "[meld] %s EXIT undo=%d redo=%d left_lines=%d right_lines=%d\n",
		label, len(m.undoStack), len(m.redoStack), len(m.leftBuffer), len(m.rightBuffer))
}

// undo pops the last snapshot from the undo stack, pushes the current state
// onto the redo stack, and restores the snapshot.
func (m *App) undo() {
	m.restoreSnapshot("undo", &m.undoStack, &m.redoStack)
}

// redo pops the last snapshot from the redo stack, pushes the current state
// onto the undo stack, and restores the snapshot.
func (m *App) redo() {
	m.restoreSnapshot("redo", &m.redoStack, &m.undoStack)
}

// mergeLine merges a single diff line in the given direction.
func (m *App) mergeLine(lineIdx int, dir mergeDirection) {
	if m.leftBuffer == nil || m.rightBuffer == nil {
		return
	}
	lines := m.result.Lines
	if lineIdx < 0 || lineIdx >= len(lines) {
		return
	}
	m.pushUndo()
	line := lines[lineIdx]

	switch {
	case dir == mergeLR && line.Op == DiffModified:
		if line.RightLineNo > 0 && line.RightLineNo-1 < len(m.rightBuffer) {
			m.rightBuffer[line.RightLineNo-1] = preserveNewline(line.LeftText, m.rightBuffer[line.RightLineNo-1])
		}
	case dir == mergeRL && line.Op == DiffModified:
		if line.LeftLineNo > 0 && line.LeftLineNo-1 < len(m.leftBuffer) {
			m.leftBuffer[line.LeftLineNo-1] = preserveNewline(line.RightText, m.leftBuffer[line.LeftLineNo-1])
		}
	case dir == mergeLR && line.Op == DiffRemoved:
		pos := insertPositionForRemoved(lines, lineIdx)
		text := line.LeftText
		if needsNewlineForMerge(m.rightBuffer, pos) {
			text += "\n"
		}
		m.rightBuffer = append(m.rightBuffer[:pos], append([]string{text}, m.rightBuffer[pos:]...)...)
	case dir == mergeRL && line.Op == DiffAdded:
		pos := insertPositionForAdded(lines, lineIdx)
		text := line.RightText
		if needsNewlineForMerge(m.leftBuffer, pos) {
			text += "\n"
		}
		m.leftBuffer = append(m.leftBuffer[:pos], append([]string{text}, m.leftBuffer[pos:]...)...)
	}
	m.recomputeDiff()
}

func (m *App) mergeLineLR(lineIdx int) { m.mergeLine(lineIdx, mergeLR) }
func (m *App) mergeLineRL(lineIdx int) { m.mergeLine(lineIdx, mergeRL) }

// mergeAndAdvance merges the selected diff chunk in the given direction,
// then moves selection to the next chunk.
func (m *App) mergeAndAdvance(dir mergeDirection) {
	idx := m.selectedLine.Get()
	lines := m.result.Lines
	if idx < 0 || idx >= len(lines) {
		return
	}
	m.mergeLine(idx, dir)
	// Move selection to next chunk after merge.
	next := m.result.NextChunkLine(idx)
	m.selectedLine.Set(next)
	m.ensureVisible(next)
}

// selectNextChunk moves selectedLine to the next diff chunk (first non-context
// line after the current selection). Wraps to first chunk.
func (m *App) selectNextChunk() {
	idx := m.selectedLine.Get()
	next := m.result.NextChunkLine(idx)
	if next == idx {
		// No more chunks ahead: wrap to first.
		next = m.result.FirstChunkLine(0)
	}
	m.selectedLine.Set(next)
	m.ensureVisible(next)
}

// selectPrevChunk moves selectedLine to the previous diff chunk (first non-context
// line before the current selection). Wraps to last chunk.
func (m *App) selectPrevChunk() {
	idx := m.selectedLine.Get()
	prev := m.result.PrevChunkLine(idx)
	if prev == idx {
		// No more chunks behind: wrap to last.
		prev = m.result.LastChunkLine(len(m.result.Lines) - 1)
	}
	m.selectedLine.Set(prev)
	m.ensureVisible(prev)
}

// ensureVisible scrolls the viewport so lineIdx is visible.
func (m *App) ensureVisible(lineIdx int) {
	off := m.offset.Get()
	vis := m.visibleLines()
	if lineIdx < off {
		m.offset.Set(lineIdx)
	} else if lineIdx >= off+vis {
		m.offset.Set(lineIdx - vis + 1)
	}
}

func (m *App) recomputeDiff() {
	if m.leftBuffer == nil || m.rightBuffer == nil {
		return
	}
	result, err := m.engine.DiffBuffers(m.leftBuffer, m.rightBuffer)
	if err != nil {
		return
	}
	m.result = result
	m.diffView.SetResult(result)
	m.dirty.Set(m.dirty.Get() + 1)

	// Clamp offset and selection if they exceed new line count.
	visible := m.visibleLines()
	maxOff := len(result.Lines) - visible
	if maxOff < 0 {
		maxOff = 0
	}
	if off := m.offset.Get(); off > maxOff {
		m.offset.Set(maxOff)
	}
	if sel := m.selectedLine.Get(); sel >= len(result.Lines) {
		if len(result.Lines) > 0 {
			m.selectedLine.Set(len(result.Lines) - 1)
		} else {
			m.selectedLine.Set(0)
		}
	}
}

// copyStringSlice returns a shallow copy of s.
func copyStringSlice(s []string) []string {
	if s == nil {
		return nil
	}
	cpy := make([]string, len(s))
	copy(cpy, s)
	return cpy
}

// cloneDiffResult returns a deep copy of r.
func cloneDiffResult(r *DiffResult) *DiffResult {
	if r == nil {
		return nil
	}
	lines := make([]DiffLine, len(r.Lines))
	copy(lines, r.Lines)
	// Deep-copy span slices since they may be shared.
	for i := range r.Lines {
		if r.Lines[i].LeftSpans != nil {
			lines[i].LeftSpans = make([]ModifiedSpan, len(r.Lines[i].LeftSpans))
			copy(lines[i].LeftSpans, r.Lines[i].LeftSpans)
		}
		if r.Lines[i].RightSpans != nil {
			lines[i].RightSpans = make([]ModifiedSpan, len(r.Lines[i].RightSpans))
			copy(lines[i].RightSpans, r.Lines[i].RightSpans)
		}
	}
	return &DiffResult{
		LeftFile:  r.LeftFile,
		RightFile: r.RightFile,
		Lines:     lines,
		Status:    r.Status,
	}
}

// UndoDepth returns the number of undo stack entries (for testing).
func (m *App) UndoDepth() int {
	return len(m.undoStack)
}

// RedoDepth returns the number of redo stack entries (for testing).
func (m *App) RedoDepth() int {
	return len(m.redoStack)
}

// Close releases resources.
func (m *App) Close() error {
	return nil
}

func (m *App) markDirty() {
	m.dirty.Set(m.dirty.Get() + 1)
}

// Result returns the diff result for testing.
func (m *App) Result() *DiffResult {
	return m.result
}

// Offset returns the scroll offset signal for testing.
func (m *App) Offset() *signal.Signal[int] {
	return m.offset
}

// SelectedLine returns the selected line index signal for testing.
func (m *App) SelectedLine() *signal.Signal[int] {
	return m.selectedLine
}

// Dirty returns the dirty signal for testing.
func (m *App) Dirty() *signal.Signal[int] {
	return m.dirty
}

func insertPositionForRemoved(lines []DiffLine, curIdx int) int {
	for i := curIdx - 1; i >= 0; i-- {
		if lines[i].Op == DiffContext && lines[i].RightLineNo > 0 {
			return lines[i].RightLineNo
		}
	}
	return 0
}

func insertPositionForAdded(lines []DiffLine, curIdx int) int {
	for i := curIdx - 1; i >= 0; i-- {
		if lines[i].Op == DiffContext && lines[i].LeftLineNo > 0 {
			return lines[i].LeftLineNo
		}
	}
	return 0
}

func needsNewlineForMerge(dst []string, pos int) bool {
	if pos < len(dst) && dst[pos] != "" && dst[pos][len(dst[pos])-1] == '\n' {
		return true
	}
	if pos > 0 && dst[pos-1] != "" && dst[pos-1][len(dst[pos-1])-1] == '\n' {
		return true
	}
	return false
}

func preserveNewline(text, original string) string {
	if original != "" && original[len(original)-1] == '\n' && (text == "" || text[len(text)-1] != '\n') {
		return text + "\n"
	}
	return text
}

// --- file picker ---

func (m *App) renderPicker(vp flex.Rect) *ui.Node {
	treeViewport := flex.Rect{Width: vp.Width, Height: float64(m.viewportH - 48)}
	leftTreeCfg := components.TreeViewConfig[FileInfo]{
		Viewport:  treeViewport,
		RowHeight: 24,
		RenderFn:  m.renderFileNode("L"),
		LoadFn:    m.loadDirectory,
		State:     m.leftTreeState,
	}
	rightTreeCfg := components.TreeViewConfig[FileInfo]{
		Viewport:  treeViewport,
		RowHeight: 24,
		RenderFn:  m.renderFileNode("R"),
		LoadFn:    m.loadDirectory,
		State:     m.rightTreeState,
	}
	leftTreeNode, _ := components.TreeView(leftTreeCfg)
	rightTreeNode, _ := components.TreeView(rightTreeCfg)

	_ = m.dirty.Get()
	_ = m.leftPath.Get()
	_ = m.rightPath.Get()
	_ = m.confirmVisible.Get()

	left := m.leftPath.Get()
	right := m.rightPath.Get()

	// Status bar.
	statusText := "Select files or directories to compare"
	switch {
	case left != "" && right != "":
		statusText = "Left: " + left + "  |  Right: " + right + "  —  Enter to compare"
	case left != "":
		statusText = "Left: " + left + "  |  Select right file (Enter)"
	case right != "":
		statusText = "Select left file (Enter)  |  Right: " + right
	}

	statusBar := ui.Row([]ui.Option{
		ui.WithStyle(ui.NewStyle(
			ui.Background(ui.RGB(15, 23, 42)),
			ui.Padding(4),
		)),
		ui.ItemHeight(24),
	},
		ui.Text(statusText,
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(148, 163, 184)),
				ui.FontSize(12),
			)),
		),
		ui.Spacer(ui.Grow(1)),
		ui.Text("Tab: switch pane  \u2190\u2192: expand/collapse  \u2191\u2193: nav  Enter: select  Esc: clear",
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(100, 116, 139)),
				ui.FontSize(11),
			)),
		),
	)

	paneBase := ui.NewStyle(
		ui.Border(ui.RGBA(0, 0, 0, 0), 2),
		ui.Background(ui.RGBA(2, 6, 23, 255)),
	)
	paneFocused := ui.Extend(paneBase,
		ui.Border(ui.RGBA(37, 99, 235, 160), 2),
		ui.Background(ui.RGB(25, 40, 65)),
	)

	leftActive := m.activeTreeState == m.leftTreeState
	rightActive := m.activeTreeState == m.rightTreeState

	leftPane := ui.Col([]ui.Option{
		ui.WithInstanceKey("file-picker-L"),
		ui.WithTabIndex(0),
		ui.WithAutoFocus(),
		ui.WithStyle(paneBase),
		ui.WithFocused(paneFocused),
		ui.Grow(1),
	},
		leftTreeNode,
	)

	rightPane := ui.Col([]ui.Option{
		ui.WithInstanceKey("file-picker-R"),
		ui.WithTabIndex(1),
		ui.WithStyle(paneBase),
		ui.WithFocused(paneFocused),
		ui.Grow(1),
	},
		rightTreeNode,
	)

	_ = leftActive
	_ = rightActive

	pickerRow := ui.Row([]ui.Option{
		ui.Grow(1),
		ui.ItemHeight(float64(m.viewportH - 24)),
	},
		leftPane,
		rightPane,
	)

	content := ui.Col([]ui.Option{
		ui.WithStyle(ui.NewStyle(
			ui.Background(ui.RGB(2, 6, 23)),
		)),
		ui.ItemHeight(float64(m.viewportH)),
		ui.OnKeyDown(m.handlePickerKeyEvent),
	},
		statusBar,
		pickerRow,
	)

	if m.confirmVisible.Get() {
		modalNode, _ := components.Modal(components.ModalConfig{
			InstanceKey: "confirm-modal",
			Visible:     true,
			Title:       "Compare?",
			Body:        m.confirmBodyNode(left, right),
			Buttons: []components.ButtonConfig{
				{Label: "Compare", OnClick: func() { m.onConfirm() }, Primary: true},
				{Label: "Cancel", OnClick: func() { m.onConfirmCancel() }},
			},
			Viewport:   vp,
			OnBackdrop: func() { m.onConfirmCancel() },
		})
		return ui.Stack([]ui.Option{
			ui.OnKeyDown(m.handlePickerKeyEvent),
		}, content, modalNode)
	}

	return content
}

// renderFileNode returns a TreeView render function for the given side.
func (m *App) renderFileNode(side string) func(components.TreeNode[FileInfo], int, bool, bool) *ui.Node {
	return func(node components.TreeNode[FileInfo], depth int, expanded, isSelected bool) *ui.Node {
		pathSig := m.leftPath
		if side == "R" {
			pathSig = m.rightPath
		}
		committedPath := pathSig.Get()
		isCommitted := node.Data.Path == committedPath

		indent := float64(depth * 16)

		selectedPrefix := ""
		if isCommitted {
			selectedPrefix = "[selected] "
		}

		expandPrefix := ""
		if node.Data.IsDir {
			if expanded {
				expandPrefix = "[-] "
			} else {
				expandPrefix = "[+] "
			}
		} else {
			expandPrefix = "    "
		}

		label := selectedPrefix + expandPrefix + node.Data.Name

		var bg styles.Color
		switch {
		case isSelected:
			bg = ui.RGB(37, 99, 235)
		case isCommitted:
			bg = ui.RGB(30, 58, 138)
		default:
			bg = ui.RGB(15, 23, 42)
		}

		fg := ui.RGB(226, 232, 240)
		if isCommitted && !isSelected {
			fg = ui.RGB(148, 163, 184)
		}

		return ui.Row([]ui.Option{
			ui.WithStyle(ui.NewStyle(
				ui.Background(bg),
				ui.Padding(2),
			)),
			ui.ItemHeight(24),
			ui.OnClick(func() {
				tree := m.leftTreeState
				if side == "R" {
					tree = m.rightTreeState
				}
				if node.Data.IsDir {
					if tree.IsExpanded(node.ID) {
						tree.Collapse(node.ID)
					} else {
						tree.Expand(node.ID)
					}
					m.markDirty()
					return
				}
				m.commitPath(side, node.Data.Path)
				if m.leftPath.Get() != "" && m.rightPath.Get() != "" {
					m.confirmVisible.Set(true)
					m.markDirty()
				}
			}),
		},
			ui.Spacer(ui.ItemWidth(indent)),
			ui.Text(label,
				ui.WithStyle(ui.NewStyle(
					ui.Foreground(fg),
					ui.FontSize(13),
				)),
			),
		)
	}
}

// loadDirectory reads directory contents for lazy tree loading.
func (m *App) loadDirectory(nodeID string, info FileInfo) ([]*components.TreeNode[FileInfo], error) {
	entries, err := os.ReadDir(info.Path)
	if err != nil && len(entries) == 0 {
		return nil, err
	}

	nodes := make([]*components.TreeNode[FileInfo], 0, len(entries))
	for _, e := range entries {
		fullPath := filepath.Join(info.Path, e.Name())
		isDir := e.IsDir()
		var childNodes []*components.TreeNode[FileInfo]
		if !isDir {
			childNodes = []*components.TreeNode[FileInfo]{}
		}
		nodes = append(nodes, &components.TreeNode[FileInfo]{
			ID:       fullPath,
			Data:     FileInfo{Name: e.Name(), Path: fullPath, IsDir: isDir},
			Children: childNodes,
		})
	}
	return nodes, nil
}

func (m *App) handlePickerKeyEvent(evt render.Event) {
	ce, ok := evt.(core.Event)
	if !ok || ce.Type != core.EventKeyDown {
		return
	}
	kd, ok := ce.Data.(core.KeyEventData)
	if !ok {
		return
	}
	m.handlePickerKey(kd)
}

func (m *App) handlePickerKey(data core.KeyEventData) {
	switch data.Key {
	case "Escape":
		m.leftPath.Set("")
		m.rightPath.Set("")
		m.markDirty()
	case "Tab":
		if m.activeTreeState == m.leftTreeState {
			m.activeTreeState = m.rightTreeState
		} else {
			m.activeTreeState = m.leftTreeState
		}
		m.markDirty()
	case "ArrowUp":
		m.activeTreeState.MoveSelection(-1)
	case "ArrowDown":
		m.activeTreeState.MoveSelection(1)
	case "ArrowLeft":
		m.collapseOrGoUp()
	case "ArrowRight":
		m.expandOrGoDown()
	case "Enter":
		m.handlePickerEnter()
	}
}

func (m *App) collapseOrGoUp() {
	id := m.activeTreeState.SelectedID()
	if id == "" {
		return
	}
	if node := findNodeByID(m.activeTreeState.Data(), id); node != nil && node.Data.IsDir && m.activeTreeState.IsExpanded(id) {
		m.activeTreeState.Collapse(id)
		m.markDirty()
		return
	}
	// Go to parent directory.
	parent := filepath.Dir(id)
	if parent != id && parent != "." {
		for _, n := range m.activeTreeState.Data() {
			if found := findNodeByID([]*components.TreeNode[FileInfo]{n}, parent); found != nil {
				m.activeTreeState.SetSelected([]string{parent})
				m.markDirty()
				return
			}
		}
	}
}

func (m *App) expandOrGoDown() {
	id := m.activeTreeState.SelectedID()
	if id == "" {
		return
	}
	node := findNodeByID(m.activeTreeState.Data(), id)
	if node == nil {
		return
	}
	if node.Data.IsDir {
		if !m.activeTreeState.IsExpanded(id) {
			m.activeTreeState.Expand(id)
			return
		}
		// Already expanded: move to first child.
		m.activeTreeState.MoveSelection(1)
	}
}

func (m *App) handlePickerEnter() {
	id := m.activeTreeState.SelectedID()
	if id == "" {
		return
	}
	node := findNodeByID(m.activeTreeState.Data(), id)
	if node == nil {
		return
	}
	if node.Data.IsDir {
		if m.activeTreeState.IsExpanded(id) {
			m.activeTreeState.Collapse(id)
		} else {
			m.activeTreeState.Expand(id)
		}
		m.markDirty()
		return
	}

	side := "L"
	if m.activeTreeState == m.rightTreeState {
		side = "R"
	}
	m.commitPath(side, node.Data.Path)

	if m.leftPath.Get() != "" && m.rightPath.Get() != "" {
		m.confirmVisible.Set(true)
		m.markDirty()
	}
}

func (m *App) commitPath(side, path string) {
	pathSig := m.leftPath
	if side == "R" {
		pathSig = m.rightPath
	}
	committed := pathSig.Get()
	if path == committed {
		pathSig.Set("")
	} else {
		pathSig.Set(path)
	}
	m.markDirty()
}

func (m *App) onConfirm() {
	m.confirmVisible.Set(false)
	m.transitionToDiff()
}

func (m *App) onConfirmCancel() {
	m.confirmVisible.Set(false)
	m.markDirty()
}

func (m *App) transitionToDiff() {
	left := m.leftPath.Get()
	right := m.rightPath.Get()
	if left == "" || right == "" {
		return
	}

	engine := NewDiffEngine()
	result, err := engine.Diff(left, right)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: diff: %v\n", err)
		return
	}

	leftLines, err := readLines(left)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: read left: %v\n", err)
		return
	}
	rightLines, err := readLines(right)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: read right: %v\n", err)
		return
	}

	m.engine = engine
	m.result = result
	m.leftBuffer = leftLines
	m.rightBuffer = rightLines
	m.offset.Set(0)
	m.selectedLine.Set(result.FirstChunkLine(0))
	m.undoStack = nil
	m.redoStack = nil
	m.view.Set(MeldViewDiff)
	m.diffView = NewDiffView(
		result,
		m.offset, m.selectedLine,
		m.mergeLineLR, m.mergeLineRL,
		m.handleDiffKey,
		m.scrollDown, m.scrollUp,
	)
	m.markDirty()
}

func (m *App) confirmBodyNode(left, right string) *ui.Node {
	return ui.Col([]ui.Option{ui.Grow(1)},
		ui.Text("Compare the following paths?",
			ui.ItemHeight(24),
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(226, 232, 240)),
				ui.FontSize(13),
			)),
		),
		ui.Spacer(ui.ItemHeight(8)),
		ui.Text("Left:  "+left,
			ui.ItemHeight(22),
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(203, 213, 225)),
				ui.FontSize(12),
			)),
		),
		ui.Text("Right: "+right,
			ui.ItemHeight(22),
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(203, 213, 225)),
				ui.FontSize(12),
			)),
		),
	)
}

func findNodeByID(nodes []*components.TreeNode[FileInfo], nodeID string) *components.TreeNode[FileInfo] {
	for _, n := range nodes {
		if n.ID == nodeID {
			return n
		}
		if n.Children != nil {
			if found := findNodeByID(n.Children, nodeID); found != nil {
				return found
			}
		}
	}
	return nil
}
