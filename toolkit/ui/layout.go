package ui

import (
	"context"
	"strconv"

	flex "toolkit/flex"
	"toolkit/ui/components"

	dsl "toolkit/dsl"
)

// Element is a type alias for the DSL element type.
type Element = dsl.Element

const (
	elementTypeWindow = "window"
	elementTypeFlex   = "flex"
	elementTypeButton = "button"
	elementTypeText   = "text"
	elementTypeModule = "module"
	justifyFlexEnd    = "flex-end"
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
		case justifyFlexEnd, "end", "right":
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
	item.FlexGrow = propFloat(props, "flexGrow")
	item.FlexShrink = propFloat(props, "flexShrink")
	item.FlexBasis = propInt(props, "flexBasis")
	item.MinW = propInt(props, "minW")
	item.MinH = propInt(props, "minH")
	item.MaxW = propInt(props, "maxW")
	item.MaxH = propInt(props, "maxH")
	item.IntrinsicW = propInt(props, "intrinsicW")
	item.IntrinsicH = propInt(props, "intrinsicH")
	if val := propValue(props, "alignSelf"); val != nil {
		item.AlignSelf = convertAlignItems(val)
	}

	return item
}

// LayoutResult holds the computed flex layout with position rectangles and corresponding elements.
type LayoutResult struct {
	Rects    []flex.Rect
	Elements []Element
}

// ComputeLayout computes the flex-based layout for the given element tree.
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
	case elementTypeWindow:
		if len(el.Children) > 0 {
			return computeLayoutRecursive(el.Children[0], offsetX, offsetY, availableW, availableH, false, getModule, rects, elements)
		}
		return 0, 0

	case elementTypeFlex:
		return computeFlexLayout(el, offsetX, offsetY, availableW, availableH, getModule, rects, elements)

	case elementTypeText:
		w, h := sized(estimateTextWidth(el.Text), 20, availableW, availableH, useAssignedSize)
		return appendSizedRect(el, offsetX, offsetY, w, h, rects, elements)

	case elementTypeButton:
		w, h := sized(estimateTextWidth(el.Text)+20, 24, availableW, availableH, useAssignedSize)
		return appendSizedRect(el, offsetX, offsetY, w, h, rects, elements)

	case elementTypeModule:
		w, h := estimateModuleSize(el, useAssignedSize, getModule)
		w, h = sized(w, h, availableW, availableH, useAssignedSize)
		return appendSizedRect(el, offsetX, offsetY, w, h, rects, elements)

	default:
		w, h := sized(50, 20, availableW, availableH, useAssignedSize)
		return appendSizedRect(el, offsetX, offsetY, w, h, rects, elements)
	}
}

func computeFlexLayout(flexEl Element, offsetX, offsetY, availableW, availableH int, getModule func(string) components.RuntimeComponent, rects *[]flex.Rect, elements *[]Element) (int, int) {
	if len(flexEl.Children) == 0 {
		return 0, 0
	}

	container := propsToContainer(flexEl.Props)

	items := make([]flex.Item, 0, len(flexEl.Children))
	childElements := make([]Element, 0, len(flexEl.Children))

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

		if childEl.Type == elementTypeFlex {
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
	case elementTypeText:
		return estimateTextWidth(el.Text), 20
	case elementTypeButton:
		return estimateTextWidth(el.Text) + 20, 24
	case elementTypeModule:
		return estimateModuleElementSize(el, getModule)
	case elementTypeFlex:
		return estimateFlexSize(el, getModule)
	default:
		return 50, 20
	}
}

func estimateModuleElementSize(el Element, getModule func(string) components.RuntimeComponent) (int, int) {
	if getModule == nil {
		return 50, 20
	}
	name, ok := el.Props["name"].(string)
	if !ok {
		return 50, 20
	}
	mod := getModule(name)
	if mod == nil {
		return 50, 20
	}
	tree, err := mod.Render(context.Background())
	if err == nil && tree != nil {
		return estimateTreeWidth(tree), 20
	}
	return 50, 20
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
	items := make([]flex.Item, 0, len(flexEl.Children))
	elements := make([]Element, 0, len(flexEl.Children))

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

// GetOuterFlexJustify returns the justify value of the outer flex container, if present.
func GetOuterFlexJustify(root Element) string {
	if root.Type == elementTypeWindow && len(root.Children) > 0 {
		root = root.Children[0]
	}
	if root.Type == elementTypeFlex {
		if j, ok := propValue(root.Props, "justify").(string); ok {
			return j
		}
	}
	return ""
}

// GetOuterFlexAlign returns the align value of the outer flex container, if present.
func GetOuterFlexAlign(root Element) string {
	if root.Type == elementTypeWindow && len(root.Children) > 0 {
		root = root.Children[0]
	}
	if root.Type == elementTypeFlex {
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

func propInt(props map[string]any, key string) int {
	switch v := propValue(props, key).(type) {
	case int:
		return v
	case float64:
		return int(v)
	default:
		return 0
	}
}

func propFloat(props map[string]any, key string) float64 {
	switch v := propValue(props, key).(type) {
	case float64:
		return v
	case int:
		return float64(v)
	default:
		return 0
	}
}

func sized(w, h, availableW, availableH int, useAssignedSize bool) (int, int) {
	if !useAssignedSize {
		return w, h
	}
	if availableW > 0 {
		w = availableW
	}
	if availableH > 0 {
		h = availableH
	}
	return w, h
}

func appendSizedRect(el Element, x, y, w, h int, rects *[]flex.Rect, elements *[]Element) (int, int) {
	*rects = append(*rects, flex.Rect{X: x, Y: y, W: w, H: h})
	*elements = append(*elements, el)
	return w, h
}

func estimateModuleSize(el Element, useAssignedSize bool, getModule func(string) components.RuntimeComponent) (int, int) {
	w, h := 50, 20
	if getModule == nil || useAssignedSize {
		return w, h
	}
	name, ok := el.Props["name"].(string)
	if !ok {
		return 0, 0
	}
	mod := getModule(name)
	if mod == nil {
		return w, h
	}
	tree, err := mod.Render(context.Background())
	if err == nil && tree != nil {
		w = estimateTreeWidth(tree)
	}
	return w, h
}
