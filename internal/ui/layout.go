package ui

import (
	"context"
	"strconv"

	"my_bar/internal/flex"
	"my_bar/internal/module"
)

func convertDirection(val any) flex.Direction {
	if s, ok := val.(string); ok {
		switch s {
		case "row":
			return flex.Row
		case "column":
			return flex.Column
		}
	}
	return flex.Row
}

func convertWrap(val any) bool {
	if b, ok := val.(bool); ok {
		return b
	}
	if s, ok := val.(string); ok {
		return s == "wrap"
	}
	return false
}

func convertJustifyContent(val any) flex.JustifyContent {
	if s, ok := val.(string); ok {
		switch s {
		case "flex-start", "start", "left":
			return flex.JustifyFlexStart
		case "center":
			return flex.JustifyCenter
		case "flex-end", "end", "right":
			return flex.JustifyFlexEnd
		case "space-between":
			return flex.JustifySpaceBetween
		case "space-around":
			return flex.JustifySpaceAround
		case "space-evenly":
			return flex.JustifySpaceEvenly
		}
	}
	return flex.JustifyFlexStart
}

func convertAlignItems(val any) flex.AlignItems {
	if s, ok := val.(string); ok {
		switch s {
		case "stretch":
			return flex.AlignStretch
		case "flex-start", "start":
			return flex.AlignFlexStart
		case "center":
			return flex.AlignCenter
		case "flex-end", "end":
			return flex.AlignFlexEnd
		case "baseline":
			return flex.AlignBaseline
		}
	}
	return flex.AlignStretch
}

func convertGap(val any) int {
	if n, ok := val.(int); ok {
		return n
	}
	if f, ok := val.(float64); ok {
		return int(f)
	}
	if s, ok := val.(string); ok {
		if n, err := strconv.Atoi(s); err == nil {
			return n
		}
	}
	return 0
}

func propsToContainer(props map[string]any) flex.Container {
	if props == nil {
		return flex.Container{}
	}
	return flex.Container{
		Direction:      convertDirection(props["direction"]),
		Wrap:           convertWrap(props["wrap"]),
		JustifyContent: convertJustifyContent(props["justify"]),
		AlignItems:     convertAlignItems(props["align"]),
		Gap:            convertGap(props["gap"]),
	}
}

func propsToItem(props map[string]any) flex.Item {
	if props == nil {
		return flex.Item{}
	}
	item := flex.Item{}

	if n, ok := props["flexGrow"].(float64); ok {
		item.FlexGrow = n
	}
	if n, ok := props["flexShrink"].(float64); ok {
		item.FlexShrink = n
	}
	if n, ok := props["flexBasis"].(int); ok {
		item.FlexBasis = n
	}
	if n, ok := props["minW"].(int); ok {
		item.MinW = n
	}
	if n, ok := props["minH"].(int); ok {
		item.MinH = n
	}
	if n, ok := props["maxW"].(int); ok {
		item.MaxW = n
	}
	if n, ok := props["maxH"].(int); ok {
		item.MaxH = n
	}
	if n, ok := props["intrinsicW"].(int); ok {
		item.IntrinsicW = n
	}
	if n, ok := props["intrinsicH"].(int); ok {
		item.IntrinsicH = n
	}

	return item
}

type LayoutResult struct {
	Rects    []flex.Rect
	Elements []Element
}

func ComputeLayout(root Element, parentW, parentH int, getModule func(string) module.Module) (*LayoutResult, error) {
	actualRoot := root
	if root.Type == "window" && len(root.Children) > 0 {
		actualRoot = root.Children[0]
	}
	container := propsToContainer(actualRoot.Props)
	items, elements := collectItems(root, getModule)
	if len(items) == 0 {
		return &LayoutResult{}, nil
	}
	rects := flex.Compute(container, parentW, parentH, items)
	return &LayoutResult{
		Rects:    rects,
		Elements: elements,
	}, nil
}

func collectItems(root Element, getModule func(string) module.Module) ([]flex.Item, []Element) {
	var items []flex.Item
	var elements []Element
	collectItemsRecursive(root, &items, &elements, getModule)
	return items, elements
}

func collectItemsRecursive(el Element, items *[]flex.Item, elements *[]Element, getModule func(string) module.Module) {
	if el.Type == "window" {
		for _, child := range el.Children {
			collectItemsRecursive(child, items, elements, getModule)
		}
		return
	}

	if el.Type == "flex" {
		container := propsToContainer(el.Props)
		for _, child := range el.Children {
			collectItemsRecursive(child, items, elements, getModule)
		}
		if len(el.Children) > 0 {
			flexItems, flexElements := collectFlexItems(el, getModule)
			if len(flexItems) > 0 {
				rects := flex.Compute(container, 0, 0, flexItems)
				for i, rect := range rects {
					if i < len(flexElements) {
						if flexElements[i].Props == nil {
							flexElements[i].Props = make(map[string]any)
						}
						flexElements[i].Props["_rect"] = rect
					}
				}
			}
		}
		return
	}

	item := propsToItem(el.Props)

	switch el.Type {
	case "text":
		item.IntrinsicW = estimateTextWidth(el.Text)
		item.IntrinsicH = 20
	case "button":
		item.IntrinsicW = estimateTextWidth(el.Text) + 20
		item.IntrinsicH = 24
	case "module":
		if getModule != nil {
			name, _ := el.Props["name"].(string)
			if mod := getModule(name); mod != nil {
				tree, err := mod.Output(context.Background())
				if err == nil && tree != nil {
					item.IntrinsicW = estimateTreeWidth(tree)
					item.IntrinsicH = 20
				}
			}
		}
	default:
		item.IntrinsicW = 50
		item.IntrinsicH = 20
	}

	*items = append(*items, item)
	*elements = append(*elements, el)
}

func collectFlexItems(flexEl Element, getModule func(string) module.Module) ([]flex.Item, []Element) {
	var items []flex.Item
	var elements []Element

	for _, child := range flexEl.Children {
		item := propsToItem(child.Props)

		switch child.Type {
		case "text":
			item.IntrinsicW = estimateTextWidth(child.Text)
			item.IntrinsicH = 20
		case "button":
			item.IntrinsicW = estimateTextWidth(child.Text) + 20
			item.IntrinsicH = 24
		case "module":
			if getModule != nil {
				name, _ := child.Props["name"].(string)
				if mod := getModule(name); mod != nil {
					tree, err := mod.Output(context.Background())
					if err == nil && tree != nil {
						item.IntrinsicW = estimateTreeWidth(tree)
						item.IntrinsicH = 20
					}
				}
			}
		case "flex":
			innerItems, _ := collectFlexItems(child, getModule)
			if len(innerItems) > 0 {
				maxW, maxH := 0, 0
				for _, inner := range innerItems {
					if inner.IntrinsicW > maxW {
						maxW = inner.IntrinsicW
					}
					if inner.IntrinsicH > maxH {
						maxH = inner.IntrinsicH
					}
				}
				item.IntrinsicW = maxW
				item.IntrinsicH = maxH
			}
		default:
			item.IntrinsicW = 50
			item.IntrinsicH = 20
		}

		items = append(items, item)
		elements = append(elements, child)
	}

	return items, elements
}

func estimateTextWidth(text string) int {
	if text == "" {
		return 0
	}
	return len(text) * 8
}

func estimateTreeWidth(tree *module.RenderTree) int {
	if tree == nil || tree.Root == nil {
		return 50
	}
	return measureTreeWidth(tree.Root)
}

func measureTreeWidth(node *module.Node) int {
	if node.Type == module.NodeText {
		return len(node.Text) * 8
	}
	w := 0
	for _, child := range node.Children {
		w += measureTreeWidth(child)
	}
	if w == 0 {
		return 50
	}
	return w
}

func GetOuterFlexJustify(root Element) string {
	if root.Type == "window" && len(root.Children) > 0 {
		root = root.Children[0]
	}
	if root.Type == "flex" {
		if props := root.Props; props != nil {
			if j, ok := props["justify"].(string); ok {
				return j
			}
		}
	}
	return ""
}
