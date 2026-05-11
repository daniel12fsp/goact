package ui

import (
	flex "toolkit/flex"
	"toolkit/ui/components"

	dsl "toolkit/dsl"
)

// ComputeTopLevelLayoutUnits computes the layout units for the top-level window children
// using flex layout and the provided measurement function. measureNode returns (width, height).
func ComputeTopLevelLayoutUnits(root dsl.Element, trees []*components.RenderTree, parentW, parentH int, measureNode func(*components.RenderNode) (int, int)) []components.LayoutUnit {
	outer, ok := topLevelFlexContainer(root, trees, measureNode)
	if !ok {
		return nil
	}

	items := buildTopLevelFlexItems(outer, trees, parentH, measureNode)
	container := propsToContainer(outer.Props)
	rects := flex.Compute(container, parentW, parentH, items)

	units := make([]components.LayoutUnit, 0, len(rects))
	for i, rect := range rects {
		units = append(units, components.LayoutUnit{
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

func topLevelFlexContainer(root dsl.Element, trees []*components.RenderTree, measureNode func(*components.RenderNode) (int, int)) (dsl.Element, bool) {
	if measureNode == nil {
		return dsl.Element{}, false
	}
	if root.Type != "window" || len(root.Children) == 0 {
		return dsl.Element{}, false
	}
	outer := root.Children[0]
	if outer.Type != "flex" {
		return dsl.Element{}, false
	}
	if len(outer.Children) == 0 || len(trees) != len(outer.Children) {
		return dsl.Element{}, false
	}
	return outer, true
}

func buildTopLevelFlexItems(outer dsl.Element, trees []*components.RenderTree, parentH int, measureNode func(*components.RenderNode) (int, int)) []flex.Item {
	items := make([]flex.Item, 0, len(outer.Children))
	for i, child := range outer.Children {
		item := propsToItem(child.Props)
		tree := trees[i]
		if tree != nil && tree.Root != nil {
			w, h := measureNode(tree.Root)
			item.IntrinsicW = w
			if item.IntrinsicH <= 0 {
				item.IntrinsicH = h
			}
		}
		if item.IntrinsicH <= 0 {
			item.IntrinsicH = parentH
		}
		items = append(items, item)
	}
	return items
}
