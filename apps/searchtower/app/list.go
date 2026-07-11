package app

import (
	"fmt"
	"sort"
	"sync"

	"toolkit/components"
	"toolkit/core"
	"toolkit/ferror"
	"toolkit/flex"
	toolkitimage "toolkit/image"
	"toolkit/render"
	"toolkit/signal"
	"toolkit/ui"
)

const (
	listKey = "search-tower:list"

	resultIconSize       = 24
	resultIconFrameSize  = 36
	resultAccentBarWidth = 3
	resultLabelHeight    = 21
	resultTextBlockH     = 42
	resultBadgeHeight    = 18
	resultRowHeight      = 62
	resultRowGap         = 14

	// calcResultLabelHeight reserves vertical space for the two-line calc row
	// (expression on line 1, result on line 2) so both fit inside the row.
	calcResultLabelHeight = 40

	scrollWheelRows       = 3
	iconPreloadBufferRows = 6
)

// ResultList renders the filtered entry list with selection and scroll support.
type ResultList struct {
	entries   []RankedEntry
	selected  *signal.Signal[int] // index into entries, -1 = none
	scrollOff int
	Viewport  *signal.Signal[flex.Rect]
	rowHeight float64
	gen       *signal.Signal[int] // bumped when entries change or an async icon loads

	// Icon cache loads and thumbnails icons off the render path.
	iconCache map[string]*resultIcon
	showIcons bool

	// Callbacks
	onSelect       func(entry Entry)
	onNavigateUp   func()
	onNavigateInto func()

	// EntryAtForTest returns the entry at index i for testing.
}

type resultIcon struct {
	mu     sync.RWMutex
	loaded bool
	failed bool
	pixels []byte
	width  int
	height int
}

func (i *resultIcon) snapshot() ([]byte, int, int, bool) {
	i.mu.RLock()
	defer i.mu.RUnlock()
	if !i.loaded || i.failed || len(i.pixels) == 0 {
		return nil, 0, 0, false
	}
	return i.pixels, i.width, i.height, true
}

func (i *resultIcon) set(pixels []byte, width, height int) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.pixels = pixels
	i.width = width
	i.height = height
	i.loaded = true
	i.failed = false
}

func (i *resultIcon) fail() {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.failed = true
}

// NewResultList creates a result list with the given viewport height.
func NewResultList() *ResultList {
	return &ResultList{
		selected:  signal.New(-1),
		Viewport:  signal.New(flex.Rect{}),
		gen:       signal.New(0),
		rowHeight: resultRowHeight,
		iconCache: make(map[string]*resultIcon),
		showIcons: true,
	}
}

// SetEntries replaces the displayed entries and resets selection to first.
func (l *ResultList) SetEntries(entries []RankedEntry) {
	l.entries = entries
	if len(entries) > 0 {
		l.selected.Set(0)
	} else {
		l.selected.Set(-1)
	}
	l.scrollOff = 0
	l.preloadVisibleIcons()
	l.bumpGen()
}

// SetShowIcons toggles result-row icon and icon-placeholder rendering.
func (l *ResultList) SetShowIcons(show bool) {
	l.showIcons = show
}

// bumpGen signals that the entries slice or an asynchronously loaded icon
// changed. entries is a non-comparable slice and cannot live in a signal
// directly, so a generation counter drives re-rendering instead.
func (l *ResultList) bumpGen() {
	l.gen.Set(l.gen.Get() + 1)
}

// Selected returns the currently selected entry, or zero value if none.
func (l *ResultList) Selected() (Entry, bool) {
	sel := l.selected.Get()
	if sel < 0 || sel >= len(l.entries) {
		return Entry{}, false
	}
	return l.entries[sel].Entry, true
}

// MoveSelection moves the highlight by delta rows, wrapping around.
func (l *ResultList) MoveSelection(delta int) {
	if len(l.entries) == 0 {
		return
	}
	cur := l.selected.Get()
	newIdx := (cur + delta) % len(l.entries)
	if newIdx < 0 {
		newIdx += len(l.entries)
	}
	if newIdx != cur {
		l.selected.Set(newIdx)
		l.scrollToSelected()
	}
}

func (l *ResultList) scrollToSelected() {
	sel := l.selected.Get()
	if sel < 0 {
		return
	}
	visible := l.visibleRows()
	if sel < l.scrollOff {
		l.scrollOff = sel
	} else if sel >= l.scrollOff+visible {
		l.scrollOff = sel - visible + 1
	}
}

// SetViewHeight updates the result viewport height used for virtualization.
// viewportHeight returns the current viewport height from the signal.
func (l *ResultList) viewportHeight() float64 {
	h := l.Viewport.Get().Height
	if h <= 0 {
		return 0
	}
	return h
}

func (l *ResultList) visibleRows() int {
	visible := int(l.viewportHeight() / l.rowHeight)
	if visible < 1 {
		visible = 1
	}
	return visible
}

func (l *ResultList) maxScrollOffset() int {
	maxOff := len(l.entries) - l.visibleRows()
	if maxOff < 0 {
		return 0
	}
	return maxOff
}

func (l *ResultList) clampScrollOffset(off int) int {
	if off < 0 {
		return 0
	}
	maxOff := l.maxScrollOffset()
	if off > maxOff {
		return maxOff
	}
	return off
}

func (l *ResultList) scrollByRows(delta int) {
	next := l.clampScrollOffset(l.scrollOff + delta)
	if next == l.scrollOff {
		return
	}
	l.scrollOff = next
}

// SelectByLabel finds and selects the entry matching label, or first if empty.
func (l *ResultList) SelectByLabel(label string) {
	if label == "" || len(l.entries) == 0 {
		l.selected.Set(0)
		return
	}
	for i, e := range l.entries {
		if e.Label == label {
			l.selected.Set(i)
			l.scrollToSelected()
			return
		}
	}
	l.selected.Set(0)
}

// EntryAtForTest returns the entry at index i. For testing only.
func (l *ResultList) EntryAtForTest(i int) (Entry, bool) {
	if i < 0 || i >= len(l.entries) {
		return Entry{}, false
	}
	return l.entries[i].Entry, true
}

// OnClickEntry handles click selection.
func (l *ResultList) OnClickEntry(idx int) {
	if idx < 0 || idx >= len(l.entries) {
		return
	}
	l.selected.Set(idx)
	if l.onSelect != nil {
		l.onSelect(l.entries[idx].Entry)
	}
}

// Render returns the virtualized scrollable list UI node.
func (l *ResultList) Render(_ interface{}) *ui.Node {
	_ = l.gen.Get() // re-render when entries change or async icons load
	selected := l.selected.Get()
	visible := l.visibleRows()
	total := len(l.entries)

	if total == 0 {
		return ui.Col([]ui.Option{
			ui.WithInstanceKey(listKey),
			ui.ItemHeight(l.viewportHeight()),
			ui.Grow(1),
			ui.JustifyContent(flex.JustifyCenter),
			ui.AlignItems(flex.AlignItemsCenter),
		}, ui.Text("No matches", ui.WithStyle(emptyState)))
	}

	off := l.clampScrollOffset(l.scrollOff)
	l.scrollOff = off

	end := off + visible
	if end > total {
		end = total
	}
	l.preloadIconRange(off, end+iconPreloadBufferRows)

	children := make([]ui.NodeChild, 0, end-off)
	for i := off; i < end; i++ {
		e := l.entries[i]
		isSel := i == selected
		children = append(children, l.renderRow(i, e, isSel))
	}

	scrollUp := func() { l.scrollByRows(-scrollWheelRows) }
	scrollDown := func() { l.scrollByRows(scrollWheelRows) }

	listCol := ui.Col([]ui.Option{
		ui.WithInstanceKey(listKey),
		ui.WithStyle(listSurface),
		ui.ItemHeight(l.viewportHeight()),
		ui.Grow(1),
		ui.OnScrollUp(scrollUp),
		ui.OnScrollDown(scrollDown),
	}, children...)

	if total <= visible {
		return listCol
	}

	bar := components.VerticalScrollbar(components.VerticalScrollbarConfig{
		InstanceKey: "search-tower:scrollbar",
		Total:       total,
		Visible:     visible,
		Offset:      off,
		Height:      l.viewportHeight(),
		TrackWidth:  7,
		ThumbWidth:  4,
		LineStep:    scrollWheelRows,
		Style: components.VerticalScrollbarStyles{
			Track: components.StyleFromDescriptor(listScrollbarTrack),
			Thumb: components.StyleFromDescriptor(listScrollbarThumb),
		},
		OnOffsetChange: func(next int) {
			if next == l.scrollOff {
				return
			}
			l.scrollOff = next
		},
	})
	if bar == nil {
		return listCol
	}
	return ui.Row([]ui.Option{
		ui.WithStyle(listSurface),
		ui.ItemHeight(l.viewportHeight()),
		ui.Grow(1),
	}, listCol, bar)
}

func (l *ResultList) renderRow(idx int, e RankedEntry, selected bool) *ui.Node {
	rowStyle := rowIdle
	if selected {
		rowStyle = rowNavSelected
	}

	children := make([]ui.NodeChild, 0, 8)
	if selected {
		children = append(children, ui.Spacer(
			ui.WithStyle(rowSelectedBar),
			ui.ItemWidth(resultAccentBarWidth),
			ui.ItemHeight(resultRowHeight-12),
		))
	} else {
		children = append(children, ui.Spacer(ui.ItemWidth(resultAccentBarWidth), ui.ItemHeight(1)))
	}
	children = append(children, ui.Spacer(ui.ItemWidth(11), ui.ItemHeight(1)))

	// Icon: load thumbnails asynchronously so selection navigation never blocks on disk/SVG decode.
	if l.showIcons {
		if e.Icon != "" {
			ic := l.iconFor(e.Icon)
			if pixels, w, h, ok := ic.snapshot(); ok {
				children = append(children, iconNode(e.Icon, pixels, w, h))
			} else {
				children = append(children, iconPlaceholder())
			}
		} else {
			children = append(children, iconPlaceholder())
		}

		children = append(children, ui.Spacer(ui.ItemWidth(resultRowGap), ui.ItemHeight(1)))
	}
	children = append(children, resultTextNodes(e, selected)...)
	if e.Badge != "" {
		children = append(children,
			ui.Spacer(ui.Grow(1), ui.ItemHeight(1)),
			ui.Spacer(ui.ItemWidth(10), ui.ItemHeight(1)),
			ui.Text(e.Badge,
				ui.WithStyle(rowBadge),
				ui.ItemHeight(resultBadgeHeight),
			),
		)
	}

	return ui.Row([]ui.Option{
		ui.WithStyle(rowStyle),
		ui.WithHover(rowHover),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.Gap(0),
		ui.ItemHeight(l.rowHeight),
		ui.OnClick(func() { l.OnClickEntry(idx) }),
		ui.OnKeyDown(func(evt render.Event) {
			ce, ok := evt.(core.Event)
			if !ok || ce.Type != core.EventKeyDown {
				return
			}
			kd, ok := ce.Data.(core.KeyEventData)
			if !ok {
				return
			}
			switch kd.Key {
			case "ArrowLeft":
				if l.onNavigateUp != nil {
					l.onNavigateUp()
				}
			case "ArrowRight":
				if l.onNavigateInto != nil {
					l.onNavigateInto()
				}
			}
		}),
		ui.OnScrollUp(func() { l.scrollByRows(-scrollWheelRows) }),
		ui.OnScrollDown(func() { l.scrollByRows(scrollWheelRows) }),
	}, children...)
}

func resultTextNodes(e RankedEntry, selected bool) []ui.NodeChild {
	titleStyle := rowTitleText
	if selected {
		titleStyle = rowTitleSelectedText
	}

	if e.Kind == kindCalc {
		// Calculator rows show the typed expression above its result and use a
		// single multi-line text leaf (no nested flex) for X11/headless parity.
		return []ui.NodeChild{
			ui.Text(e.Label+"\n"+e.Meta, ui.WithStyle(titleStyle), ui.Grow(1), ui.ItemHeight(calcResultLabelHeight)),
		}
	}

	description := displayDescription(e)
	if description != "" && len(e.Ranges) == 0 {
		blockStyle := rowTextBlockIdle
		if selected {
			blockStyle = rowTextBlockSelected
		}
		return []ui.NodeChild{
			ui.Col([]ui.Option{ui.WithStyle(blockStyle), ui.Grow(1), ui.ItemHeight(resultTextBlockH), ui.JustifyContent(flex.JustifyCenter)},
				ui.Text(e.Label, ui.WithStyle(titleStyle), ui.ItemHeight(resultLabelHeight)),
				ui.Text(description, ui.WithStyle(rowDescriptionText), ui.ItemHeight(resultLabelHeight)),
			),
		}
	}
	return highlightLabel(e.Label, e.Ranges)
}

func displayDescription(e RankedEntry) string {
	description := e.Description
	if description == "" && e.Kind != "" && e.Kind != kindDrun {
		description = e.Meta
	}
	const maxRunes = 44
	runes := []rune(description)
	if len(runes) <= maxRunes {
		return description
	}
	return string(runes[:maxRunes-3]) + "..."
}

func iconPlaceholder() *ui.Node {
	return iconFrame(ui.Spacer(ui.ItemWidth(resultIconSize), ui.ItemHeight(resultIconSize)))
}

func iconNode(source string, pixels []byte, width, height int) *ui.Node {
	return iconFrame(&ui.Node{
		Kind: ui.KindImage,
		Props: &ui.ImageProps{
			Source:    source,
			Pixels:    pixels,
			ImgWidth:  width,
			ImgHeight: height,
		},
		Item: &flex.Item{Width: resultIconSize, Height: resultIconSize},
	})
}

func iconFrame(child ui.NodeChild) *ui.Node {
	return ui.Row([]ui.Option{
		ui.WithStyle(rowIconFrame),
		ui.ItemWidth(resultIconFrameSize),
		ui.ItemHeight(resultIconFrameSize),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifyCenter),
	}, child)
}

func (l *ResultList) preloadVisibleIcons() {
	visible := l.visibleRows()
	off := l.clampScrollOffset(l.scrollOff)
	l.preloadIconRange(off, off+visible+iconPreloadBufferRows)
}

func (l *ResultList) preloadIconRange(start, end int) {
	if start < 0 {
		start = 0
	}
	if end > len(l.entries) {
		end = len(l.entries)
	}
	for i := start; i < end; i++ {
		if l.entries[i].Icon != "" {
			l.iconFor(l.entries[i].Icon)
		}
	}
}

func (l *ResultList) iconFor(source string) *resultIcon {
	ic := l.iconCache[source]
	if ic != nil {
		return ic
	}
	ic = &resultIcon{}
	l.iconCache[source] = ic
	go l.loadIcon(source, ic)
	return ic
}

func (l *ResultList) loadIcon(source string, ic *resultIcon) {
	pixels, width, height, err := toolkitimage.DefaultProvider().Load(source)
	if err != nil {
		ic.fail()
		core.EmitError("searchtower icon load", &ferror.FrameError{
			Op:       "load icon",
			Cause:    err,
			Input:    source,
			Severity: ferror.SevWarn,
			Source:   sourceName,
		})
		return
	}
	thumb, ok := scaleIconPixels(pixels, width, height, resultIconSize, resultIconSize)
	if !ok {
		ic.fail()
		core.EmitError("searchtower icon load", &ferror.FrameError{
			Op:       "thumbnail icon",
			Cause:    fmt.Errorf("invalid pixel buffer: len=%d width=%d height=%d", len(pixels), width, height),
			Input:    source,
			Severity: ferror.SevWarn,
			Source:   sourceName,
		})
		return
	}
	ic.set(thumb, resultIconSize, resultIconSize)
	l.bumpGen()
}

func scaleIconPixels(src []byte, srcW, srcH, dstW, dstH int) ([]byte, bool) {
	if srcW <= 0 || srcH <= 0 || dstW <= 0 || dstH <= 0 {
		return nil, false
	}
	if len(src) < srcW*srcH*4 {
		return nil, false
	}
	dst := make([]byte, dstW*dstH*4)
	for y := 0; y < dstH; y++ {
		sy := y * srcH / dstH
		for x := 0; x < dstW; x++ {
			sx := x * srcW / dstW
			si := (sy*srcW + sx) * 4
			di := (y*dstW + x) * 4
			copy(dst[di:di+4], src[si:si+4])
		}
	}
	return dst, true
}

// highlightLabel splits the label into matched and unmatched text nodes.
// Unmatched spans use the row title color. Matched spans use cyan accent.
func highlightLabel(label string, ranges []MatchRange) []ui.NodeChild {
	base := textPrimary

	if len(ranges) == 0 {
		return []ui.NodeChild{
			ui.Text(label, ui.WithStyle(rowTitleText), ui.ItemHeight(resultLabelHeight)),
		}
	}

	// Sort and merge overlapping/adjacent ranges.
	merged := mergeRanges(ranges)

	children := make([]ui.NodeChild, 0, len(merged)*2+1)
	pos := 0
	for _, mr := range merged {
		if mr.Start > pos {
			// Unmatched segment before match.
			seg := label[pos:mr.Start]
			children = append(children, ui.Text(seg, ui.WithStyle(ui.NewStyle(ui.Foreground(base))), ui.ItemHeight(resultLabelHeight)))
		}
		// Matched segment.
		seg := label[mr.Start:mr.End]
		children = append(children, ui.Text(seg, ui.WithStyle(ui.NewStyle(ui.Foreground(accent))), ui.ItemHeight(resultLabelHeight)))
		pos = mr.End
	}
	if pos < len(label) {
		// Unmatched segment after last match.
		children = append(children, ui.Text(label[pos:], ui.WithStyle(ui.NewStyle(ui.Foreground(base))), ui.ItemHeight(resultLabelHeight)))
	}

	return children
}

// mergeRanges sorts and merges overlapping or adjacent ranges.
func mergeRanges(ranges []MatchRange) []MatchRange {
	if len(ranges) <= 1 {
		return ranges
	}
	sorted := make([]MatchRange, len(ranges))
	copy(sorted, ranges)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Start < sorted[j].Start })

	merged := make([]MatchRange, 0, len(sorted))
	cur := sorted[0]
	for i := 1; i < len(sorted); i++ {
		if sorted[i].Start <= cur.End {
			// Overlapping or adjacent — merge.
			if sorted[i].End > cur.End {
				cur.End = sorted[i].End
			}
		} else {
			merged = append(merged, cur)
			cur = sorted[i]
		}
	}
	merged = append(merged, cur)
	return merged
}
