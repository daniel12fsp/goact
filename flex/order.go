package flex

import "sort"

// VisualOrder returns source indices sorted by CSS order (ascending),
// preserving source order for equal order values.
// The orders slice must have the same length as the caller's item list.
// Result[i] is the source index of the item that should appear at
// visual (paint) position i.
//
// Example:
//
//	items := []Item{a, b, c}
//	orders := []int{2, 1, 3}
//	// VisualOrder(orders) => [1, 0, 2]
//	// Paint order: b (source 1), a (source 0), c (source 2)
func VisualOrder(orders []int) []int {
	n := len(orders)
	if n == 0 {
		return nil
	}

	// Build index slice sorted by (order, sourceIndex).
	indices := make([]int, n)
	for i := range indices {
		indices[i] = i
	}

	sort.SliceStable(indices, func(i, j int) bool {
		oi, oj := orders[indices[i]], orders[indices[j]]
		return oi < oj
	})

	return indices
}

// PaintOrderFromVisual converts VisualOrder output into a paint-order lookup table.
// paintOrder[sourceIndex] returns the visual paint position for that item.
// Returns nil when visualOrder is nil or empty.
func PaintOrderFromVisual(visualOrder []int) []int {
	if len(visualOrder) == 0 {
		return nil
	}
	paintOrder := make([]int, len(visualOrder))
	for pos, srcIdx := range visualOrder {
		paintOrder[srcIdx] = pos
	}
	return paintOrder
}
