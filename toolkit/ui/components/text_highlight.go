package components

// BuildTextHighlightNode returns a RenderNode with text split into normal and
// highlighted segments based on the given rune range.
func BuildTextHighlightNode(text string, start, end int, baseStyle, highlightStyle RenderStyle) *RenderNode {
	runes := []rune(text)
	if start < 0 {
		start = 0
	}
	if end < 0 {
		end = 0
	}
	if end > len(runes) {
		end = len(runes)
	}
	if start >= end {
		return &RenderNode{Type: RenderNodeText, Text: text, Style: baseStyle}
	}

	normalStyle := inlineTextStyle(baseStyle)
	selectedStyle := mergeHighlightStyle(normalStyle, highlightStyle)

	// Keep selection rendering inline (no block backgrounds/borders) and ensure
	// the container uses the same font metrics as its children, stretched to
	// avoid height jumps.
	container := &RenderNode{
		Type: RenderNodeContainer,
		Style: RenderStyle{
			Color:      normalStyle.Color,
			FontSize:   normalStyle.FontSize,
			FontWeight: normalStyle.FontWeight,
			Direction:  "row",
			Justify:    "flex-start",
			Align:      "stretch",
		},
	}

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
