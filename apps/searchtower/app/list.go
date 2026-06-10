package app

import (
	"toolkit/flex"
	"toolkit/ui"
)

const listKey = "search-tower:list"

// ResultList renders the filtered entry list with selection and scroll support.
type ResultList struct {
	entries    []RankedEntry
	selected   int // index into entries, -1 = none
	scrollOff  int
	viewHeight float64
	rowHeight  float64

	// Callbacks
	onSelect func(entry Entry)
	onDirty  func()
}

// NewResultList creates a result list with the given viewport height.
func NewResultList(viewHeight float64) *ResultList {
	return &ResultList{
		selected:   -1,
		viewHeight: viewHeight,
		rowHeight:  36,
	}
}

// NodeIdentity returns the instance key.
func (l *ResultList) NodeIdentity() string { return listKey }

// SetEntries replaces the displayed entries and resets selection to first.
func (l *ResultList) SetEntries(entries []RankedEntry) {
	l.entries = entries
	if len(entries) > 0 {
		l.selected = 0
	} else {
		l.selected = -1
	}
	l.scrollOff = 0
}

// Selected returns the currently selected entry, or zero value if none.
func (l *ResultList) Selected() (Entry, bool) {
	if l.selected < 0 || l.selected >= len(l.entries) {
		return Entry{}, false
	}
	return l.entries[l.selected].Entry, true
}

// MoveSelection moves the highlight by delta rows.
func (l *ResultList) MoveSelection(delta int) {
	if len(l.entries) == 0 {
		return
	}
	newIdx := l.selected + delta
	if newIdx < 0 {
		newIdx = 0
	}
	if newIdx >= len(l.entries) {
		newIdx = len(l.entries) - 1
	}
	if newIdx != l.selected {
		l.selected = newIdx
		l.scrollToSelected()
		if l.onDirty != nil {
			l.onDirty()
		}
	}
}

func (l *ResultList) scrollToSelected() {
	if l.selected < 0 {
		return
	}
	visible := int(l.viewHeight / l.rowHeight)
	if visible < 1 {
		visible = 1
	}
	if l.selected < l.scrollOff {
		l.scrollOff = l.selected
	} else if l.selected >= l.scrollOff+visible {
		l.scrollOff = l.selected - visible + 1
	}
}

// SelectByLabel finds and selects the entry matching label, or first if empty.
func (l *ResultList) SelectByLabel(label string) {
	if label == "" || len(l.entries) == 0 {
		l.selected = 0
		return
	}
	for i, e := range l.entries {
		if e.Label == label {
			l.selected = i
			l.scrollToSelected()
			return
		}
	}
	l.selected = 0
}

// OnClickEntry handles click selection.
func (l *ResultList) OnClickEntry(idx int) {
	if idx < 0 || idx >= len(l.entries) {
		return
	}
	l.selected = idx
	if l.onDirty != nil {
		l.onDirty()
	}
	if l.onSelect != nil {
		l.onSelect(l.entries[idx].Entry)
	}
}

// Render returns the virtualized scrollable list UI node.
func (l *ResultList) Render(props ui.ComponentProps) *ui.Node {
	visible := int(l.viewHeight / l.rowHeight)
	if visible < 1 {
		visible = 1
	}

	total := len(l.entries)
	maxOff := total - visible
	if maxOff < 0 {
		maxOff = 0
	}
	off := l.scrollOff
	if off > maxOff {
		off = maxOff
	}
	if off < 0 {
		off = 0
	}

	end := off + visible
	if end > total {
		end = total
	}

	children := make([]ui.NodeChild, 0, end-off)
	for i := off; i < end; i++ {
		e := l.entries[i]
		isSel := i == l.selected
		children = append(children, l.renderRow(i, e, isSel))
	}

	return ui.Col([]ui.Option{
		ui.WithInstanceKey(listKey),
		ui.ItemHeight(l.viewHeight),
		ui.Grow(1),
		ui.OnScrollUp(func() {
			if l.scrollOff > 0 {
				l.scrollOff--
				if l.onDirty != nil {
					l.onDirty()
				}
			}
		}),
		ui.OnScrollDown(func() {
			if l.scrollOff < maxOff {
				l.scrollOff++
				if l.onDirty != nil {
					l.onDirty()
				}
			}
		}),
	}, children...)
}

func (l *ResultList) renderRow(idx int, e RankedEntry, selected bool) *ui.Node {
	rowStyle := rowIdle
	if selected {
		rowStyle = rowSelected
	}

	return ui.Row([]ui.Option{
		ui.WithStyle(rowStyle),
		ui.WithHover(rowHover),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.Gap(8),
		ui.ItemHeight(l.rowHeight),
		ui.Grow(1),
		ui.OnClick(func() { l.OnClickEntry(idx) }),
	},
		ui.Text(e.Icon, ui.WithStyle(ui.NewStyle(ui.Foreground(accent), ui.FontSize(14)))),
		ui.Text(e.Label, ui.WithStyle(ui.NewStyle())),
		ui.Text(e.Meta, ui.WithStyle(metaText), ui.Grow(1)),
	)
}
