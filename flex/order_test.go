package flex

import (
	"reflect"
	"testing"
)

func TestVisualOrder_Empty(t *testing.T) {
	result := VisualOrder(nil)
	if result != nil {
		t.Errorf("VisualOrder(nil) = %v, want nil", result)
	}
	result = VisualOrder([]int{})
	if result != nil {
		t.Errorf("VisualOrder([]) = %v, want nil", result)
	}
}

func TestVisualOrder_SingleItem(t *testing.T) {
	result := VisualOrder([]int{0})
	want := []int{0}
	if !reflect.DeepEqual(result, want) {
		t.Errorf("VisualOrder([0]) = %v, want %v", result, want)
	}

	result = VisualOrder([]int{42})
	want = []int{0}
	if !reflect.DeepEqual(result, want) {
		t.Errorf("VisualOrder([42]) = %v, want %v", result, want)
	}
}

func TestVisualOrder_AscendingOrder(t *testing.T) {
	// Items already in order: order [1, 2, 3]
	result := VisualOrder([]int{1, 2, 3})
	want := []int{0, 1, 2}
	if !reflect.DeepEqual(result, want) {
		t.Errorf("VisualOrder([1,2,3]) = %v, want %v", result, want)
	}
}

func TestVisualOrder_DescendingOrder(t *testing.T) {
	// Visual order should be ascending: order [3, 1, 2] => visual [1, 2, 0]
	result := VisualOrder([]int{3, 1, 2})
	want := []int{1, 2, 0}
	if !reflect.DeepEqual(result, want) {
		t.Errorf("VisualOrder([3,1,2]) = %v, want %v", result, want)
	}
}

func TestVisualOrder_SourceOrderTiebreak(t *testing.T) {
	// Equal orders preserve source order: [3, 1, 0, 2, 4] in terms of (order, idx)
	// orders: [0, 0, 1, 1, 0] => order 0: indices 0,1,4; order 1: indices 2,3
	// sorted by (order, idx): [0, 1, 4, 2, 3]
	result := VisualOrder([]int{0, 0, 1, 1, 0})
	want := []int{0, 1, 4, 2, 3}
	if !reflect.DeepEqual(result, want) {
		t.Errorf("VisualOrder([0,0,1,1,0]) = %v, want %v", result, want)
	}
}

func TestVisualOrder_NegativeOrder(t *testing.T) {
	// Negative orders appear before zero and positive.
	// orders: [-1, 2, 0, -5] => sorted by (order, idx): [3 (-5), 0 (-1), 2 (0), 1 (2)]
	result := VisualOrder([]int{-1, 2, 0, -5})
	want := []int{3, 0, 2, 1}
	if !reflect.DeepEqual(result, want) {
		t.Errorf("VisualOrder([-1,2,0,-5]) = %v, want %v", result, want)
	}
}

func TestVisualOrder_AllEqualOrders(t *testing.T) {
	// All equal orders => preserve source order entirely.
	result := VisualOrder([]int{0, 0, 0, 0})
	want := []int{0, 1, 2, 3}
	if !reflect.DeepEqual(result, want) {
		t.Errorf("VisualOrder([0,0,0,0]) = %v, want %v", result, want)
	}
}

func TestVisualOrder_OrderAfterSourceIdempotent(t *testing.T) {
	// Running VisualOrder twice on the same inputs yields the same result.
	orders := []int{5, 3, 1, 4, 2}
	first := VisualOrder(orders)
	second := VisualOrder(orders)
	if !reflect.DeepEqual(first, second) {
		t.Errorf("VisualOrder not idempotent: first=%v second=%v", first, second)
	}
}

// --- PaintOrderFromVisual tests ---

func TestPaintOrderFromVisual_Empty(t *testing.T) {
	result := PaintOrderFromVisual(nil)
	if result != nil {
		t.Errorf("PaintOrderFromVisual(nil) = %v, want nil", result)
	}
	result = PaintOrderFromVisual([]int{})
	if result != nil {
		t.Errorf("PaintOrderFromVisual([]) = %v, want nil", result)
	}
}

func TestPaintOrderFromVisual_Basic(t *testing.T) {
	// visualOrder: source index at each visual position.
	// VisualOrder([3, 1, 2]) => [1, 2, 0]
	// PaintOrder: paintOrder[srcIdx] = visualPos
	// src 0 at visual pos 2, src 1 at visual pos 0, src 2 at visual pos 1
	visualOrder := []int{1, 2, 0}
	result := PaintOrderFromVisual(visualOrder)
	want := []int{2, 0, 1}
	if !reflect.DeepEqual(result, want) {
		t.Errorf("PaintOrderFromVisual(%v) = %v, want %v", visualOrder, result, want)
	}
}

func TestPaintOrderFromVisual_SourceOrderPreserved(t *testing.T) {
	// When all orders are equal => visualOrder = [0, 1, 2, 3]
	visualOrder := []int{0, 1, 2, 3}
	result := PaintOrderFromVisual(visualOrder)
	want := []int{0, 1, 2, 3}
	if !reflect.DeepEqual(result, want) {
		t.Errorf("PaintOrderFromVisual(%v) = %v, want %v", visualOrder, result, want)
	}
}

func TestPaintOrderFromVisual_RoundTrip(t *testing.T) {
	// VisualOrder(x) produces indices that, when passed through
	// PaintOrderFromVisual, give a correct mapping.
	orders := []int{5, 3, 1, 4, 2}
	visual := VisualOrder(orders)
	paint := PaintOrderFromVisual(visual)

	// Verify paint order is consistent with visual order.
	for pos, srcIdx := range visual {
		if paint[srcIdx] != pos {
			t.Errorf("paint[%d] = %d, want %d (visual pos)", srcIdx, paint[srcIdx], pos)
		}
	}
}

func TestPaintOrderFromVisual_AllPaintPositionsCovered(t *testing.T) {
	// For n items, paint positions must be [0, 1, ..., n-1].
	orders := []int{2, 0, 3, 1, 4}
	visual := VisualOrder(orders)
	paint := PaintOrderFromVisual(visual)

	n := len(orders)
	seen := make([]bool, n)
	for _, pos := range paint {
		if pos < 0 || pos >= n {
			t.Fatalf("paint position %d out of range [0, %d)", pos, n)
		}
		seen[pos] = true
	}
	for pos, found := range seen {
		if !found {
			t.Errorf("paint position %d not covered", pos)
		}
	}
}
