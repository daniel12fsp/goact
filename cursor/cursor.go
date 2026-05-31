package cursor

// Shape represents the visual cursor appearance on screen.
type Shape int

const (
	Arrow      Shape = iota // default pointer arrow
	Text                     // I-beam for text selection
	Hand                     // Hand for clickable items
	Crosshair                // Crosshair for precision
	Pointer                  // Pointer / link cursor
	Wait                     // Busy / loading
	ResizeNS                 // Vertical resize
	ResizeEW                 // Horizontal resize
	NotAllowed               // Action not permitted
)

// String returns the CSS-like cursor name.
func (c Shape) String() string {
	switch c {
	case Arrow:
		return "arrow"
	case Text:
		return "text"
	case Hand:
		return "hand"
	case Crosshair:
		return "crosshair"
	case Pointer:
		return "pointer"
	case Wait:
		return "wait"
	case ResizeNS:
		return "resize-ns"
	case ResizeEW:
		return "resize-ew"
	case NotAllowed:
		return "not-allowed"
	default:
		return "arrow"
	}
}
