package ui

import (
	"toolkit/ui/components"
)

// FindNodeByText reports whether a text node with the given text exists in the render tree.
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

// FindNodeByType reports whether a node of the given type exists in the render tree.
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

// FindAllNodesByType returns all nodes in the render tree matching the given type.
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

// FlattenRenderTree flattens a render tree by removing unnecessary single-child containers.
func FlattenRenderTree(tree *components.RenderTree) []*components.RenderTree {
	if tree == nil || tree.Root == nil {
		return nil
	}

	node := tree.Root
	for isSingleNestedContainer(node) {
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

func isSingleNestedContainer(node *components.RenderNode) bool {
	return node != nil &&
		node.Type == components.RenderNodeContainer &&
		len(node.Children) == 1 &&
		node.Children[0] != nil &&
		node.Children[0].Type == components.RenderNodeContainer &&
		!shouldPreserveContainer(node) &&
		(!shouldPreserveContainer(node.Children[0]) || isLayoutOnlyContainer(node.Children[0]))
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
	if hasInteractiveMarker(node) {
		return true
	}
	if hasVisualMarker(node.Style) {
		return true
	}
	if hasLayoutMarker(node.Style) {
		return true
	}
	return false
}

func isLayoutOnlyContainer(node *components.RenderNode) bool {
	if node == nil || node.Type != components.RenderNodeContainer {
		return false
	}
	if hasInteractiveMarker(node) {
		return false
	}
	if hasVisualMarker(node.Style) {
		return false
	}
	return hasLayoutMarker(node.Style)
}

func hasInteractiveMarker(node *components.RenderNode) bool {
	return node.Interactive || node.EventPayload != "" || node.Tooltip != ""
}

func hasVisualMarker(style components.RenderStyle) bool {
	return style.Background != nil ||
		style.BorderColor != nil ||
		style.SeparatorBg != nil ||
		style.Padding != [4]int{} ||
		style.Margin != [4]int{} ||
		style.BorderWidth != 0 ||
		style.BorderRadius != 0 ||
		style.Width != 0 || style.Height != 0
}

func hasLayoutMarker(style components.RenderStyle) bool {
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
