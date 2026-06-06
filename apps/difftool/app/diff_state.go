package app

import (
	"fmt"
	"os"
	"sync"

	"toolkit/signal"
)

// Chunk represents a selectable block of changes in the diff view.
type Chunk struct {
	StartLine    int   // index into DiffResult.Lines (inclusive)
	EndLine      int   // exclusive
	ChangedLines []int // indices of changed lines (DiffModified/Added/Removed) within the chunk
}

const chunkContextLines = 3

// DiffState holds the mutable state for the diff view.
type DiffState struct {
	mu sync.Mutex

	leftBuffer  []string
	rightBuffer []string

	chunks        []Chunk
	chunksVersion *signal.Signal[int]

	selectedChunk     int // -1 = none
	selectedVersion   *signal.Signal[int]
	dirtyLeft         bool
	dirtyRight        bool
	dirtyLeftVersion  *signal.Signal[int]
	dirtyRightVersion *signal.Signal[int]

	diffResult *signal.Signal[*DiffResult]
	diffOffset *signal.Signal[int]
	viewportH  int
	engine     DiffEngine

	mergeChunkCallback func(chunkIdx int, direction string)
}

// NewDiffState creates a new diff state manager.
func NewDiffState(
	diffResult *signal.Signal[*DiffResult],
	diffOffset *signal.Signal[int],
	viewportH int,
	engine DiffEngine,
) *DiffState {
	return &DiffState{
		chunksVersion:     signal.New(0),
		selectedVersion:   signal.New(0),
		dirtyLeftVersion:  signal.New(0),
		dirtyRightVersion: signal.New(0),
		selectedChunk:     -1,
		diffResult:        diffResult,
		diffOffset:        diffOffset,
		viewportH:         viewportH,
		engine:            engine,
	}
}

// SetMergeCallback registers a callback invoked after each merge.
func (ds *DiffState) SetMergeCallback(fn func(chunkIdx int, direction string)) {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	ds.mergeChunkCallback = fn
}

// ChunksVersion returns a version signal that increments when chunks change.
func (ds *DiffState) ChunksVersion() *signal.Signal[int] {
	return ds.chunksVersion
}

// GetChunks returns the current chunk list. Not reactive — use ChunksVersion for reactivity.
func (ds *DiffState) GetChunks() []Chunk {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	return ds.chunks
}

// SelectedVersion returns the selected chunk version signal.
func (ds *DiffState) SelectedVersion() *signal.Signal[int] {
	return ds.selectedVersion
}

// GetSelectedChunk returns the current selected chunk index.
func (ds *DiffState) GetSelectedChunk() int {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	return ds.selectedChunk
}

// SelectChunk sets the selected chunk index and scrolls to it.
func (ds *DiffState) SelectChunk(idx int) {
	ds.mu.Lock()
	chunks := ds.chunks
	if idx < 0 || idx >= len(chunks) {
		ds.mu.Unlock()
		return
	}
	ds.selectedChunk = idx
	ds.mu.Unlock()
	ds.selectedVersion.Set(ds.selectedVersion.Get() + 1)
	ds.ScrollToChunk(idx)
}

// DirtyLeft returns the left dirty flag signal.
func (ds *DiffState) DirtyLeftSig() *signal.Signal[int] {
	return ds.dirtyLeftVersion
}

// IsDirtyLeft returns whether the left buffer is dirty.
func (ds *DiffState) IsDirtyLeft() bool {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	return ds.dirtyLeft
}

// DirtyRightSig returns the right dirty flag signal.
func (ds *DiffState) DirtyRightSig() *signal.Signal[int] {
	return ds.dirtyRightVersion
}

// IsDirtyRight returns whether the right buffer is dirty.
func (ds *DiffState) IsDirtyRight() bool {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	return ds.dirtyRight
}

// LeftBufferLines returns the current left buffer (for testing).
func (ds *DiffState) LeftBufferLines() []string {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	return ds.leftBuffer
}

// RightBufferLines returns the current right buffer (for testing).
func (ds *DiffState) RightBufferLines() []string {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	return ds.rightBuffer
}

// SetViewportHeight updates the cached viewport height.
func (ds *DiffState) SetViewportHeight(h int) {
	if h < 1 {
		h = 1
	}
	ds.viewportH = h
}

// LoadFiles reads file content from disk into the mutable buffers.
func (ds *DiffState) LoadFiles(leftPath, rightPath string) error {
	leftLines, err := readLines(leftPath)
	if err != nil {
		return fmt.Errorf("read left: %w", err)
	}
	rightLines, err := readLines(rightPath)
	if err != nil {
		return fmt.Errorf("read right: %w", err)
	}

	ds.mu.Lock()
	ds.leftBuffer = leftLines
	ds.rightBuffer = rightLines
	ds.dirtyLeft = false
	ds.dirtyRight = false
	ds.mu.Unlock()
	ds.dirtyLeftVersion.Set(ds.dirtyLeftVersion.Get() + 1)
	ds.dirtyRightVersion.Set(ds.dirtyRightVersion.Get() + 1)
	return nil
}

// InitialDiff computes the initial diff from the loaded buffers.
func (ds *DiffState) InitialDiff() {
	ds.mu.Lock()
	left := ds.leftBuffer
	right := ds.rightBuffer
	ds.mu.Unlock()

	result, err := ds.engine.DiffBuffers(left, right)
	if err != nil {
		return
	}
	ds.diffResult.Set(result)
	ds.DetectChunks()

	chunks := ds.GetChunks()
	if len(chunks) > 0 {
		ds.SelectChunk(0)
		ds.ScrollToChunk(0)
	}
}

// DetectChunks scans the current DiffResult and builds the chunk list.
func (ds *DiffState) DetectChunks() {
	res := ds.diffResult.Get()
	if res == nil || len(res.Lines) == 0 || res.Status == DiffStatusIdentical {
		ds.mu.Lock()
		ds.chunks = nil
		ds.mu.Unlock()
		ds.chunksVersion.Set(ds.chunksVersion.Get() + 1)
		return
	}

	lines := res.Lines
	var chunks []Chunk

	type run struct{ start, end int }
	var runs []run
	inRun := false
	var curStart int
	for i, l := range lines {
		isChanged := l.Op == DiffModified || l.Op == DiffAdded || l.Op == DiffRemoved
		if isChanged {
			if !inRun {
				curStart = i
				inRun = true
			}
		} else {
			if inRun {
				runs = append(runs, run{curStart, i})
				inRun = false
			}
		}
	}
	if inRun {
		runs = append(runs, run{curStart, len(lines)})
	}

	const ctx = chunkContextLines
	// mergeGap: max DiffResult lines between changed runs to merge into one chunk.
	// Set to 0 so each distinct changed region forms its own chunk.
	// Adjacent runs (e.g. DiffRemoved next to DiffAdded that detectModified
	// didn't merge) are still merged.
	const mergeGap = 0

	var lastRunEnd int // end of the last run merged into current chunk

	for _, r := range runs {
		start := r.start - ctx
		if start < 0 {
			start = 0
		}
		end := r.end + ctx
		if end > len(lines) {
			end = len(lines)
		}

		changed := make([]int, 0, r.end-r.start)
		for i := r.start; i < r.end; i++ {
			changed = append(changed, i)
		}

		// Merge with previous chunk only if changed regions are close in the DiffResult.
		if len(chunks) > 0 && r.start-lastRunEnd <= mergeGap {
			prev := &chunks[len(chunks)-1]
			if end > prev.EndLine {
				prev.EndLine = end
			}
			prev.ChangedLines = append(prev.ChangedLines, changed...)
		} else {
			chunks = append(chunks, Chunk{
				StartLine:    start,
				EndLine:      end,
				ChangedLines: changed,
			})
		}
		lastRunEnd = r.end
	}

	ds.mu.Lock()
	ds.chunks = chunks
	ds.mu.Unlock()
	ds.chunksVersion.Set(ds.chunksVersion.Get() + 1)
}

// SelectNextChunk advances to the next chunk.
func (ds *DiffState) SelectNextChunk() {
	ds.mu.Lock()
	chunks := ds.chunks
	if len(chunks) == 0 {
		ds.mu.Unlock()
		return
	}
	idx := ds.selectedChunk + 1
	if idx >= len(chunks) {
		idx = len(chunks) - 1
	}
	ds.selectedChunk = idx
	ds.mu.Unlock()
	ds.selectedVersion.Set(ds.selectedVersion.Get() + 1)
	ds.ScrollToChunk(idx)
}

// SelectPrevChunk moves to the previous chunk.
func (ds *DiffState) SelectPrevChunk() {
	ds.mu.Lock()
	idx := ds.selectedChunk - 1
	if idx < 0 {
		idx = 0
	}
	ds.selectedChunk = idx
	ds.mu.Unlock()
	ds.selectedVersion.Set(ds.selectedVersion.Get() + 1)
	ds.ScrollToChunk(idx)
}

// SelectFirstChunk jumps to the first chunk.
func (ds *DiffState) SelectFirstChunk() {
	ds.mu.Lock()
	chunks := ds.chunks
	if len(chunks) == 0 {
		ds.mu.Unlock()
		return
	}
	ds.selectedChunk = 0
	ds.mu.Unlock()
	ds.selectedVersion.Set(ds.selectedVersion.Get() + 1)
	ds.ScrollToChunk(0)
}

// SelectLastChunk jumps to the last chunk.
func (ds *DiffState) SelectLastChunk() {
	ds.mu.Lock()
	chunks := ds.chunks
	if len(chunks) == 0 {
		ds.mu.Unlock()
		return
	}
	idx := len(chunks) - 1
	ds.selectedChunk = idx
	ds.mu.Unlock()
	ds.selectedVersion.Set(ds.selectedVersion.Get() + 1)
	ds.ScrollToChunk(idx)
}

// ScrollToChunk ensures the viewport shows the top of the given chunk.
func (ds *DiffState) ScrollToChunk(chunkIdx int) {
	ds.mu.Lock()
	chunks := ds.chunks
	ds.mu.Unlock()
	if chunkIdx < 0 || chunkIdx >= len(chunks) {
		return
	}
	chunk := chunks[chunkIdx]
	off := ds.diffOffset.Get()
	visible := ds.viewportH / int(diffLineHeight)
	if visible < 1 {
		visible = 1
	}
	if chunk.StartLine < off || chunk.EndLine > off+visible {
		ds.diffOffset.Set(chunk.StartLine)
	}
}

// mergeInsertion represents a line to insert during a merge operation.
type mergeInsertion struct {
	pos  int
	text string
}

// mergeSide indicates which direction a merge goes.
type mergeSide int

const (
	mergeLR mergeSide = iota // left → right
	mergeRL                  // right → left
)

// MergeLR copies the selected chunk from left buffer to right buffer.
func (ds *DiffState) MergeLR() { ds.merge(mergeLR) }

// MergeRL copies the selected chunk from right buffer to left buffer.
func (ds *DiffState) MergeRL() { ds.merge(mergeRL) }

func (ds *DiffState) merge(side mergeSide) {
	ds.mu.Lock()
	chunks := ds.chunks
	idx := ds.selectedChunk
	if idx < 0 || idx >= len(chunks) {
		ds.mu.Unlock()
		return
	}
	chunk := chunks[idx]
	left := ds.leftBuffer
	right := ds.rightBuffer
	ds.mu.Unlock()

	res := ds.diffResult.Get()
	if res == nil {
		return
	}

	var src, dst []string
	if side == mergeLR {
		src, dst = left, right
	} else {
		src, dst = right, left
	}
	_ = src

	newDst := applyMerge(side, chunk, res.Lines, dst)

	ds.mu.Lock()
	if side == mergeLR {
		ds.rightBuffer = newDst
		ds.dirtyRight = true
	} else {
		ds.leftBuffer = newDst
		ds.dirtyLeft = true
	}
	ds.mu.Unlock()

	if side == mergeLR {
		ds.dirtyRightVersion.Set(ds.dirtyRightVersion.Get() + 1)
	} else {
		ds.dirtyLeftVersion.Set(ds.dirtyLeftVersion.Get() + 1)
	}
	ds.recomputeDiff()
	ds.advanceAfterMerge(idx, directionLabel(side))
}

// applyMerge copies changed lines from src to dst for the given chunk.
func applyMerge(side mergeSide, chunk Chunk, lines []DiffLine, dst []string) []string {
	newDst := make([]string, len(dst))
	copy(newDst, dst)

	var insertions []mergeInsertion

	for _, li := range chunk.ChangedLines {
		if li >= len(lines) {
			continue
		}
		l := lines[li]
		ins := processMergeLine(side, l, lines, li, dst, &newDst)
		insertions = append(insertions, ins...)
	}

	for i := len(insertions) - 1; i >= 0; i-- {
		ins := insertions[i]
		newDst = append(newDst[:ins.pos], append([]string{ins.text}, newDst[ins.pos:]...)...)
	}

	return newDst
}

// processMergeLine applies a single line merge and returns any needed insertions.
func processMergeLine(side mergeSide, l DiffLine, lines []DiffLine, li int, dst []string, newDst *[]string) []mergeInsertion {
	var insertions []mergeInsertion
	switch l.Op {
	case DiffModified:
		if side == mergeLR && l.RightLineNo > 0 && l.RightLineNo-1 < len(*newDst) {
			(*newDst)[l.RightLineNo-1] = preserveNewline(l.LeftText, dst[l.RightLineNo-1])
		} else if side == mergeRL && l.LeftLineNo > 0 && l.LeftLineNo-1 < len(*newDst) {
			(*newDst)[l.LeftLineNo-1] = preserveNewline(l.RightText, dst[l.LeftLineNo-1])
		}
	case DiffRemoved:
		if side == mergeLR {
			if pos := insertPositionForRemoved(lines, li, *newDst); pos >= 0 && pos <= len(*newDst) {
				text := l.LeftText
				if needsNewline(dst, pos) {
					text += "\n"
				}
				insertions = append(insertions, mergeInsertion{pos, text})
			}
		}
	case DiffAdded:
		if side == mergeRL {
			if pos := insertPositionForAdded(lines, li, *newDst); pos >= 0 && pos <= len(*newDst) {
				text := l.RightText
				if needsNewline(dst, pos) {
					text += "\n"
				}
				insertions = append(insertions, mergeInsertion{pos, text})
			}
		}
	case DiffContext, DiffHeader:
	}
	return insertions
}

// needsNewline checks whether an insertion at pos should get a trailing newline.
func needsNewline(dst []string, pos int) bool {
	if pos < len(dst) && dst[pos] != "" && dst[pos][len(dst[pos])-1] == '\n' {
		return true
	}
	if pos > 0 && dst[pos-1] != "" && dst[pos-1][len(dst[pos-1])-1] == '\n' {
		return true
	}
	return false
}

// preserveNewline ensures text has a trailing newline if original had one.
func preserveNewline(text, original string) string {
	if original != "" && original[len(original)-1] == '\n' && (text == "" || text[len(text)-1] != '\n') {
		return text + "\n"
	}
	return text
}

func directionLabel(side mergeSide) string {
	if side == mergeLR {
		return "LR"
	}
	return "RL"
}

func insertPositionForRemoved(lines []DiffLine, curIdx int, right []string) int {
	_ = right
	for i := curIdx - 1; i >= 0; i-- {
		if lines[i].Op == DiffContext && lines[i].RightLineNo > 0 {
			return lines[i].RightLineNo
		}
	}
	return 0
}

func insertPositionForAdded(lines []DiffLine, curIdx int, left []string) int {
	_ = left
	for i := curIdx - 1; i >= 0; i-- {
		if lines[i].Op == DiffContext && lines[i].LeftLineNo > 0 {
			return lines[i].LeftLineNo
		}
	}
	return 0
}

func (ds *DiffState) recomputeDiff() {
	ds.mu.Lock()
	left := ds.leftBuffer
	right := ds.rightBuffer
	ds.mu.Unlock()

	result, err := ds.engine.DiffBuffers(left, right)
	if err != nil {
		return
	}
	ds.diffResult.Set(result)
	ds.DetectChunks()
}

func (ds *DiffState) advanceAfterMerge(prevIdx int, direction string) {
	ds.mu.Lock()
	chunks := ds.chunks
	if len(chunks) == 0 {
		ds.selectedChunk = -1
	} else {
		newIdx := prevIdx
		if newIdx >= len(chunks) {
			newIdx = len(chunks) - 1
		}
		ds.selectedChunk = newIdx
	}
	cb := ds.mergeChunkCallback
	ds.mu.Unlock()

	ds.selectedVersion.Set(ds.selectedVersion.Get() + 1)
	ds.ScrollToChunk(prevIdx) // auto-advance handled by recomputeDiff already
	if cb != nil {
		cb(prevIdx, direction)
	}
}

// SaveLeft writes the left buffer to disk.
func (ds *DiffState) SaveLeft(path string) error {
	ds.mu.Lock()
	lines := ds.leftBuffer
	ds.mu.Unlock()

	data := ""
	for _, line := range lines {
		data += line
	}
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		return fmt.Errorf("save left: %w", err)
	}

	ds.mu.Lock()
	ds.dirtyLeft = false
	ds.mu.Unlock()
	ds.dirtyLeftVersion.Set(ds.dirtyLeftVersion.Get() + 1)
	return nil
}

// SaveRight writes the right buffer to disk.
func (ds *DiffState) SaveRight(path string) error {
	ds.mu.Lock()
	lines := ds.rightBuffer
	ds.mu.Unlock()

	data := ""
	for _, line := range lines {
		data += line
	}
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		return fmt.Errorf("save right: %w", err)
	}

	ds.mu.Lock()
	ds.dirtyRight = false
	ds.mu.Unlock()
	ds.dirtyRightVersion.Set(ds.dirtyRightVersion.Get() + 1)
	return nil
}
