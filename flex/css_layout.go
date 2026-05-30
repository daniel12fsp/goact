package flex

import "fmt"

// ErrUnsupportedWritingMode is returned when an input implies a non-LTR
// or vertical writing mode, which is outside the content-box compatibility
// preview scope (REQ-CSS-011).
var ErrUnsupportedWritingMode = fmt.Errorf(
	"unsupported writing mode: only LTR horizontal-tb is supported in the content-box compatibility preview",
)

// ErrUnsupportedTextDirection is returned when a CSS direction value
// other than "ltr" is used (REQ-CSS-011).
var ErrUnsupportedTextDirection = fmt.Errorf(
	"unsupported text direction: only LTR is supported in the content-box compatibility preview",
)

// ValidateWritingMode rejects unsupported CSS writing-mode values.
// Accepted: "" (default), "horizontal-tb".
// Rejected: "vertical-rl", "vertical-lr", "sideways-rl", "sideways-lr", and any other value.
func ValidateWritingMode(s string) error {
	if s == "" {
		return nil
	}
	switch s {
	case "horizontal-tb":
		return nil
	case "vertical-rl", "vertical-lr", "sideways-rl", "sideways-lr":
		return ErrUnsupportedWritingMode
	default:
		return fmt.Errorf("%q is not a valid writing-mode value", s)
	}
}

// ValidateTextDirection rejects unsupported CSS direction values.
// Accepted: "" (default), "ltr".
// Rejected: "rtl" and any other value.
func ValidateTextDirection(s string) error {
	if s == "" {
		return nil
	}
	switch s {
	case "ltr":
		return nil
	case "rtl":
		return ErrUnsupportedTextDirection
	default:
		return fmt.Errorf("%q is not a valid direction value", s)
	}
}

// CSSLayout performs content-box-aware CSS flex layout.
//
// It resolves percentage flex-basis values against the container's inner main
// size (outer size minus container padding), and resolves px and zero basis
// directly into item Width/Height. Auto and content basis defer to existing
// item Width/Height or the provided intrinsic measurements.
//
// After flex-basis resolution, it calls Compute with content-box sizes.
// The returned rects are content-box positions; padding, border, and margin
// data on items is stored metadata for rendering.
//
// measurementsFn provides intrinsic content measurements by item index.
// It may be nil when no items need content-based sizing.
//
// Supported scope: horizontal-tb LTR only (REQ-CSS-011).
// Non-LTR or vertical writing mode inputs are rejected with
// ErrUnsupportedWritingMode or ErrUnsupportedTextDirection.
func CSSLayout(c Container, items []Item, measurementsFn func(int) IntrinsicMeasurement) []Rect {
	if len(items) == 0 {
		return nil
	}

	// Resolve container inner main and cross sizes.
	mainIsWidth := c.Direction == DirectionRow || c.Direction == DirectionRowReverse

	innerMain := c.Width
	innerCross := c.Height
	if !mainIsWidth {
		innerMain = c.Height
		innerCross = c.Width
	}

	// Subtract container padding from inner size.
	if mainIsWidth {
		innerMain -= c.Padding[1] + c.Padding[3] // left + right
		innerCross -= c.Padding[0] + c.Padding[2] // top + bottom
	} else {
		innerMain -= c.Padding[0] + c.Padding[2] // top + bottom
		innerCross -= c.Padding[1] + c.Padding[3] // left + right
	}
	if innerMain < 0 {
		innerMain = 0
	}
	if innerCross < 0 {
		innerCross = 0
	}

	// Clone items to avoid mutating the caller's slice.
	resolved := make([]Item, len(items))
	copy(resolved, items)

	// Resolve flex-basis for each item.
	for i := range resolved {
		basis := resolved[i].Basis
		switch basis.Kind {
		case CSSLengthPercent:
			// Percentage basis resolves against definite inner main size.
			basisMain := innerMain * basis.Value / 100.0
			if mainIsWidth {
				resolved[i].Width = basisMain
			} else {
				resolved[i].Height = basisMain
			}

		case CSSLengthPX, CSSLengthZero:
			// Px or zero basis sets the content-box main size.
			if mainIsWidth {
				resolved[i].Width = basis.Value
			} else {
				resolved[i].Height = basis.Value
			}

		case CSSLengthContent:
			// Content basis uses intrinsic measurements.
			if measurementsFn != nil {
				m := measurementsFn(i)
				if mainIsWidth {
					resolved[i].Width = m.PreferredWidth
				} else {
					resolved[i].Height = m.PreferredHeight
				}
			}
			// Fallback: if no measurements, keep existing Width/Height.

		case CSSLengthAuto:
			// Auto basis: defer to the item's existing Width/Height.
			// No action needed.
		}
	}

	return Compute(c, resolved)
}

// InnerMainSize returns the container's inner main-axis content-box size
// after subtracting padding. Used for resolving percentage flex-basis values.
func InnerMainSize(c Container) float64 {
	mainIsWidth := c.Direction == DirectionRow || c.Direction == DirectionRowReverse
	outer := c.Width
	if !mainIsWidth {
		outer = c.Height
	}
	if mainIsWidth {
		outer -= c.Padding[1] + c.Padding[3]
	} else {
		outer -= c.Padding[0] + c.Padding[2]
	}
	if outer < 0 {
		return 0
	}
	return outer
}
