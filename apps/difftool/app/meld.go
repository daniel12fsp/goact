package app

import (
	"fmt"
	"os"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/signal"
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

// Meld is the top-level AppDefinition for the difftool conflict-merge view.
type Meld struct {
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
	}
	m.initPaneTargets()
	return m, nil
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
	_ = m.offset.Get()
	_ = m.selectedLine.Get()
	_ = m.dirty.Get()

	return RenderDiffScreen(m.result, m.offset.Get(), m.selectedLine.Get(), vp.Width, int(vp.Height),
		m.mergeLineLR, m.mergeLineRL)
}

// HandleEvent implements core.Target.
func (m *Meld) HandleEvent(evt core.Event) {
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
