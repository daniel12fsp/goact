package ui

import (
	module "my_bar/internal/bar/components"
	flex "my_bar/internal/ui_toolkit/flex"

	dsl "my_bar/internal/ui_toolkit/dsl"
)

func ComputeTopLevelLayoutUnits(root dsl.Element, trees []*module.RenderTree, parentW, parentH int, measureNode func(*module.Node) int) []module.LayoutUnit {
	if measureNode == nil {
		return nil
	}
	if root.Type != "window" || len(root.Children) == 0 {
		return nil
	}

	outer := root.Children[0]
	if outer.Type != "flex" {
		return nil
	}
	if len(outer.Children) == 0 || len(trees) != len(outer.Children) {
		return nil
	}

	container := propsToContainer(outer.Props)
	items := make([]flex.Item, 0, len(outer.Children))
	for i, child := range outer.Children {
		item := propsToItem(child.Props)
		tree := trees[i]
		if tree != nil && tree.Root != nil {
			item.IntrinsicW = measureNode(tree.Root)
		}
		if item.IntrinsicW <= 0 {
			item.IntrinsicW = 50
		}
		if item.IntrinsicH <= 0 {
			item.IntrinsicH = parentH
		}
		items = append(items, item)
	}

	rects := flex.Compute(container, parentW, parentH, items)
	units := make([]module.LayoutUnit, 0, len(rects))
	for i, rect := range rects {
		units = append(units, module.LayoutUnit{
			Name:          "unit",
			ModuleIndices: []int{i},
			Width:         rect.W,
			XOffset:       rect.X,
			YOffset:       rect.Y,
			ContentHeight: rect.H,
			Justify:       "flex-start",
		})
	}

	return units
}
