package components

import "context"

func RenderNodeTree(ctx context.Context, root *Node) *RenderTree {
	n := renderNodeTree(ctx, root)
	if n == nil {
		n = &RenderNode{Type: RenderNodeContainer}
	}
	return &RenderTree{Root: n}
}

func renderNodeTree(ctx context.Context, node *Node) *RenderNode {
	if node == nil {
		return nil
	}
	if node.Component != nil {
		tree, err := node.Component.Render(ctx)
		if err != nil {
			return &RenderNode{Type: RenderNodeText, Text: "component render error"}
		}
		if tree != nil && tree.Root != nil {
			return tree.Root
		}
	}
	root := &RenderNode{Type: RenderNodeContainer}
	for _, child := range node.Children {
		if childNode := renderNodeTree(ctx, child); childNode != nil {
			root.Children = append(root.Children, childNode)
		}
	}
	return root
}
