package core

const DefaultCaretPaddingPx = 4

// InputAlignment controls horizontal text anchoring when input content fits.
type InputAlignment uint8

const (
	// InputAlignStart anchors text to the logical start edge (left for LTR).
	InputAlignStart InputAlignment = iota
	// InputAlignEnd anchors text to the logical end edge (right for RTL/trailing UI).
	InputAlignEnd
	// InputAlignCenter centers text horizontally within its container.
	InputAlignCenter
)

// TextContentWidth returns the rendered text width from per-rune advances.
func TextContentWidth(advances []int) int {
	w := 0
	for _, adv := range advances {
		if adv > 0 {
			w += adv
		}
	}
	return w
}

// CursorPixelOffset returns the caret x offset for a rune cursor position.
func CursorPixelOffset(advances []int, cursor int) int {
	if cursor < 0 {
		cursor = 0
	}
	if cursor > len(advances) {
		cursor = len(advances)
	}
	w := 0
	for i := 0; i < cursor; i++ {
		if advances[i] > 0 {
			w += advances[i]
		}
	}
	return w
}

// ScrollToCaret returns the horizontal scroll offset that keeps cursorX visible.
// All positions are content-local pixels. Padding is the desired caret inset from
// the viewport edge while typing or moving across overflow.
func ScrollToCaret(cursorX, viewportWidth, currentScroll, contentWidth, padding int) int {
	if viewportWidth <= 0 {
		return 0
	}
	caretExtent := cursorX + 1 // include the 1px caret; x==viewportWidth is clipped.
	if caretExtent < contentWidth {
		caretExtent = contentWidth
	}
	if caretExtent <= viewportWidth {
		return 0
	}
	if padding < 0 {
		padding = 0
	}
	if padding*2 >= viewportWidth {
		padding = 0
	}
	maxScroll := caretExtent - viewportWidth
	next := currentScroll
	if cursorX < currentScroll+padding {
		next = cursorX - padding
	} else if cursorX >= currentScroll+viewportWidth-padding {
		next = cursorX - viewportWidth + padding + 1
	}
	return clampInputInt(next, 0, maxScroll)
}

// EnsureInputCursorVisible returns a scroll offset for cursor and advances.
func EnsureInputCursorVisible(cursor, viewportWidth, currentScroll int, advances []int) int {
	contentWidth := TextContentWidth(advances)
	cursorX := CursorPixelOffset(advances, cursor)
	return ScrollToCaret(cursorX, viewportWidth, currentScroll, contentWidth, DefaultCaretPaddingPx)
}

// ClampInputScrollOffset clamps scroll to the valid [0, contentWidth-viewportWidth]
// range and resets to zero when content fits.
func ClampInputScrollOffset(scroll, viewportWidth int, advances []int) int {
	contentWidth := TextContentWidth(advances)
	if viewportWidth <= 0 || contentWidth <= viewportWidth {
		return 0
	}
	return clampInputInt(scroll, 0, contentWidth-viewportWidth)
}

func clampInputInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
