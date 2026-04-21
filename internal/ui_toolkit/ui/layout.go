package ui

import (
	"context"
	"strconv"

	flex "my_bar/internal/ui_toolkit/flex"
	"my_bar/internal/ui_toolkit/ui/components"

	dsl "my_bar/internal/ui_toolkit/dsl"
)

type Element = dsl.Element

var (
	Window     = dsl.Window
	Flex       = dsl.Flex
	Button     = dsl.Button
	Text       = dsl.Text
	Named      = dsl.Named
	Workspace  = dsl.Workspace
	CPU        = dsl.CPU
	RAM        = dsl.RAM
	Disk       = dsl.Disk
	Battery    = dsl.Battery
	Volume     = dsl.Volume
	Microphone = dsl.Microphone
	Datetime   = dsl.Datetime
	Traybar    = dsl.Traybar
	Space      = dsl.Space
	El         = dsl.El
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
	return flex.Container{
		Direction:      convertDirection(propValue(props, "direction")),
		Wrap:           convertWrap(propValue(props, "wrap")),
		JustifyContent: convertJustifyContent(propValue(props, "justify")),
		AlignItems:     convertAlignItems(propValue(props, "align")),
		Gap:            convertGap(propValue(props, "gap")),
	}
}

func propsToItem(props map[string]any) flex.Item {
	if props == nil {
		return flex.Item{}
	}
	item := flex.Item{}

	if n, ok := propValue(props, "flexGrow").(float64); ok {
		item.FlexGrow = n
	} else if n, ok := propValue(props, "flexGrow").(int); ok {
		item.FlexGrow = float64(n)
	}
	if n, ok := propValue(props, "flexShrink").(float64); ok {
		item.FlexShrink = n
	} else if n, ok := propValue(props, "flexShrink").(int); ok {
		item.FlexShrink = float64(n)
	}
	if n, ok := propValue(props, "flexBasis").(int); ok {
		item.FlexBasis = n
	} else if n, ok := propValue(props, "flexBasis").(float64); ok {
		item.FlexBasis = int(n)
	}
	if n, ok := propValue(props, "minW").(int); ok {
		item.MinW = n
	} else if n, ok := propValue(props, "minW").(float64); ok {
		item.MinW = int(n)
	}
	if n, ok := propValue(props, "minH").(int); ok {
		item.MinH = n
	} else if n, ok := propValue(props, "minH").(float64); ok {
		item.MinH = int(n)
	}
	if n, ok := propValue(props, "maxW").(int); ok {
		item.MaxW = n
	} else if n, ok := propValue(props, "maxW").(float64); ok {
		item.MaxW = int(n)
	}
	if n, ok := propValue(props, "maxH").(int); ok {
		item.MaxH = n
	} else if n, ok := propValue(props, "maxH").(float64); ok {
		item.MaxH = int(n)
	}
	if n, ok := propValue(props, "intrinsicW").(int); ok {
		item.IntrinsicW = n
	}
	if n, ok := propValue(props, "intrinsicH").(int); ok {
		item.IntrinsicH = n
	}
	if val := propValue(props, "alignSelf"); val != nil {
		item.AlignSelf = convertAlignItems(val)
	}

	return item
}

type LayoutResult struct {
	Rects    []flex.Rect
	Elements []Element
}

func ComputeLayout(root Element, parentW, parentH int, getModule func(string) components.RuntimeComponent) (*LayoutResult, error) {
	var rects []flex.Rect
	var elements []Element

	computeLayoutRecursive(root, 0, 0, parentW, parentH, false, getModule, &rects, &elements)

	return &LayoutResult{
		Rects:    rects,
		Elements: elements,
	}, nil
}

func computeLayoutRecursive(el Element, offsetX, offsetY, availableW, availableH int, useAssignedSize bool, getModule func(string) components.RuntimeComponent, rects *[]flex.Rect, elements *[]Element) (int, int) {
	switch el.Type {
	case "window":
		if len(el.Children) > 0 {
			return computeLayoutRecursive(el.Children[0], offsetX, offsetY, availableW, availableH, false, getModule, rects, elements)
		}
		return 0, 0

	case "flex":
		return computeFlexLayout(el, offsetX, offsetY, availableW, availableH, getModule, rects, elements)

	case "text":
		w := estimateTextWidth(el.Text)
		h := 20
		if useAssignedSize {
			if availableW > 0 {
				w = availableW
			}
			if availableH > 0 {
				h = availableH
			}
		}
		*rects = append(*rects, flex.Rect{X: offsetX, Y: offsetY, W: w, H: h})
		*elements = append(*elements, el)
		return w, h

	case "button":
		w := estimateTextWidth(el.Text) + 20
		h := 24
		if useAssignedSize {
			if availableW > 0 {
				w = availableW
			}
			if availableH > 0 {
				h = availableH
			}
		}
		*rects = append(*rects, flex.Rect{X: offsetX, Y: offsetY, W: w, H: h})
		*elements = append(*elements, el)
		return w, h

	case "module":
		w, h := 50, 20
		if getModule != nil && !useAssignedSize {
			name, _ := el.Props["name"].(string)
			if mod := getModule(name); mod != nil {
				tree, err := mod.Render(context.Background())
				if err == nil && tree != nil {
					w = estimateTreeWidth(tree)
					h = 20
				}
			}
		}
		if useAssignedSize {
			if availableW > 0 {
				w = availableW
			}
			if availableH > 0 {
				h = availableH
			}
		}
		*rects = append(*rects, flex.Rect{X: offsetX, Y: offsetY, W: w, H: h})
		*elements = append(*elements, el)
		return w, h

	default:
		w, h := 50, 20
		if useAssignedSize {
			if availableW > 0 {
				w = availableW
			}
			if availableH > 0 {
				h = availableH
			}
		}
		*rects = append(*rects, flex.Rect{X: offsetX, Y: offsetY, W: w, H: h})
		*elements = append(*elements, el)
		return w, h
	}
}

func computeFlexLayout(flexEl Element, offsetX, offsetY, availableW, availableH int, getModule func(string) components.RuntimeComponent, rects *[]flex.Rect, elements *[]Element) (int, int) {
	if len(flexEl.Children) == 0 {
		return 0, 0
	}

	container := propsToContainer(flexEl.Props)

	var items []flex.Item
	var childElements []Element

	for _, child := range flexEl.Children {
		item := propsToItem(child.Props)

		w, h := estimateElementSize(child, getModule)
		item.IntrinsicW = w
		item.IntrinsicH = h

		items = append(items, item)
		childElements = append(childElements, child)
	}

	childRects := flex.Compute(container, availableW, availableH, items)

	for i, childRect := range childRects {
		if i >= len(childElements) {
			break
		}

		childEl := childElements[i]
		childAbsX := offsetX + childRect.X
		childAbsY := offsetY + childRect.Y
		childW := childRect.W
		childH := childRect.H

		if childEl.Type == "flex" {
			computeFlexLayout(childEl, childAbsX, childAbsY, childW, childH, getModule, rects, elements)
		} else {
			computeLayoutRecursive(childEl, childAbsX, childAbsY, childW, childH, true, getModule, rects, elements)
		}
	}

	totalW := 0
	totalH := 0
	for _, rect := range childRects {
		if rect.X+rect.W > totalW {
			totalW = rect.X + rect.W
		}
		if rect.Y+rect.H > totalH {
			totalH = rect.Y + rect.H
		}
	}

	return totalW, totalH
}

func estimateElementSize(el Element, getModule func(string) components.RuntimeComponent) (int, int) {
	switch el.Type {
	case "text":
		return estimateTextWidth(el.Text), 20
	case "button":
		return estimateTextWidth(el.Text) + 20, 24
	case "module":
		if getModule != nil {
			name, _ := el.Props["name"].(string)
			if mod := getModule(name); mod != nil {
				tree, err := mod.Render(context.Background())
				if err == nil && tree != nil {
					return estimateTreeWidth(tree), 20
				}
			}
		}
		return 50, 20
	case "flex":
		return estimateFlexSize(el, getModule)
	default:
		return 50, 20
	}
}

func estimateFlexSize(flexEl Element, getModule func(string) components.RuntimeComponent) (int, int) {
	if len(flexEl.Children) == 0 {
		return 0, 0
	}

	container := propsToContainer(flexEl.Props)
	totalW, totalH := 0, 0

	for _, child := range flexEl.Children {
		w, h := estimateElementSize(child, getModule)

		if container.Direction == flex.Row {
			totalW += w
			if h > totalH {
				totalH = h
			}
		} else {
			totalH += h
			if w > totalW {
				totalW = w
			}
		}
	}

	gap := container.Gap
	if container.Direction == flex.Row && len(flexEl.Children) > 1 {
		totalW += gap * (len(flexEl.Children) - 1)
	} else if container.Direction == flex.Column && len(flexEl.Children) > 1 {
		totalH += gap * (len(flexEl.Children) - 1)
	}

	return totalW, totalH
}

func collectFlexItems(flexEl Element, getModule func(string) components.RuntimeComponent) ([]flex.Item, []Element) {
	var items []flex.Item
	var elements []Element

	for _, child := range flexEl.Children {
		item := propsToItem(child.Props)
		w, h := estimateElementSize(child, getModule)
		item.IntrinsicW = w
		item.IntrinsicH = h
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

func estimateTreeWidth(tree *components.RenderTree) int {
	if tree == nil || tree.Root == nil {
		return 50
	}
	return measureTreeWidth(tree.Root)
}

func measureTreeWidth(node *components.RenderNode) int {
	if node.Type == components.RenderNodeText {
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
		if j, ok := propValue(root.Props, "justify").(string); ok {
			return j
		}
	}
	return ""
}

func GetOuterFlexAlign(root Element) string {
	if root.Type == "window" && len(root.Children) > 0 {
		root = root.Children[0]
	}
	if root.Type == "flex" {
		if a, ok := propValue(root.Props, "align").(string); ok {
			return a
		}
	}
	return ""
}

func propValue(props map[string]any, key string) any {
	if props == nil {
		return nil
	}
	if value, ok := props[key]; ok {
		return value
	}
	styleRaw, ok := props["style"]
	if !ok {
		return nil
	}
	style, ok := styleRaw.(map[string]any)
	if !ok {
		return nil
	}
	return style[key]
}
