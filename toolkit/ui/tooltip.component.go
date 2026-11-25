package ui

import (
	"image"
	"strings"

	display "toolkit/displayer"
	"toolkit/log"
	"toolkit/ui/components"
)

// multilineTooltip lays out lines and optional tab-separated columns without
// depending on the configured font being monospaced.
func multilineTooltip(text string, foreground *components.RenderColor) *components.RenderNode {
	root := &components.RenderNode{Type: components.RenderNodeContainer,
		Style: components.RenderStyle{Direction: "column", Padding: [4]int{6, 10, 6, 10}, Gap: 4}}
	for _, line := range strings.Split(text, "\n") {
		row := &components.RenderNode{Type: components.RenderNodeContainer, Style: components.RenderStyle{Direction: "row"}}
		cells := strings.Split(line, "\t")
		for _, cell := range cells {
			style := components.RenderStyle{Color: foreground, FontSize: 14, Height: 22}
			if len(cells) > 1 {
				style.Width = 36
			}
			row.Children = append(row.Children, &components.RenderNode{Type: components.RenderNodeText, Text: cell, Style: style})
		}
		root.Children = append(root.Children, row)
	}
	return root
}

// hover renders details separately from the bar, which is too short to contain
// a tooltip. Rendering shares the frame lock because font faces are not thread safe.
func (rt *FrameworkRuntime) hover(x, y int, text string) {
	popup, ok := rt.surface.(display.TooltipSurface)
	if !ok {
		return
	}
	rt.renderMu.Lock()
	defer rt.renderMu.Unlock()
	if rt.popupText() != "" {
		return
	}
	rt.presentTransient(x, y, text, popup.ShowTooltip)
}

// presentTransient requires renderMu, since font faces are not thread safe.
func (rt *FrameworkRuntime) presentTransient(x, y int, text string, show func(image.Image, int, int) error) {
	var img image.Image
	if text != "" {
		node := &components.RenderNode{Type: components.RenderNodeText, Text: text,
			Style: components.RenderStyle{FontSize: 14, Padding: [4]int{6, 10, 6, 10}}}
		width := rt.canvasRenderer.MeasureNode(node)
		background := &components.RenderColor{R: 38, G: 39, B: 54, A: 255}
		foreground := &components.RenderColor{R: 241, G: 245, B: 249, A: 255}
		node.Style.Color = foreground
		height := 32
		if strings.Contains(text, "\n") {
			node = multilineTooltip(text, foreground)
			width, height = rt.canvasRenderer.MeasureNodeDimensions(node)
		}
		rendered, _, err := rt.canvasRenderer.Image([]*components.RenderTree{{Root: node}}, max(1, width), max(1, height), background, foreground, nil)
		if err != nil {
			log.Error("toolkit/ui: render tooltip", "error", err)
			return
		}
		img = rendered
	}
	if err := show(img, x, y); err != nil {
		log.Error("toolkit/ui: present tooltip", "error", err)
	}
}
