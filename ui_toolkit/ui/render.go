package ui

import (
	"ui_toolkit/ui/components"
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
	for node != nil && node.Type == components.RenderNodeContainer && len(node.Children) == 1 && node.Children[0] != nil && node.Children[0].Type == components.RenderNodeContainer && !shouldPreserveContainer(node) && (!shouldPreserveContainer(node.Children[0]) || isLayoutOnlyContainer(node.Children[0])) {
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
	if isLeafRenderable(node) {
		return withModuleName(node, effectiveModuleName)
	}

	if len(node.Children) == 1 {
		child := node.Children[0]
		if child.Type == components.RenderNodeContainer && !shouldPreserveContainer(node) {
			return removeNestedContainers(child, effectiveModuleName)
		}
		if !shouldPreserveContainer(node) {
			return withModuleName(child, effectiveModuleName)
		}
	}

	newNode := *node
	newNode.Children = make([]*components.RenderNode, 0, len(node.Children))
	for _, child := range node.Children {
		newNode.Children = append(newNode.Children, removeNestedContainers(child, effectiveModuleName))
	}
	return withModuleName(&newNode, effectiveModuleName)
}

func shouldPreserveContainer(node *components.RenderNode) bool {
	if node == nil || node.Type != components.RenderNodeContainer {
		return false
	}

	if node.Interactive || node.EventPayload != "" || node.Tooltip != "" {
		return true
	}

	style := node.Style
	if style.Background != nil || style.BorderColor != nil || style.SeparatorBg != nil {
		return true
	}

	if style.Padding != [4]int{} || style.Margin != [4]int{} {
		return true
	}

	if style.Direction != "" || style.Justify != "" || style.Align != "" || style.Gap != 0 {
		return true
	}

	return style.BorderWidth != 0 || style.BorderRadius != 0 || style.Width != 0
}

func isLayoutOnlyContainer(node *components.RenderNode) bool {
	if node == nil || node.Type != components.RenderNodeContainer {
		return false
	}

	if node.Interactive || node.EventPayload != "" || node.Tooltip != "" {
		return false
	}

	style := node.Style
	if style.Background != nil || style.BorderColor != nil || style.SeparatorBg != nil {
		return false
	}
	if style.Padding != [4]int{} || style.Margin != [4]int{} {
		return false
	}
	if style.BorderWidth != 0 || style.BorderRadius != 0 || style.Width != 0 {
		return false
	}

	return style.Direction != "" || style.Justify != "" || style.Align != "" || style.Gap != 0
}

func isLeafRenderable(node *components.RenderNode) bool {
	return node.Type == components.RenderNodeText || node.Type == components.RenderNodeImage || node.Type == components.RenderNodeProgress
}

func withModuleName(node *components.RenderNode, moduleName string) *components.RenderNode {
	if node == nil {
		return nil
	}
	if node.ModuleName != "" || moduleName == "" {
		return node
	}
	copy := *node
	copy.ModuleName = moduleName
	return &copy
}
