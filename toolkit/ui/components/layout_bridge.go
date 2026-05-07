package components

import flex "toolkit/flex"

// LayoutResult holds the computed node layout boxes.
type LayoutResult struct {
	Nodes []*Node
	Boxes []Box
}

// ComputeLayout runs flex layout on the given node tree.
func ComputeLayout(root *Node, parentW, parentH int) (*LayoutResult, error) {
	if root == nil {
		return &LayoutResult{}, nil
	}
	items, nodes := collectFlexItems(root)
	rects := flex.Compute(flex.Container{Direction: flex.Row}, parentW, parentH, items)
	result := &LayoutResult{
		Nodes: nodes,
		Boxes: make([]Box, len(rects)),
	}
	for i, r := range rects {
		result.Boxes[i] = Box{X: r.X, Y: r.Y, W: r.W, H: r.H}
		nodes[i].setBox(result.Boxes[i])
	}
	return result, nil
}

func collectFlexItems(root *Node) ([]flex.Item, []*Node) {
	if root == nil {
		return nil, nil
	}
	items := make([]flex.Item, 0, len(root.Children))
	nodes := make([]*Node, 0, len(root.Children))
	for _, child := range root.Children {
		if child == nil {
			continue
		}
		item := flex.Item{}
		if child.Component != nil {
			item = child.Component.GetLayout()
		}
		items = append(items, item)
		nodes = append(nodes, child)
	}
	return items, nodes
}
