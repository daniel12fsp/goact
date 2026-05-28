package core

// CursorShape represents the visual cursor appearance on screen.
type CursorShape int

const (
	CursorArrow      CursorShape = iota
	CursorText                   // I-beam for text selection
	CursorHand                   // Hand for clickable items
	CursorCrosshair              // Crosshair for precision
	CursorPointer                // Pointer / link cursor
	CursorWait                   // Busy / loading
	CursorResizeNS               // Vertical resize
	CursorResizeEW               // Horizontal resize
	CursorNotAllowed             // Action not permitted
)

// String returns the CSS-like cursor name.
func (c CursorShape) String() string {
	switch c {
	case CursorArrow:
		return "arrow"
	case CursorText:
		return "text"
	case CursorHand:
		return "hand"
	case CursorCrosshair:
		return "crosshair"
	case CursorPointer:
		return "pointer"
	case CursorWait:
		return "wait"
	case CursorResizeNS:
		return "resize-ns"
	case CursorResizeEW:
		return "resize-ew"
	case CursorNotAllowed:
		return "not-allowed"
	default:
		return "arrow"
	}
}
