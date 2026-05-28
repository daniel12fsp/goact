package x11

import "toolkit/core"

// DefaultDPI is the standard dots-per-inch assumed when the X11 display
// server does not report physical dimensions.
const DefaultDPI = 96.0

// DPIConfig holds horizontal and vertical DPI values.
type DPIConfig struct {
	X float64
	Y float64
}

// NormalizeDPIConfig clamps zero/negative DPI values to DefaultDPI.
func NormalizeDPIConfig(dpi *DPIConfig) {
	if dpi.X <= 0 {
		dpi.X = DefaultDPI
	}
	if dpi.Y <= 0 {
		dpi.Y = DefaultDPI
	}
}

// X11 cursor font name constants (strings usable with XCreateFontCursor
// via the "cursor" font).
const (
	XCursorArrow      = "left_ptr"
	XCursorText       = "xterm"
	XCursorHand       = "hand1"
	XCursorCrosshair  = "crosshair"
	XCursorPointer    = "hand2"
	XCursorWait       = "watch"
	XCursorResizeNS   = "sb_v_double_arrow"
	XCursorResizeEW   = "sb_h_double_arrow"
	XCursorNotAllowed = "X_cursor"
)

// XCursorArrowDefault is the cursor name returned for unknown shapes.
const XCursorArrowDefault = XCursorArrow

// MapCursor converts a core.CursorShape to an X11 cursor font name.
func MapCursor(shape core.CursorShape) string {
	switch shape {
	case core.CursorArrow:
		return XCursorArrow
	case core.CursorText:
		return XCursorText
	case core.CursorHand:
		return XCursorHand
	case core.CursorCrosshair:
		return XCursorCrosshair
	case core.CursorPointer:
		return XCursorPointer
	case core.CursorWait:
		return XCursorWait
	case core.CursorResizeNS:
		return XCursorResizeNS
	case core.CursorResizeEW:
		return XCursorResizeEW
	case core.CursorNotAllowed:
		return XCursorNotAllowed
	default:
		return XCursorArrowDefault
	}
}

// ---------------------------------------------------------------------------
// Seam types for injectable function pointers (fake-adapter pattern).
// ---------------------------------------------------------------------------

// ConfigNormalizer is a function that normalises a WindowConfig in-place.
type ConfigNormalizer func(cfg *core.WindowConfig)

// DPIFunc is a function that returns the current DPI configuration.
type DPIFunc func() DPIConfig

// CursorMapper maps a core.CursorShape to an X11 cursor font name.
type CursorMapper func(shape core.CursorShape) string

// EventNormalizer converts a raw X11 platform event into a NormalizedEvent.
type EventNormalizer func(ev X11Event) NormalizedEvent

// Seams groups injectable function pointers that decouple X11 platform code
// from production implementations. Each field can be replaced in tests with a
// fake to enable deterministic, display-independent verification.
type Seams struct {
	NormalizeConfig ConfigNormalizer
	GetDPI          DPIFunc
	MapCursor       CursorMapper
	NormalizeEvent  EventNormalizer
}

// DefaultSeams returns a Seams value wired to production implementations.
//
// Use in production driver code. Tests replace individual fields with fakes.
func DefaultSeams() Seams {
	return Seams{
		NormalizeConfig: func(cfg *core.WindowConfig) { cfg.Normalize() },
		GetDPI: func() DPIConfig {
			return DPIConfig{X: DefaultDPI, Y: DefaultDPI}
		},
		MapCursor:      MapCursor,
		NormalizeEvent: NormalizeEvent,
	}
}
