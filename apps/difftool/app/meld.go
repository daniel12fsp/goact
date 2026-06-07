package app

import (
	"fmt"
	"os"
	"path/filepath"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/signal"
	"toolkit/styles"
	"toolkit/ui"
	"toolkit/widgets"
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

// Meld is the top-level AppDefinition for the difftool.
type Meld struct {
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

	leftPane  *diffPaneTarget
	rightPane *diffPaneTarget

	// --- picker view fields ---
	view           *signal.Signal[MeldView]
	leftPath       *signal.Signal[string]
	rightPath      *signal.Signal[string]
	confirmVisible *signal.Signal[bool]
	confirmModal   *widgets.Modal
	leftTree       *widgets.TreeView[FileInfo]
	rightTree      *widgets.TreeView[FileInfo]
	activeTree     *widgets.TreeView[FileInfo] // which tree receives nav events
	rootPath       string
}

// NewMeld creates a Meld screen by computing a diff from two files.
func NewMeld(leftPath, rightPath string) (*Meld, error) {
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

	m := &Meld{
		engine:       engine,
		result:       result,
		leftBuffer:   leftLines,
		rightBuffer:  rightLines,
		offset:       signal.New(0),
		selectedLine: signal.New(result.FirstChunkLine(0)),
		dirty:        signal.New(0),
		view:         signal.New(MeldViewDiff),
	}
	m.initPaneTargets()
	return m, nil
}

// NewMeldPicker creates a Meld screen starting in file picker mode.
func NewMeldPicker(rootPath string) *Meld {
	view := signal.New(MeldViewPicker)
	leftPath := signal.New("")
	rightPath := signal.New("")
	confirmVisible := signal.New(false)

	m := &Meld{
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

	m.leftTree = widgets.NewTreeView[FileInfo](600, m.renderFileNode("L"), m.loadDirectory)
	m.leftTree.SetData([]*widgets.TreeNode[FileInfo]{{ID: rootPath, Data: fi}})
	m.leftTree.SetSelected([]string{rootPath})
	m.leftTree.SetDirtyCallback(func() { m.markDirty() })

	m.rightTree = widgets.NewTreeView[FileInfo](600, m.renderFileNode("R"), m.loadDirectory)
	m.rightTree.SetData([]*widgets.TreeNode[FileInfo]{{ID: rootPath, Data: fi}})
	m.rightTree.SetSelected([]string{rootPath})
	m.rightTree.SetDirtyCallback(func() { m.markDirty() })

	m.activeTree = m.leftTree

	m.confirmModal = widgets.NewModal(
		confirmVisible,
		"Compare?",
		nil, // body set dynamically in Render
		[]widgets.ModalButton{
			{Label: "Compare", OnClick: func() { m.onConfirm() }, Primary: true},
			{Label: "Cancel", OnClick: func() { m.onConfirmCancel() }},
		},
		func() { m.onConfirmCancel() },
		func() { m.markDirty() },
	)

	return m
}

// NewMeldWithResult creates a Meld screen from a pre-computed result (for tests).
func NewMeldWithResult(result *DiffResult) *Meld {
	m := &Meld{
		engine:       NewDiffEngine(),
		result:       result,
		leftBuffer:   nil,
		rightBuffer:  nil,
		offset:       signal.New(0),
		selectedLine: signal.New(result.FirstChunkLine(0)),
		dirty:        signal.New(0),
		view:         signal.New(MeldViewDiff),
	}
	m.initPaneTargets()
	return m
}

// DefaultSize returns the preferred 16:9 dimensions.
func (m *Meld) DefaultSize() (string, string) {
	return "1280px", "720px"
}

// NodeIdentity implements core.Target.
func (m *Meld) NodeIdentity() string {
	return "meld"
}

// Render returns the current UI node tree.
func (m *Meld) Render(vp flex.Rect) *ui.Node {
	m.viewport = vp
	m.viewportH = int(vp.Height)

	if m.view.Get() == MeldViewPicker {
		return m.renderPicker(vp)
	}

	_ = m.offset.Get()
	_ = m.selectedLine.Get()
	_ = m.dirty.Get()

	return RenderDiffScreen(m.result, m.offset.Get(), m.selectedLine.Get(), vp.Width, int(vp.Height),
		m.mergeLineLR, m.mergeLineRL)
}

// HandleEvent implements core.Target.
func (m *Meld) HandleEvent(evt core.Event) {
	if m.view.Get() == MeldViewPicker {
		if m.confirmVisible.Get() {
			if evt.Type == core.EventKeyDown || evt.Type == core.EventClick {
				m.confirmModal.HandleEvent(evt)
			}
			return
		}
		switch evt.Type {
		case core.EventKeyDown:
			if kd, ok := evt.Data.(core.KeyEventData); ok {
				m.handlePickerKey(kd)
			}
		case core.EventScroll:
			if m.activeTree != nil {
				m.activeTree.HandleEvent(evt)
			}
		default:
		}
		return
	}

	switch evt.Type {
	case core.EventKeyDown:
		if kd, ok := evt.Data.(core.KeyEventData); ok {
			fmt.Fprintf(os.Stderr, "[meld] HandleEvent KeyDown key=%q rune=%c mod=0x%x undo=%d redo=%d\n",
				kd.Key, kd.Rune, kd.Modifiers, len(m.undoStack), len(m.redoStack))
		}
		m.handleKey(evt)
	case core.EventScroll:
		m.handleScroll(evt)
	default:
	}
}

func (m *Meld) handleKey(evt core.Event) {
	data, ok := evt.Data.(core.KeyEventData)
	if !ok {
		return
	}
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

func (m *Meld) handleScroll(evt core.Event) {
	data, ok := evt.Data.(core.DragEventData)
	if !ok {
		return
	}
	lines := int(data.DY / diffLineHeight)
	if lines == 0 {
		if data.DY > 0 {
			lines = 1
		} else if data.DY < 0 {
			lines = -1
		}
	}
	m.scrollBy(lines)
}

func (m *Meld) scrollBy(delta int) {
	off := m.offset.Get()
	lines := m.result.Lines
	visible := m.visibleLines()
	maxOff := len(lines) - visible
	if maxOff < 0 {
		maxOff = 0
	}
	newOff := off + delta
	if newOff < 0 {
		newOff = 0
	}
	if newOff > maxOff {
		newOff = maxOff
	}
	m.offset.Set(newOff)
}

func (m *Meld) visibleLines() int {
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
func (m *Meld) pushUndo() {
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
func (m *Meld) restoreSnapshot(label string, src, dst *[]bufferSnapshot) {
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
func (m *Meld) undo() {
	m.restoreSnapshot("undo", &m.undoStack, &m.redoStack)
}

// redo pops the last snapshot from the redo stack, pushes the current state
// onto the undo stack, and restores the snapshot.
func (m *Meld) redo() {
	m.restoreSnapshot("redo", &m.redoStack, &m.undoStack)
}

// mergeLine merges a single diff line in the given direction.
func (m *Meld) mergeLine(lineIdx int, dir mergeDirection) {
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

func (m *Meld) mergeLineLR(lineIdx int) { m.mergeLine(lineIdx, mergeLR) }
func (m *Meld) mergeLineRL(lineIdx int) { m.mergeLine(lineIdx, mergeRL) }

// mergeAndAdvance merges the selected diff chunk in the given direction,
// then moves selection to the next chunk.
func (m *Meld) mergeAndAdvance(dir mergeDirection) {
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
func (m *Meld) selectNextChunk() {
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
func (m *Meld) selectPrevChunk() {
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
func (m *Meld) ensureVisible(lineIdx int) {
	off := m.offset.Get()
	vis := m.visibleLines()
	if lineIdx < off {
		m.offset.Set(lineIdx)
	} else if lineIdx >= off+vis {
		m.offset.Set(lineIdx - vis + 1)
	}
}

func (m *Meld) recomputeDiff() {
	if m.leftBuffer == nil || m.rightBuffer == nil {
		return
	}
	result, err := m.engine.DiffBuffers(m.leftBuffer, m.rightBuffer)
	if err != nil {
		return
	}
	m.result = result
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
func (m *Meld) UndoDepth() int {
	return len(m.undoStack)
}

// RedoDepth returns the number of redo stack entries (for testing).
func (m *Meld) RedoDepth() int {
	return len(m.redoStack)
}

// Close releases resources.
func (m *Meld) Close() error {
	return nil
}

// TargetForRegion routes hit regions to stable pane targets or action callbacks.
func (m *Meld) TargetForRegion(r layout.HitRegion) core.Target {
	m.initPaneTargets()
	action := string(r.Action)
	if action != "" {
		if fn := ui.LookupHandler(action); fn != nil {
			return &callbackTarget{fn: fn, meld: m}
		}
	}
	switch string(r.InstanceKey) {
	case diffPaneLeftKey:
		return m.leftPane
	case diffPaneRightKey:
		return m.rightPane
	default:
		return m
	}
}

func (m *Meld) initPaneTargets() {
	if m.leftPane == nil {
		m.leftPane = &diffPaneTarget{meld: m, identity: diffPaneLeftKey}
	}
	if m.rightPane == nil {
		m.rightPane = &diffPaneTarget{meld: m, identity: diffPaneRightKey}
	}
}

type diffPaneTarget struct {
	meld     *Meld
	identity string
}

func (pt *diffPaneTarget) NodeIdentity() string { return pt.identity }

func (pt *diffPaneTarget) HandleEvent(evt core.Event) {
	if pt.meld != nil {
		pt.meld.HandleEvent(evt)
	}
}

// callbackTarget is a lightweight Target that invokes a ui handler and marks dirty.
type callbackTarget struct {
	fn   func()
	meld *Meld
}

func (ct *callbackTarget) NodeIdentity() string { return "callback-target" }

func (ct *callbackTarget) HandleEvent(evt core.Event) {
	if evt.Type == core.EventClick {
		ct.fn()
		ct.meld.markDirty()
	}
}

func (m *Meld) markDirty() {
	m.dirty.Set(m.dirty.Get() + 1)
}

// Result returns the diff result for testing.
func (m *Meld) Result() *DiffResult {
	return m.result
}

// Offset returns the scroll offset signal for testing.
func (m *Meld) Offset() *signal.Signal[int] {
	return m.offset
}

// SelectedLine returns the selected line index signal for testing.
func (m *Meld) SelectedLine() *signal.Signal[int] {
	return m.selectedLine
}

// Dirty returns the dirty signal for testing.
func (m *Meld) Dirty() *signal.Signal[int] {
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

func (m *Meld) renderPicker(vp flex.Rect) *ui.Node {
	m.leftTree.SetViewportHeight(m.viewportH - 48)
	m.rightTree.SetViewportHeight(m.viewportH - 48)
	m.confirmModal.SetViewport(vp)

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

	statusBar := ui.Row(
		ui.WithStyle(ui.NewStyle(
			ui.Background(ui.RGB(15, 23, 42)),
			ui.Padding(4),
		)),
		ui.ItemHeight(24),
		ui.Text(statusText,
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(148, 163, 184)),
				ui.FontSize(12),
			)),
		),
		ui.Spacer(ui.FlexItem(1)),
		ui.Text("Tab: switch pane  ←→: expand/collapse  ↑↓: nav  Enter: select  Esc: clear",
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

	leftActive := m.activeTree == m.leftTree
	rightActive := m.activeTree == m.rightTree

	leftPane := ui.Col(
		ui.WithInstanceKey("file-picker-L"),
		ui.WithTabIndex(0),
		ui.WithAutoFocus(),
		ui.WithStyle(paneBase),
		ui.WithFocused(paneFocused),
		ui.FlexItem(1),
		m.leftTree,
	)

	rightPane := ui.Col(
		ui.WithInstanceKey("file-picker-R"),
		ui.WithTabIndex(1),
		ui.WithStyle(paneBase),
		ui.WithFocused(paneFocused),
		ui.FlexItem(1),
		m.rightTree,
	)

	_ = leftActive
	_ = rightActive

	pickerRow := ui.Row(
		ui.FlexItem(1),
		ui.ItemHeight(float64(m.viewportH-24)),
		leftPane,
		rightPane,
	)

	content := ui.Col(
		ui.WithStyle(ui.NewStyle(
			ui.Background(ui.RGB(2, 6, 23)),
		)),
		ui.ItemHeight(float64(m.viewportH)),
		statusBar,
		pickerRow,
	)

	if m.confirmVisible.Get() {
		m.confirmModal.SetBody(m.confirmBodyNode(left, right))
		return ui.Stack(content, m.confirmModal.Render())
	}

	return content
}

// renderFileNode returns a TreeView render function for the given side.
func (m *Meld) renderFileNode(side string) func(widgets.TreeNode[FileInfo], int, bool, bool) *ui.Node {
	return func(node widgets.TreeNode[FileInfo], depth int, expanded, isSelected bool) *ui.Node {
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

		return ui.Row(
			ui.WithStyle(ui.NewStyle(
				ui.Background(bg),
				ui.Padding(2),
			)),
			ui.ItemHeight(24),
			ui.Spacer(ui.ItemWidth(indent)),
			ui.Text(label,
				ui.WithStyle(ui.NewStyle(
					ui.Foreground(fg),
					ui.FontSize(13),
				)),
			),
			ui.OnClick(func() {
				tree := m.leftTree
				if side == "R" {
					tree = m.rightTree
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
		)
	}
}

// loadDirectory reads directory contents for lazy tree loading.
func (m *Meld) loadDirectory(nodeID string, info FileInfo) ([]*widgets.TreeNode[FileInfo], error) {
	entries, err := os.ReadDir(info.Path)
	if err != nil && len(entries) == 0 {
		return nil, err
	}

	nodes := make([]*widgets.TreeNode[FileInfo], 0, len(entries))
	for _, e := range entries {
		fullPath := filepath.Join(info.Path, e.Name())
		isDir := e.IsDir()
		var childNodes []*widgets.TreeNode[FileInfo]
		if !isDir {
			childNodes = []*widgets.TreeNode[FileInfo]{}
		}
		nodes = append(nodes, &widgets.TreeNode[FileInfo]{
			ID:       fullPath,
			Data:     FileInfo{Name: e.Name(), Path: fullPath, IsDir: isDir},
			Children: childNodes,
		})
	}
	return nodes, nil
}

func (m *Meld) handlePickerKey(data core.KeyEventData) {
	switch data.Key {
	case "Escape":
		m.leftPath.Set("")
		m.rightPath.Set("")
		m.markDirty()
	case "Tab":
		if m.activeTree == m.leftTree {
			m.activeTree = m.rightTree
		} else {
			m.activeTree = m.leftTree
		}
		m.markDirty()
	case "ArrowUp":
		m.activeTree.MoveSelection(-1)
	case "ArrowDown":
		m.activeTree.MoveSelection(1)
	case "ArrowLeft":
		m.collapseOrGoUp()
	case "ArrowRight":
		m.expandOrGoDown()
	case "Enter":
		m.handlePickerEnter()
	}
}

func (m *Meld) collapseOrGoUp() {
	id := m.activeTree.SelectedID()
	if id == "" {
		return
	}
	if node := findNodeByID(m.activeTree.Data(), id); node != nil && node.Data.IsDir && m.activeTree.IsExpanded(id) {
		m.activeTree.Collapse(id)
		m.markDirty()
		return
	}
	// Go to parent directory.
	parent := filepath.Dir(id)
	if parent != id && parent != "." {
		for _, n := range m.activeTree.Data() {
			if found := findNodeByID([]*widgets.TreeNode[FileInfo]{n}, parent); found != nil {
				m.activeTree.SetSelected([]string{parent})
				m.markDirty()
				return
			}
		}
	}
}

func (m *Meld) expandOrGoDown() {
	id := m.activeTree.SelectedID()
	if id == "" {
		return
	}
	node := findNodeByID(m.activeTree.Data(), id)
	if node == nil {
		return
	}
	if node.Data.IsDir {
		if !m.activeTree.IsExpanded(id) {
			m.activeTree.Expand(id)
			return
		}
		// Already expanded: move to first child.
		m.activeTree.MoveSelection(1)
	}
}

func (m *Meld) handlePickerEnter() {
	id := m.activeTree.SelectedID()
	if id == "" {
		return
	}
	node := findNodeByID(m.activeTree.Data(), id)
	if node == nil {
		return
	}
	if node.Data.IsDir {
		if m.activeTree.IsExpanded(id) {
			m.activeTree.Collapse(id)
		} else {
			m.activeTree.Expand(id)
		}
		m.markDirty()
		return
	}

	side := "L"
	if m.activeTree == m.rightTree {
		side = "R"
	}
	m.commitPath(side, node.Data.Path)

	if m.leftPath.Get() != "" && m.rightPath.Get() != "" {
		m.confirmVisible.Set(true)
		m.markDirty()
	}
}

func (m *Meld) commitPath(side, path string) {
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

func (m *Meld) onConfirm() {
	m.confirmVisible.Set(false)
	m.transitionToDiff()
}

func (m *Meld) onConfirmCancel() {
	m.confirmVisible.Set(false)
	m.markDirty()
}

func (m *Meld) transitionToDiff() {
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
	m.initPaneTargets()
	m.view.Set(MeldViewDiff)
	m.markDirty()
}

func (m *Meld) confirmBodyNode(left, right string) *ui.Node {
	return ui.Col(
		ui.FlexItem(1),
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

func findNodeByID(nodes []*widgets.TreeNode[FileInfo], nodeID string) *widgets.TreeNode[FileInfo] {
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
