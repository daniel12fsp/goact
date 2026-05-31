package flex_test

import (
	"fmt"
	"toolkit/flex"
)

// ExampleCompute demonstrates flexbox layout computation.
func ExampleCompute() {
	container := flex.Container{
		Direction:      flex.DirectionRow,
		JustifyContent: flex.JustifyFlexStart,
		AlignItems:     flex.AlignItemsStretch,
		Width:          200,
		Height:         100,
	}
	items := []flex.Item{
		{Width: 50, Height: 50},
		{Width: 50, Height: 50},
	}
	rects := flex.Compute(container, items)
	fmt.Println(len(rects))
	// Output: 2
}

// ExampleDirection demonstrates direction constants.
func ExampleDirection() {
	fmt.Println(flex.DirectionRow)
	fmt.Println(flex.DirectionColumn)
	// Output:
	// 0
	// 1
}

// ExampleJustify demonstrates justify-content constants.
func ExampleJustify() {
	fmt.Println(flex.JustifyFlexStart)
	fmt.Println(flex.JustifyCenter)
	// Output:
	// 0
	// 2
}

// ExampleAlignItems demonstrates align-items constants.
func ExampleAlignItems() {
	fmt.Println(flex.AlignItemsStretch)
	fmt.Println(flex.AlignItemsCenter)
	// Output:
	// 3
	// 2
}

// ExampleNewContainer demonstrates the Container builder.
func ExampleNewContainer() {
	c := flex.NewContainer(
		flex.WithDirection(flex.DirectionColumn),
		flex.WithSize(300, 200),
	)
	fmt.Println(c.Width, c.Height)
	// Output: 300 200
}

// ExampleNewItem demonstrates the Item builder.
func ExampleNewItem() {
	item := flex.NewItem(
		flex.WithItemWidth(100),
		flex.WithItemHeight(50),
	)
	fmt.Println(item.Width, item.Height)
	// Output: 100 50
}

// ExampleWrap demonstrates wrap constants.
func ExampleWrap() {
	fmt.Println(flex.WrapNoWrap)
	fmt.Println(flex.WrapWrap)
	// Output:
	// 0
	// 1
}

// ExampleRect demonstrates the Rect type.
func ExampleRect() {
	r := flex.Rect{X: 10, Y: 20, Width: 100, Height: 200}
	fmt.Println(r.X, r.Y, r.Width, r.Height)
	// Output: 10 20 100 200
}

// ExampleContainer demonstrates the Container type fields.
func ExampleContainer() {
	c := flex.Container{
		Direction:      flex.DirectionRow,
		JustifyContent: flex.JustifySpaceBetween,
		AlignItems:     flex.AlignItemsCenter,
		Gap:            8,
	}
	fmt.Println(c.Direction, c.JustifyContent, c.Gap)
	// Output: 0 3 8
}

// ExampleNewRow demonstrates the canonical fluent row builder with Child wrappers.
func ExampleNewRow() {
	n1 := flex.Must(flex.NewRow().Node())
	n2 := flex.Must(flex.NewRow().Node())
	node := flex.Must(flex.NewRow(
		flex.Child(n1),
		flex.Child(n2),
	).Gap("8px").Node())
	fmt.Println(flex.ContainerFor(node).Direction, len(node.Children))
	// Output: 0 2
}

// ExampleNewCol demonstrates the canonical fluent column builder with Child wrappers.
func ExampleNewCol() {
	node := flex.Must(flex.NewCol(
		flex.Child(flex.Must(flex.NewRow().Node())),
	).Gap("4px").Node())
	fmt.Println(flex.ContainerFor(node).Direction, len(node.Children))
	// Output: 1 1
}

// ExampleChild demonstrates the Child wrapper for inline item options.
func ExampleChild() {
	n1 := flex.Must(flex.NewRow().Node())
	cb := flex.Child(n1).Grow("1").Order("0")
	fmt.Println(cb == nil, cb.Node() == n1)
	// Output: false true
}

// ExampleMust demonstrates Must for static layouts that should panic on invalid config.
func ExampleMust() {
	node := flex.Must(flex.NewRow().Node())
	node2 := flex.Must(flex.NewRow(flex.Child(node)).Node())
	fmt.Println(node.Kind, node2.Kind, len(node2.Children))
	// Output: 100 100 1
}
