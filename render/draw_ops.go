// Package render provides draw operation types and helpers for platform-neutral rendering.
package render

// DrawOpType classifies a draw operation beyond the render node Kind.
// These are platform-neutral operation categories that headless and X11
// renderers can both interpret.
type DrawOpType uint8

const (
	DrawOpFill    DrawOpType = iota // Fill a rectangular area with a color
	DrawOpText                      // Render text at a position
	DrawOpRect                      // Draw a rectangle outline
	DrawOpClear                     // Clear/erase a region
	DrawOpUnknown                   // Unspecified or unrecognized operation
)

// String returns a human-readable name for the draw op type.
func (t DrawOpType) String() string {
	switch t {
	case DrawOpFill:
		return "Fill"
	case DrawOpText:
		return "Text"
	case DrawOpRect:
		return "Rect"
	case DrawOpClear:
		return "Clear"
	default:
		return "Unknown"
	}
}

// Valid reports whether t is a known DrawOpType.
func (t DrawOpType) Valid() bool {
	return t >= DrawOpFill && t <= DrawOpUnknown
}

// DrawFillPayload carries data for a fill operation.
type DrawFillPayload struct {
	X, Y, Width, Height int
	Color               uint32 // packed RGBA color
}

// DrawTextPayload carries data for a text operation.
type DrawTextPayload struct {
	X, Y   int
	Text   string
	Size   int // font size in points or pixels
	Color  uint32
	Bold   bool
	Italic bool
}

// DrawRectPayload carries data for a rectangle outline operation.
type DrawRectPayload struct {
	X, Y, Width, Height int
	StrokeWidth         int
	Color               uint32
}
