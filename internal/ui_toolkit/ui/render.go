package ui

import (
	"my_bar/internal/ui_toolkit/ui/components"
)

func FindNodeByText(root *components.RenderNode, text string) bool {
	if root == nil {
		return false
	}
	if root.Type == components.RenderNodeText && root.Text == text {
		return true
	}
	for _, child := range root.Children {
		if FindNodeByText(child, text) {
			return true
		}
	}
	return false
}

func FindNodeByType(root *components.RenderNode, nodeType components.RenderNodeType) bool {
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

func FindAllNodesByType(root *components.RenderNode, nodeType components.RenderNodeType) []*components.RenderNode {
	var result []*components.RenderNode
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

func FlattenRenderTree(tree *components.RenderTree) []*components.RenderTree {
	if tree == nil || tree.Root == nil {
		return nil
	}

	node := tree.Root
	for node != nil && node.Type == components.RenderNodeContainer && len(node.Children) == 1 && node.Children[0] != nil && node.Children[0].Type == components.RenderNodeContainer {
		node = node.Children[0]
	}
	if node == nil {
		return nil
	}

	var result []*components.RenderTree
	for _, child := range node.Children {
		if child != nil {
			result = append(result, &components.RenderTree{Root: removeNestedContainers(child, node.ModuleName)})
		}
	}
	return result
}

func removeNestedContainers(node *components.RenderNode, parentModuleName string) *components.RenderNode {
	if node == nil {
		return nil
	}
	effectiveModuleName := parentModuleName
	if node.ModuleName != "" {
		effectiveModuleName = node.ModuleName
	}
	if node.Type == components.RenderNodeText || node.Type == components.RenderNodeIcon || node.Type == components.RenderNodeProgress {
		if node.ModuleName == "" && effectiveModuleName != "" {
			node.ModuleName = effectiveModuleName
		}
		return node
	}
	if len(node.Children) == 1 && node.Children[0].Type == components.RenderNodeContainer {
		return removeNestedContainers(node.Children[0], effectiveModuleName)
	}
	if len(node.Children) == 1 {
		child := node.Children[0]
		if child.ModuleName == "" && effectiveModuleName != "" {
			child.ModuleName = effectiveModuleName
		}
		return child
	}
	newNode := *node
	newNode.Children = make([]*components.RenderNode, 0)
	for _, child := range node.Children {
		newNode.Children = append(newNode.Children, removeNestedContainers(child, effectiveModuleName))
	}
	if newNode.ModuleName == "" && effectiveModuleName != "" {
		newNode.ModuleName = effectiveModuleName
	}
	return &newNode
}
