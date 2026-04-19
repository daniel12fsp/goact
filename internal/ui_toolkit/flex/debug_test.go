package ui_toolkit

import "testing"

func TestAlignDebug(t *testing.T) {
	container := Container{
		Direction:  Row,
		AlignItems: AlignCenter,
	}
	items := []Item{
		{IntrinsicW: 50, IntrinsicH: 20},
	}

	parentW := 200
	parentH := 40
	result := Compute(container, parentW, parentH, items)

	t.Logf("Item: W=%d H=%d", items[0].IntrinsicW, items[0].IntrinsicH)
	t.Logf("Container: W=%d H=%d", parentW, parentH)
	t.Logf("Result: X=%d Y=%d W=%d H=%d", result[0].X, result[0].Y, result[0].W, result[0].H)

	// Expected Y should be (parentH - itemH) / 2 = (40-20)/2 = 10
	expectedY := (parentH - items[0].IntrinsicH) / 2
	t.Logf("Expected Y: %d", expectedY)
}
