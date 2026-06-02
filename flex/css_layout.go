package flex

import (
	"fmt"
	"math"
)

// MarginAutoSentinel is stored in Item.Margin to indicate a CSS "auto" margin.
// Valid CSS margin values are non-negative, so a negative sentinel is unambiguous.
const MarginAutoSentinel float64 = -1

// isMarginMainAuto reports whether the start (left/top) or end (right/bottom)
// side has an auto margin on the main axis.
func isMarginMainAuto(it Item, mainIsWidth bool) (startAuto, endAuto bool) {
	if mainIsWidth {
		// [top, right, bottom, left]
		return it.Margin[3] == MarginAutoSentinel, it.Margin[1] == MarginAutoSentinel
	}
	// [top, right, bottom, left]
	return it.Margin[0] == MarginAutoSentinel, it.Margin[2] == MarginAutoSentinel
}

// isMarginCrossAuto reports whether the start or end side has an auto
// margin on the cross axis.
func isMarginCrossAuto(it Item, mainIsWidth bool) (startAuto, endAuto bool) {
	if mainIsWidth {
		// [top, right, bottom, left]
		return it.Margin[0] == MarginAutoSentinel, it.Margin[2] == MarginAutoSentinel
	}
	// [top, right, bottom, left]
	return it.Margin[3] == MarginAutoSentinel, it.Margin[1] == MarginAutoSentinel
}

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
		innerMain -= c.Padding[1] + c.Padding[3]  // left + right
		innerCross -= c.Padding[0] + c.Padding[2] // top + bottom
	} else {
		innerMain -= c.Padding[0] + c.Padding[2]  // top + bottom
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

	rects := Compute(c, resolved)

	// Compute already applied direction reversal. Un-reverse to logical
	// LTR/TTB space before resolving auto margins, then re-reverse.
	reversed := c.Direction == DirectionRowReverse || c.Direction == DirectionColumnReverse
	if reversed {
		for i := range rects {
			if mainIsWidth {
				rects[i].X = innerMain - rects[i].X - rects[i].Width
			} else {
				rects[i].Y = innerMain - rects[i].Y - rects[i].Height
			}
		}
	}

	resolveAutoMarginsMain(rects, resolved, c, innerMain, mainIsWidth)

	if reversed {
		for i := range rects {
			if mainIsWidth {
				rects[i].X = innerMain - rects[i].X - rects[i].Width
			} else {
				rects[i].Y = innerMain - rects[i].Y - rects[i].Height
			}
		}
	}

	// Resolve baseline alignment.
	resolveBaselineAlignment(rects, resolved, c, innerCross, mainIsWidth, measurementsFn)

	return rects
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

// resolveAutoMarginsMain re-positions items within each line to account for
// CSS auto margins on the main axis. Auto margins absorb free space before
// justify-content distribution.
//
// rects is modified in place. Items without auto margins on the main axis
// keep their positions from Compute; items with auto margins are shifted
// according to the standard auto-margin algorithm.
func resolveAutoMarginsMain(rects []Rect, items []Item, c Container, innerMain float64, mainIsWidth bool) {
	n := len(rects)
	if n == 0 || (c.Wrap != WrapNoWrap && innerMain <= 0) {
		return
	}

	// Check if any item has auto margins on the main axis.
	hasAuto := false
	for i := 0; i < n && !hasAuto; i++ {
		start, end := isMarginMainAuto(items[i], mainIsWidth)
		hasAuto = start || end
	}
	if !hasAuto {
		return
	}

	// Group items into lines by cross-axis position.
	// Lines are identified by a bucket key (rounded cross position).
	// For simplicity, use cross-start (Y for rows, X for columns).
	const epsilon = 0.5

	type lineEntry struct {
		indices []int
	}
	var lines []lineEntry
	lineEnd := -epsilon - 1

	// Pre-compute an ordering by cross-start.
	// For a single line (no wrap), all items are in one line.
	// For wrapped layouts, group by cross-start position.
	if c.Wrap == WrapNoWrap || innerMain >= 0 {
		// Single line: all items in one line.
		idx := make([]int, n)
		for i := range idx {
			idx[i] = i
		}
		lines = append(lines, lineEntry{indices: idx})
	} else {
		// Group by cross-start position.
		for i := 0; i < n; i++ {
			var crossStart float64
			if mainIsWidth {
				crossStart = rects[i].Y
			} else {
				crossStart = rects[i].X
			}
			if crossStart > lineEnd+epsilon || len(lines) == 0 {
				lines = append(lines, lineEntry{})
			}
			lines[len(lines)-1].indices = append(lines[len(lines)-1].indices, i)
			lineEnd = crossStart
		}
	}

	for _, line := range lines {
		if len(line.indices) < 1 {
			continue
		}
		resolveAutoMarginsLine(rects, items, c, line.indices, innerMain, mainIsWidth)
	}
}

// resolveAutoMarginsLine re-positions items within a single line for auto
// margins on the main axis. Available free space after grow/shrink is
// distributed among auto-margin sides.
func resolveAutoMarginsLine(rects []Rect, items []Item, c Container, indices []int, containerMain float64, mainIsWidth bool) {
	// Compute total used main space and count auto-margin sides.
	totalUsed := 0.0
	autoSides := 0

	for _, idx := range indices {
		var mainSize float64
		if mainIsWidth {
			mainSize = rects[idx].Width
		} else {
			mainSize = rects[idx].Height
		}
		totalUsed += mainSize

		start, end := isMarginMainAuto(items[idx], mainIsWidth)
		if start {
			autoSides++
		}
		if end {
			autoSides++
		}
	}

	if autoSides == 0 {
		return
	}

	// Available free space = container main - sum of item main sizes - gaps.
	// Gaps are set by container.Gap, not item margins.
	gapCount := len(indices) - 1
	if gapCount < 0 {
		gapCount = 0
	}
	available := containerMain - totalUsed - float64(gapCount)*c.Gap // need c here
	if available < 0 {
		available = 0
	}

	perSide := available / float64(autoSides)

	// Re-position items within the line, overriding justify-content.
	pos := 0.0
	for _, idx := range indices {
		start, end := isMarginMainAuto(items[idx], mainIsWidth)

		if start {
			pos += perSide
		}

		var mainSize float64
		if mainIsWidth {
			mainSize = rects[idx].Width
			rects[idx].X = pos
		} else {
			mainSize = rects[idx].Height
			rects[idx].Y = pos
		}
		pos += mainSize

		if end {
			pos += perSide
		}
	}
}

// resolveBaselineAlignment adjusts cross-axis positions for items with
// baseline alignment. Items without a real baseline synthesize one from
// their cross size.
//
// measurementsFn may be nil; items without baseline data use the synthesized
// baseline (bottom of the content box / cross size).
func resolveBaselineAlignment(rects []Rect, items []Item, c Container, innerCross float64, mainIsWidth bool, measurementsFn func(int) IntrinsicMeasurement) {
	// Check if any item has baseline alignment.
	hasBaselineAlign := false
	if c.AlignItems == AlignItemsBaseline {
		hasBaselineAlign = true
	} else {
		for i := range items {
			if items[i].AlignSelf != nil && *items[i].AlignSelf == AlignSelfBaseline {
				hasBaselineAlign = true
				break
			}
		}
	}
	if !hasBaselineAlign {
		return
	}

	n := len(rects)
	if n == 0 {
		return
	}

	// Group items into lines by cross-axis position.
	const epsilon = 0.5
	var lines [][]int
	lineEnd := -epsilon - 1

	if c.Wrap == WrapNoWrap {
		idx := make([]int, n)
		for i := range idx {
			idx[i] = i
		}
		lines = append(lines, idx)
	} else {
		for i := 0; i < n; i++ {
			var crossStart float64
			if mainIsWidth {
				crossStart = rects[i].Y
			} else {
				crossStart = rects[i].X
			}
			if crossStart > lineEnd+epsilon || len(lines) == 0 {
				lines = append(lines, []int{})
			}
			lines[len(lines)-1] = append(lines[len(lines)-1], i)
			lineEnd = crossStart
		}
	}

	for _, indices := range lines {
		resolveBaselineLine(rects, items, c, indices, innerCross, mainIsWidth, measurementsFn)
	}
}

// resolveBaselineLine aligns items within a single line using their
// first baseline offset.
func resolveBaselineLine(rects []Rect, items []Item, c Container, indices []int, lineCross float64, mainIsWidth bool, measurementsFn func(int) IntrinsicMeasurement) {
	if len(indices) == 0 {
		return
	}

	// Determine which items have baseline alignment in this line.
	type baselineInfo struct {
		offset    float64 // baseline offset from the item's top/content-box top
		crossSize float64
		idx       int
	}

	baselineItems := make([]baselineInfo, 0, len(indices))
	maxBaselineOffset := 0.0

	for _, idx := range indices {
		// Determine if this item should use baseline alignment.
		useBaseline := false
		if items[idx].AlignSelf != nil {
			as := *items[idx].AlignSelf
			useBaseline = as == AlignSelfBaseline || (as == AlignSelfAuto && c.AlignItems == AlignItemsBaseline)
		} else {
			useBaseline = c.AlignItems == AlignItemsBaseline
		}

		if !useBaseline {
			continue
		}

		var crossSize float64
		if mainIsWidth {
			crossSize = rects[idx].Height
		} else {
			crossSize = rects[idx].Width
		}

		// Get baseline offset.
		baselineOffset := crossSize // default: synthesize from border box (bottom of content)
		if measurementsFn != nil {
			m := measurementsFn(idx)
			if m.HasBaseline {
				baselineOffset = m.FirstBaseline
			}
		}

		if baselineOffset > maxBaselineOffset {
			maxBaselineOffset = baselineOffset
		}

		baselineItems = append(baselineItems, baselineInfo{
			offset:    baselineOffset,
			crossSize: crossSize,
			idx:       idx,
		})
	}

	if len(baselineItems) == 0 {
		return
	}

	// Align items: each item's baseline should sit at the max baseline offset.
	// The item's cross-start is adjusted so that its baseline lines up.
	// Items not using baseline alignment retain their original cross-start.
	// Items using baseline alignment get their cross-start adjusted.
	for _, bi := range baselineItems {
		// Desired: baselineOffset from item top aligns with maxBaselineOffset
		// from line top. So item top = maxBaselineOffset - bi.offset.
		crossStart := maxBaselineOffset - bi.offset
		if crossStart < 0 {
			crossStart = 0
		}
		if mainIsWidth {
			rects[bi.idx].Y = math.Floor(crossStart)
		} else {
			rects[bi.idx].X = math.Floor(crossStart)
		}
	}
}
