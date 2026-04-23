package components

import "context"

func RenderNodeTree(ctx context.Context, app *Application, root *Node) *RenderTree {
	n := renderNodeTree(ctx, app, root)
	if n == nil {
		n = &RenderNode{Type: RenderNodeContainer}
	}
	return &RenderTree{Root: n}
}

func renderNodeTree(ctx context.Context, app *Application, node *Node) *RenderNode {
	if node == nil {
		return nil
	}
	if node.Component != nil {
		tree, err := node.Component.Render(ctx)
		TriggerNodeOnce(app, node)
		if err != nil {
			return &RenderNode{Type: RenderNodeText, Text: "component render error"}
		}
		if tree != nil && tree.Root != nil {
			return tree.Root
		}
	}
	root := &RenderNode{Type: RenderNodeContainer}
	for _, child := range node.Children {
		if childNode := renderNodeTree(ctx, app, child); childNode != nil {
			root.Children = append(root.Children, childNode)
		}
	}
	return root
}
