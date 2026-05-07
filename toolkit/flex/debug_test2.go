package flex

import "testing"

// TestAlignDebugWithLines demonstrates center alignment with debug line output.
func TestAlignDebugWithLines(t *testing.T) {
	container := Container{
		Direction:  Row,
		AlignItems: AlignCenter,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 20},
		{IntrinsicW: 50, IntrinsicH: 30},
	}

	parentW := 200
	parentH := 40
	result := Compute(container, parentW, parentH, items)

	t.Logf("Number of items: %d", len(items))
	t.Logf("Container: W=%d H=%d", parentW, parentH)
	for i, item := range items {
		t.Logf("Item[%d]: W=%d H=%d", i, item.IntrinsicW, item.IntrinsicH)
	}
	for i, r := range result {
		t.Logf("Result[%d]: X=%d Y=%d W=%d H=%d", i, r.X, r.Y, r.W, r.H)
	}

	// Calculate what the line height should be
	maxH := 0
	for _, item := range items {
		if item.IntrinsicH > maxH {
			maxH = item.IntrinsicH
		}
	}
	t.Logf("Max intrinsic H in line: %d", maxH)

	// Expected Y values for center alignment
	for i, item := range items {
		expectedY := (parentH - item.IntrinsicH) / 2
		t.Logf("Item[%d] expected Y: %d, actual Y: %d", i, expectedY, result[i].Y)
	}

	if len(result) != 2 {
		t.Fatalf("expected 2 rects, got %d", len(result))
	}
}
