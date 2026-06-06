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
	leftLines  []string
	rightLines []string
	result     *DiffResult
	offset     int
}

// Meld is the top-level AppDefinition for the difftool conflict-merge view.
type Meld struct {
	engine      DiffEngine
	result      *DiffResult
	leftBuffer  []string
	rightBuffer []string
	offset      *signal.Signal[int]
	dirty       *signal.Signal[int]
	viewport    flex.Rect
	viewportH   int

	undoStack []bufferSnapshot
	redoStack []bufferSnapshot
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

	return &Meld{
		engine:      engine,
		result:      result,
		leftBuffer:  leftLines,
		rightBuffer: rightLines,
		offset:      signal.New(0),
		dirty:       signal.New(0),
	}, nil
}

// NewMeldWithResult creates a Meld screen from a pre-computed result (for tests).
func NewMeldWithResult(result *DiffResult) *Meld {
	return &Meld{
		engine:      NewDiffEngine(),
		result:      result,
		leftBuffer:  nil,
		rightBuffer: nil,
		offset:      signal.New(0),
		dirty:       signal.New(0),
	}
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
	_ = m.dirty.Get()

	return RenderDiffScreen(m.result, m.offset.Get(), vp.Width, int(vp.Height),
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
	switch data.Key {
	case "PageDown":
		m.scrollBy(m.visibleLines())
	case "PageUp":
		m.scrollBy(-m.visibleLines())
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
		leftLines:  copyStringSlice(m.leftBuffer),
		rightLines: copyStringSlice(m.rightBuffer),
		result:     cloneDiffResult(m.result),
		offset:     m.offset.Get(),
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
		leftLines:  copyStringSlice(m.leftBuffer),
		rightLines: copyStringSlice(m.rightBuffer),
		result:     cloneDiffResult(m.result),
		offset:     m.offset.Get(),
	})
	// Pop from src and restore.
	snap := (*src)[len(*src)-1]
	*src = (*src)[:len(*src)-1]
	m.leftBuffer = snap.leftLines
	m.rightBuffer = snap.rightLines
	m.result = snap.result
	m.offset.Set(snap.offset)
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

	// Clamp offset if it exceeds new line count.
	visible := m.visibleLines()
	maxOff := len(result.Lines) - visible
	if maxOff < 0 {
		maxOff = 0
	}
	if off := m.offset.Get(); off > maxOff {
		m.offset.Set(maxOff)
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

// TargetForRegion routes hit regions to this Meld (single-target app).
func (m *Meld) TargetForRegion(r layout.HitRegion) core.Target {
	action := string(r.Action)
	if action != "" {
		if fn := ui.LookupHandler(action); fn != nil {
			return &callbackTarget{fn: fn, meld: m}
		}
	}
	return m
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
