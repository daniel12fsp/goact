package ui

import (
	"my_bar/internal/module"
)

func FindNodeByText(root *module.Node, text string) bool {
	if root == nil {
		return false
	}
	if root.Type == module.NodeText && root.Text == text {
		return true
	}
	for _, child := range root.Children {
		if FindNodeByText(child, text) {
			return true
		}
	}
	return false
}

func FindNodeByType(root *module.Node, nodeType module.NodeType) bool {
	if root == nil {
		return false
	}
	if root.Type == nodeType {
		return true
	}
	for _, child := range root.Children {
		if FindNodeByType(child, nodeType) {
			return true
		}
	}
	return false
}

func FindAllNodesByType(root *module.Node, nodeType module.NodeType) []*module.Node {
	var result []*module.Node
	if root == nil {
		return result
	}
	if root.Type == nodeType {
		result = append(result, root)
	}
	for _, child := range root.Children {
		result = append(result, FindAllNodesByType(child, nodeType)...)
	}
	return result
}

func FlattenRenderTree(tree *module.RenderTree) []*module.RenderTree {
	if tree == nil || tree.Root == nil {
		return nil
	}
	var result []*module.RenderTree
	for _, child := range tree.Root.Children {
		if child != nil {
			result = append(result, &module.RenderTree{Root: removeNestedContainers(child)})
		}
	}
	return result
}

func removeNestedContainers(node *module.Node) *module.Node {
	if node == nil {
		return nil
	}
	if node.Type == module.NodeText || node.Type == module.NodeIcon || node.Type == module.NodeProgress {
		return node
	}
	if len(node.Children) == 1 && node.Children[0].Type == module.NodeContainer {
		return removeNestedContainers(node.Children[0])
	}
	if len(node.Children) == 1 {
		return node.Children[0]
	}
	newNode := *node
	newNode.Children = make([]*module.Node, 0)
	for _, child := range node.Children {
		newNode.Children = append(newNode.Children, removeNestedContainers(child))
	}
	return &newNode
}
