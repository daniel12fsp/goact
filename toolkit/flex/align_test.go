// Package flex implements a CSS Flexbox-like layout algorithm.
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
	for i, r := range result {
		if r.Y != 0 {
			t.Errorf("item %d: AlignStretch should have Y=0, got Y=%d", i, r.Y)
		}
		if r.H != 40 {
			t.Errorf("item %d: AlignStretch should have H=40, got H=%d", i, r.H)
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
