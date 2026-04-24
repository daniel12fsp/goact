package components

func BuildTextHighlightNode(text string, start, end int, baseStyle, highlightStyle RenderStyle) *RenderNode {
	runes := []rune(text)
	if start < 0 {
		start = 0
	}
	if end > len(runes) {
		end = len(runes)
	}
	if start >= end {
		return &RenderNode{Type: RenderNodeText, Text: text, Style: baseStyle}
	}

	container := &RenderNode{Type: RenderNodeContainer, Style: inlineTextStyle(baseStyle)}
	normalStyle := inlineTextStyle(baseStyle)
	selectedStyle := mergeHighlightStyle(normalStyle, highlightStyle)

	prefix := string(runes[:start])
	selected := string(runes[start:end])
	suffix := string(runes[end:])

	if prefix != "" {
		container.Children = append(container.Children, &RenderNode{Type: RenderNodeText, Text: prefix, Style: normalStyle})
	}
	if selected != "" {
		container.Children = append(container.Children, &RenderNode{Type: RenderNodeText, Text: selected, Style: selectedStyle})
	}
	if suffix != "" {
		container.Children = append(container.Children, &RenderNode{Type: RenderNodeText, Text: suffix, Style: normalStyle})
	}

	if len(container.Children) == 0 {
		return &RenderNode{Type: RenderNodeText, Text: text, Style: baseStyle}
	}

	return container
}

func inlineTextStyle(style RenderStyle) RenderStyle {
	return RenderStyle{
		Color:      style.Color,
		FontSize:   style.FontSize,
		FontWeight: style.FontWeight,
	}
}

func mergeHighlightStyle(base, override RenderStyle) RenderStyle {
	style := base
	if override.Color != nil {
		style.Color = override.Color
	}
	if override.Background != nil {
		style.Background = override.Background
	}
	if override.FontSize > 0 {
		style.FontSize = override.FontSize
	}
	if override.FontWeight > 0 {
		style.FontWeight = override.FontWeight
	}
	return style
}
