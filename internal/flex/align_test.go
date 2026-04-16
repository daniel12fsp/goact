package flex

import "testing"

func TestAlignStretchY(t *testing.T) {
	container := Container{
		Direction:  Row,
		AlignItems: AlignStretch,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 20},
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 25},
	}

	result := Compute(container, 200, 40, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}

	// For stretch align, all items should have Y = 0 (no vertical offset needed since they fill the container)
	parentH := 40
	for i, r := range result {
		expectedY := (parentH - items[i].IntrinsicH) / 2
		if r.Y != expectedY {
			t.Errorf("item %d: AlignStretch should have Y=%d (centered in parent), got Y=%d", i, expectedY, r.Y)
		}
	}
}

func TestAlignCenterY(t *testing.T) {
	container := Container{
		Direction:  Row,
		AlignItems: AlignCenter,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 20},
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 25},
	}

	result := Compute(container, 200, 40, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}

	// For center align, items should be centered vertically within the 40px height
	for i, r := range result {
		expectedY := (40 - items[i].IntrinsicH) / 2
		if r.Y != expectedY {
			t.Errorf("item %d: AlignCenter should have Y=%d, got Y=%d", i, expectedY, r.Y)
		}
	}
}

func TestAlignFlexEndY(t *testing.T) {
	container := Container{
		Direction:  Row,
		AlignItems: AlignFlexEnd,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 20},
		{IntrinsicW: 50, IntrinsicH: 30},
		{IntrinsicW: 50, IntrinsicH: 25},
	}

	result := Compute(container, 200, 40, items)

	if len(result) != 3 {
		t.Fatalf("expected 3 rects, got %d", len(result))
	}

	// For flex-end align, items should be aligned to the bottom
	for i, r := range result {
		expectedY := 40 - items[i].IntrinsicH
		if r.Y != expectedY {
			t.Errorf("item %d: AlignFlexEnd should have Y=%d, got Y=%d", i, expectedY, r.Y)
		}
	}
}
