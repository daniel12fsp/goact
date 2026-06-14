package components

// ScrollEventType names component-level scroll events using HTML-like names.
type ScrollEventType string

const ScrollEventScroll ScrollEventType = "scroll"

// ScrollEvent reports a scroll offset change.
type ScrollEvent struct {
	Type   ScrollEventType
	Offset int
}

// ScrollModel owns reusable vertical item-scroll state.
type ScrollModel struct {
	Total    int
	Visible  int
	Offset   int
	LineStep int
}

// NewScrollModel creates a clamped vertical item-scroll model.
func NewScrollModel(total, visible, offset, lineStep int) ScrollModel {
	m := ScrollModel{Total: total, Visible: visible, Offset: offset, LineStep: lineStep}
	m.Normalize()
	return m
}

// Normalize fills defaults and clamps Offset.
func (m *ScrollModel) Normalize() {
	if m.Visible < 1 {
		m.Visible = 1
	}
	if m.LineStep < 1 {
		m.LineStep = defaultScrollbarLineStep
	}
	m.Offset = m.Clamp(m.Offset)
}

// MaxOffset returns the largest valid offset.
func (m ScrollModel) MaxOffset() int {
	maxOffset := m.Total - m.Visible
	if maxOffset < 0 {
		return 0
	}
	return maxOffset
}

// Clamp clamps offset into the valid range.
func (m ScrollModel) Clamp(offset int) int {
	if offset < 0 {
		return 0
	}
	if maxOffset := m.MaxOffset(); offset > maxOffset {
		return maxOffset
	}
	return offset
}

// SetOffset updates Offset and returns a Scroll event when it changed.
func (m *ScrollModel) SetOffset(offset int) []ScrollEvent {
	m.Normalize()
	next := m.Clamp(offset)
	if next == m.Offset {
		return nil
	}
	m.Offset = next
	return []ScrollEvent{{Type: ScrollEventScroll, Offset: next}}
}

// ScrollBy moves by delta items.
func (m *ScrollModel) ScrollBy(delta int) []ScrollEvent {
	return m.SetOffset(m.Offset + delta)
}

// ScrollLines moves by line steps.
func (m *ScrollModel) ScrollLines(lines int) []ScrollEvent {
	return m.ScrollBy(lines * m.LineStep)
}

// Page moves by viewport-sized pages.
func (m *ScrollModel) Page(pages int) []ScrollEvent {
	return m.ScrollBy(pages * m.Visible)
}
