package ui

import (
	"image"

	display "toolkit/displayer"
	"toolkit/log"
	"toolkit/ui/components"
)

// hover renders details separately from the bar, which is too short to contain
// a tooltip. Rendering shares the frame lock because font faces are not thread safe.
func (rt *FrameworkRuntime) hover(x, y int, text string) {
	popup, ok := rt.surface.(display.TooltipSurface)
	if !ok {
		return
	}
	rt.renderMu.Lock()
	defer rt.renderMu.Unlock()
	var img image.Image
	if text != "" {
		node := &components.RenderNode{Type: components.RenderNodeText, Text: text,
			Style: components.RenderStyle{FontSize: 14, Padding: [4]int{6, 10, 6, 10}}}
		width := rt.canvasRenderer.MeasureNode(node)
		background := &components.RenderColor{R: 38, G: 39, B: 54, A: 255}
		foreground := &components.RenderColor{R: 241, G: 245, B: 249, A: 255}
		node.Style.Color = foreground
		rendered, _, err := rt.canvasRenderer.Image([]*components.RenderTree{{Root: node}}, max(1, width), 32, background, foreground, nil)
		if err != nil {
			log.Error("toolkit/ui: render tooltip", "error", err)
			return
		}
		img = rendered
	}
	if err := popup.ShowTooltip(img, x, y); err != nil {
		log.Error("toolkit/ui: present tooltip", "error", err)
	}
}
