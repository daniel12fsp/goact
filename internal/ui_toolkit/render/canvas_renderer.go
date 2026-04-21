package render

import (
	"image"
	"image/color"

	"my_bar/internal/log"
	"my_bar/internal/ui_toolkit/ui/components"
)

type CanvasRenderer struct {
	fonts       *FontManager
	icons       *IconProvider
	theme       ThemeConfig
	debugRender bool
}

type ThemeConfig struct {
	Background     string
	Foreground     string
	ErrorColor     string
	ModuleGap      int
	GroupSpacing   int
	IconFontSize   int
	TextFontSize   int
	IconSpacing    int
	SeparatorWidth int
	BorderRadius   int
}

func NewCanvasRenderer(fonts *FontManager) (*CanvasRenderer, error) {
	return &CanvasRenderer{fonts: fonts, icons: NewIconProvider(), theme: DefaultThemeConfig()}, nil
}

func NewCanvasRendererWithIcons(fonts *FontManager, icons *IconProvider) (*CanvasRenderer, error) {
	return &CanvasRenderer{fonts: fonts, icons: icons, theme: DefaultThemeConfig()}, nil
}

func (r *CanvasRenderer) SetTheme(theme ThemeConfig) {
	r.theme = theme
}

func (r *CanvasRenderer) Theme() ThemeConfig {
	return r.theme
}

func DefaultThemeConfig() ThemeConfig {
	return ThemeConfig{
		Background:     "#1e1e1e",
		Foreground:     "#c8c8c8",
		ErrorColor:     "#ff6464",
		ModuleGap:      0,
		GroupSpacing:   20,
		IconFontSize:   14,
		TextFontSize:   12,
		IconSpacing:    5,
		SeparatorWidth: 0,
		BorderRadius:   0,
	}
}

func (r *CanvasRenderer) SetDebugRender(enabled bool) {
	r.debugRender = enabled
}

type RenderOutput struct {
	Objects []image.Image
	Regions []ClickRegion
	Width   int
	Height  int
}

func (r *CanvasRenderer) Image(trees []*components.RenderTree, width, height int, bg, fg *components.RenderColor, units []components.LayoutUnit) (*image.RGBA, []ClickRegion, error) {
	log.Debug("canvas: Image called", "tree_count", len(trees), "width", width, "height", height)

	canvas := NewCanvas(width, height, r.fonts)
	canvas.ClearClickRegions()
	if bg != nil {
		bgColor := color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: bg.A}
		canvas.Clear(bgColor)
	} else {
		canvas.Clear(color.RGBA{0, 0, 0, 255})
	}

	separatorWidth := r.theme.SeparatorWidth

	if len(units) > 0 {
		for _, unit := range units {
			moduleWidths := make([]int, 0, len(unit.ModuleIndices))
			measuredWidths := make([]int, 0, len(unit.ModuleIndices))
			for _, idx := range unit.ModuleIndices {
				if idx >= len(trees) {
					continue
				}
				tree := trees[idx]
				if tree == nil || tree.Root == nil {
					continue
				}
				w := r.measureNode(tree.Root)
				measuredWidths = append(measuredWidths, w)
				segW := w
				if segW > 0 && separatorWidth > 0 && unit.Segment.Background != nil {
					segW += separatorWidth
				}
				moduleWidths = append(moduleWidths, segW)
			}

			justify := unit.Justify
			if justify == "" {
				justify = "flex-start"
			}

			offsets := calculateModuleOffsetsWithGap(moduleWidths, unit.Width, justify, r.theme.ModuleGap)

			for i, idx := range unit.ModuleIndices {
				if idx >= len(trees) {
					continue
				}
				tree := trees[idx]
				if tree == nil || tree.Root == nil {
					continue
				}
				xOffset := unit.XOffset
				if i < len(offsets) {
					xOffset = unit.XOffset + offsets[i]
				}
				w := measuredWidths[i]

				seg := unit.Segment
				contentY := unit.YOffset
				if contentY < 0 {
					contentY = 0
				}

				contentH := unit.ContentHeight
				if contentH <= 0 {
					contentH = height
				}

				if contentY >= height {
					continue
				}

				if contentY+contentH > height {
					contentH = height - contentY
				}

				if contentH <= 0 {
					continue
				}
				if seg.Background != nil || seg.BorderRadius > 0 {
					segBg := ColorFromModuleColor(seg.Background)
					segFg := ColorFromModuleColor(seg.Foreground)
					segRadius := seg.BorderRadius
					if segRadius == 0 {
						segRadius = r.theme.BorderRadius
					}

					if seg.Background != nil {
						canvas.DrawRoundedRect(xOffset, 0, w, height, segRadius, segBg)
					}

					if i < len(unit.ModuleIndices)-1 && separatorWidth > 0 && seg.SeparatorBg != nil {
						sepColor := ColorFromModuleColor(seg.SeparatorBg)
						DrawPowerlineSeparator(canvas, xOffset+w, height, separatorWidth, sepColor, segFg, PowerlineRight)
					}

					r.renderNodeToImageWithFg(tree.Root, canvas, xOffset, contentY, w, contentH, &segFg)
				} else {
					r.renderNodeToImage(tree.Root, canvas, xOffset, contentY, w, contentH)
				}
			}
		}
	} else {
		currentX := 0
		for i, tree := range trees {
			if tree == nil || tree.Root == nil {
				log.Debug("canvas: skipping nil tree", "index", i)
				continue
			}

			log.Debug("canvas: rendering tree", "index", i, "root_type", tree.Root.Type)
			nodeWidth := r.measureNode(tree.Root)
			r.renderNodeToImage(tree.Root, canvas, currentX, 0, nodeWidth, height)
			currentX += nodeWidth + r.theme.ModuleGap
		}
	}

	log.Debug("canvas: Image complete", "regions", len(canvas.GetClickRegions()))
	return canvas.Image(), canvas.GetClickRegions(), nil
}

func calculateModuleOffsets(widths []int, groupWidth int, justify string) []int {
	offsets := make([]int, len(widths))
	if len(widths) == 0 {
		return offsets
	}

	totalWidth := 0
	for _, w := range widths {
		totalWidth += w
	}

	if groupWidth <= totalWidth {
		x := 0
		for i := range widths {
			offsets[i] = x
			x += widths[i]
		}
		return offsets
	}

	switch justify {
	case "center":
		x := (groupWidth - totalWidth) / 2
		for i := range widths {
			offsets[i] = x
			x += widths[i]
		}
	case "flex-end", "right":
		x := groupWidth - totalWidth
		for i := range widths {
			offsets[i] = x
			x += widths[i]
		}
	case "space-between":
		if len(widths) > 1 {
			spacing := (groupWidth - totalWidth) / (len(widths) - 1)
			x := 0
			for i := range widths {
				offsets[i] = x
				x += widths[i] + spacing
			}
		} else {
			offsets[0] = 0
		}
	case "space-around":
		spacing := (groupWidth - totalWidth) / len(widths)
		x := spacing / 2
		for i := range widths {
			offsets[i] = x
			x += widths[i] + spacing
		}
	case "space-evenly":
		spacing := (groupWidth - totalWidth) / (len(widths) + 1)
		x := spacing
		for i := range widths {
			offsets[i] = x
			x += widths[i] + spacing
		}
	default:
		x := 0
		for i := range widths {
			offsets[i] = x
			x += widths[i]
		}
	}

	return offsets
}

func calculateModuleOffsetsWithGap(widths []int, groupWidth int, justify string, gap int) []int {
	offsets := make([]int, len(widths))
	if len(widths) == 0 {
		return offsets
	}

	totalWidth := 0
	for _, w := range widths {
		totalWidth += w + gap
	}
	totalWidth -= gap

	if groupWidth <= totalWidth {
		x := 0
		for i := range widths {
			offsets[i] = x
			x += widths[i] + gap
		}
		return offsets
	}

	switch justify {
	case "center":
		x := (groupWidth - totalWidth) / 2
		for i := range widths {
			offsets[i] = x
			x += widths[i] + gap
		}
	case "flex-end", "right":
		x := groupWidth - totalWidth
		for i := range widths {
			offsets[i] = x
			x += widths[i] + gap
		}
	case "space-between":
		if len(widths) > 1 {
			spacing := (groupWidth - totalWidth) / (len(widths) - 1)
			x := 0
			for i := range widths {
				offsets[i] = x
				x += widths[i] + gap + spacing
			}
		} else {
			offsets[0] = 0
		}
	case "space-around":
		spacing := (groupWidth - totalWidth) / len(widths)
		x := spacing / 2
		for i := range widths {
			offsets[i] = x
			x += widths[i] + gap + spacing
		}
	case "space-evenly":
		spacing := (groupWidth - totalWidth) / (len(widths) + 1)
		x := spacing
		for i := range widths {
			offsets[i] = x
			x += widths[i] + gap + spacing
		}
	default:
		x := 0
		for i := range widths {
			offsets[i] = x
			x += widths[i] + gap
		}
	}

	return offsets
}

func (r *CanvasRenderer) measureNode(node *components.RenderNode) int {
	if node == nil {
		return 0
	}

	fontSize := node.Style.FontSize
	if fontSize <= 0 {
		fontSize = r.theme.TextFontSize
		if fontSize <= 0 {
			fontSize = 12
		}
	}

	paddingW := node.Style.Padding[1] + node.Style.Padding[3]
	marginW := node.Style.Margin[1] + node.Style.Margin[3]
	borderW := node.Style.BorderWidth * 2

	switch node.Type {
	case components.RenderNodeText:
		textWidth, _ := r.measureText(node.Text, fontSize)
		return textWidth + paddingW + marginW + borderW
	case components.RenderNodeIcon:
		w := fontSize
		if node.Style.Width > 0 {
			w = node.Style.Width
		}
		return w + paddingW + marginW + borderW
	case components.RenderNodeProgress:
		return 100
	case components.RenderNodeContainer:
		total := 0
		iconSpacing := r.theme.IconSpacing
		if iconSpacing <= 0 {
			iconSpacing = 5
		}
		for i, child := range node.Children {
			total += r.measureNode(child)
			if i < len(node.Children)-1 {
				total += iconSpacing
			}
		}
		return total + paddingW + marginW + borderW
	}
	return 0
}

func (r *CanvasRenderer) MeasureNode(node *components.RenderNode) int {
	return r.measureNode(node)
}

func (r *CanvasRenderer) measureNodeDimensions(node *components.RenderNode) (width, height int) {
	if node == nil {
		return 0, 0
	}

	fontSize := node.Style.FontSize
	if fontSize <= 0 {
		fontSize = r.theme.TextFontSize
		if fontSize <= 0 {
			fontSize = 12
		}
	}

	paddingW := node.Style.Padding[1] + node.Style.Padding[3]
	paddingH := node.Style.Padding[0] + node.Style.Padding[2]
	marginW := node.Style.Margin[1] + node.Style.Margin[3]
	marginH := node.Style.Margin[0] + node.Style.Margin[2]
	borderW := node.Style.BorderWidth * 2

	switch node.Type {
	case components.RenderNodeText:
		textWidth, textHeight := r.measureText(node.Text, fontSize)
		width = textWidth + paddingW + marginW + borderW
		height = textHeight + paddingH + marginH + borderW
	case components.RenderNodeIcon:
		width = fontSize
		if node.Style.Width > 0 {
			width = node.Style.Width
		}
		height = fontSize
		width += paddingW + marginW + borderW
		height += paddingH + marginH
	case components.RenderNodeProgress:
		width = 100
		height = fontSize
		width += paddingW + marginW
		height += paddingH + marginH
	case components.RenderNodeContainer:
		totalW := 0
		maxH := 0
		iconSpacing := r.theme.IconSpacing
		if iconSpacing <= 0 {
			iconSpacing = 5
		}
		for i, child := range node.Children {
			cw, ch := r.measureNodeDimensions(child)
			totalW += cw
			if ch > maxH {
				maxH = ch
			}
			if i < len(node.Children)-1 {
				totalW += iconSpacing
			}
		}
		width = totalW + paddingW + marginW + borderW
		height = maxH + paddingH + marginH
	default:
		width = 50 + paddingW + marginW
		height = 20 + paddingH + marginH
	}

	return
}

func (r *CanvasRenderer) MeasureNodeDimensions(node *components.RenderNode) (int, int) {
	return r.measureNodeDimensions(node)
}

func (r *CanvasRenderer) measureText(text string, fontSize int) (int, int) {
	if r.fonts != nil {
		w, h, err := r.fonts.MeasureText(text, fontSize)
		if err == nil {
			return w, h
		}
	}
	return len(text) * fontSize / 2, fontSize
}

func (r *CanvasRenderer) renderNodeToImage(node *components.RenderNode, c *Canvas, x, y, width, height int) {
	r.renderNodeToImageWithFg(node, c, x, y, width, height, nil)
}

func (r *CanvasRenderer) renderNodeToImageWithFg(node *components.RenderNode, c *Canvas, x, y, width, height int, defaultFg *color.RGBA) {
	if node == nil {
		return
	}

	r.renderBackground(node, c, x, y, width, height)

	if width > 0 && height > 0 {
		bounds := image.Rect(x, y, x+width, y+height)
		payload := node.EventPayload
		interactive := node.Interactive
		c.SetClickRegion(bounds, node.ModuleName, payload, interactive)
		if r.debugRender && interactive {
			c.DrawBorderedRect(x, y, width, height, color.RGBA{0, 0, 0, 0}, color.RGBA{255, 0, 0, 255}, 1)
		}
	}

	switch node.Type {
	case components.RenderNodeText:
		r.renderTextWithFg(node, c, x, y, width, height, defaultFg)
	case components.RenderNodeIcon:
		r.renderIconWithFg(node, c, x, y, width, height, defaultFg)
	case components.RenderNodeContainer:
		paddingLeft := node.Style.Padding[3]
		paddingTop := node.Style.Padding[0]
		currentX := x + paddingLeft + node.Style.BorderWidth
		currentY := y + paddingTop + node.Style.BorderWidth
		iconSpacing := r.theme.IconSpacing
		if iconSpacing <= 0 {
			iconSpacing = 5
		}
		for i, child := range node.Children {
			childWidth := r.measureNode(child)
			r.renderNodeToImageWithFg(child, c, currentX, currentY, childWidth, height-paddingTop-node.Style.Padding[2]-node.Style.BorderWidth, defaultFg)
			if i < len(node.Children)-1 {
				currentX += childWidth + iconSpacing
			} else {
				currentX += childWidth
			}
		}
	case components.RenderNodeProgress:
		r.renderProgressToImage(node, c, x, y, width, height)
	}
}

func (r *CanvasRenderer) renderBackground(node *components.RenderNode, c *Canvas, x, y, width, height int) {
	if node.Style.Background == nil && node.Style.BorderWidth == 0 {
		return
	}

	paddingLeft := node.Style.Padding[3]
	paddingTop := node.Style.Padding[0]
	paddingRight := node.Style.Padding[1]
	paddingBottom := node.Style.Padding[2]

	bgX := x + paddingLeft
	bgY := y + paddingTop
	bgW := width - paddingLeft - paddingRight
	bgH := height - paddingTop - paddingBottom
	if bgW < 0 {
		bgW = 0
	}
	if bgH < 0 {
		bgH = 0
	}

	if node.Style.Background != nil {
		bgColor := color.RGBA{
			R: node.Style.Background.R,
			G: node.Style.Background.G,
			B: node.Style.Background.B,
			A: node.Style.Background.A,
		}

		borderRadius := node.Style.BorderRadius

		if node.Style.BorderWidth > 0 && node.Style.BorderColor != nil {
			borderColor := color.RGBA{
				R: node.Style.BorderColor.R,
				G: node.Style.BorderColor.G,
				B: node.Style.BorderColor.B,
				A: node.Style.BorderColor.A,
			}
			if borderRadius > 0 {
				c.DrawBorderedRoundedRect(bgX, bgY, bgW, bgH, borderRadius, bgColor, borderColor, node.Style.BorderWidth)
			} else {
				c.DrawBorderedRect(bgX, bgY, bgW, bgH, bgColor, borderColor, node.Style.BorderWidth)
			}
		} else {
			if borderRadius > 0 {
				c.DrawRoundedRect(bgX, bgY, bgW, bgH, borderRadius, bgColor)
			} else {
				c.DrawFilledRect(bgX, bgY, bgW, bgH, bgColor)
			}
		}
	} else if node.Style.BorderWidth > 0 && node.Style.BorderColor != nil {
		borderColor := color.RGBA{
			R: node.Style.BorderColor.R,
			G: node.Style.BorderColor.G,
			B: node.Style.BorderColor.B,
			A: node.Style.BorderColor.A,
		}

		borderRadius := node.Style.BorderRadius
		if borderRadius > 0 {
			c.DrawBorderedRoundedRect(bgX, bgY, bgW, bgH, borderRadius, color.RGBA{0, 0, 0, 0}, borderColor, node.Style.BorderWidth)
		} else {
			c.DrawBorderedRect(bgX, bgY, bgW, bgH, color.RGBA{0, 0, 0, 0}, borderColor, node.Style.BorderWidth)
		}
	}
}

func (r *CanvasRenderer) renderTextWithFg(node *components.RenderNode, c *Canvas, x, y, width, height int, defaultFg *color.RGBA) {
	fontSize := node.Style.FontSize
	if fontSize <= 0 {
		fontSize = r.theme.TextFontSize
		if fontSize <= 0 {
			fontSize = 12
		}
	}

	var textColor color.RGBA
	if node.Style.Color != nil {
		textColor = color.RGBA{
			R: node.Style.Color.R,
			G: node.Style.Color.G,
			B: node.Style.Color.B,
			A: node.Style.Color.A,
		}
	} else if defaultFg != nil {
		textColor = *defaultFg
	} else {
		textColor = color.RGBA{R: 200, G: 200, B: 200, A: 255}
	}

	face, err := r.fonts.GetFace(fontSize)
	if err != nil {
		return
	}

	paddingLeft := node.Style.Padding[3]
	borderOffset := node.Style.BorderWidth

	textX := x + paddingLeft + borderOffset
	textY := y

	verticalOffset := (height - fontSize) / 2
	if verticalOffset < 0 {
		verticalOffset = 0
	}
	textY += verticalOffset

	c.DrawText(textX, textY, node.Text, face, textColor)
}

func (r *CanvasRenderer) renderTextToImage(node *components.RenderNode, c *Canvas, x, y, width, height int) {
	r.renderTextWithFg(node, c, x, y, width, height, nil)
}

func (r *CanvasRenderer) renderIconWithFg(node *components.RenderNode, c *Canvas, x, y, width, height int, _ *color.RGBA) {
	fontSize := node.Style.FontSize
	if fontSize <= 0 {
		fontSize = r.theme.IconFontSize
		if fontSize <= 0 {
			fontSize = 14
		}
	}

	imgSize := fontSize
	if node.Style.Width > 0 {
		imgSize = node.Style.Width
	}

	if r.icons != nil && node.IconSrc != "" {
		srcImg := r.icons.GetImage(node.IconSrc, imgSize)
		if srcImg != nil {
			bounds := srcImg.Bounds()
			img := c.Image()

			verticalOffset := (height - bounds.Dy()) / 2
			if verticalOffset < 0 {
				verticalOffset = 0
			}

			for dy := 0; dy < bounds.Dy() && dy < height; dy++ {
				for dx := 0; dx < bounds.Dx() && dx < width; dx++ {
					dstX := x + dx
					dstY := y + verticalOffset + dy
					if dstX < 0 || dstY < 0 || dstX >= img.Bounds().Dx() || dstY >= img.Bounds().Dy() {
						continue
					}
					src := color.RGBAModel.Convert(srcImg.At(bounds.Min.X+dx, bounds.Min.Y+dy)).(color.RGBA)
					dst := img.RGBAAt(dstX, dstY)
					img.SetRGBA(dstX, dstY, blendRGBAOver(dst, src))
				}
			}
			return
		}
	}
}

func blendRGBAOver(dst, src color.RGBA) color.RGBA {
	if src.A == 255 {
		return src
	}
	if src.A == 0 {
		return dst
	}

	sa := float64(src.A) / 255.0
	da := float64(dst.A) / 255.0
	outA := sa + da*(1.0-sa)
	if outA <= 0 {
		return color.RGBA{}
	}

	r := (float64(src.R)*sa + float64(dst.R)*da*(1.0-sa)) / outA
	g := (float64(src.G)*sa + float64(dst.G)*da*(1.0-sa)) / outA
	b := (float64(src.B)*sa + float64(dst.B)*da*(1.0-sa)) / outA

	return color.RGBA{R: uint8(r + 0.5), G: uint8(g + 0.5), B: uint8(b + 0.5), A: uint8(outA*255.0 + 0.5)}
}

func (r *CanvasRenderer) renderIconToImage(node *components.RenderNode, c *Canvas, x, y, width, height int) {
	r.renderIconWithFg(node, c, x, y, width, height, nil)
}

func (r *CanvasRenderer) renderProgressToImage(node *components.RenderNode, c *Canvas, x, y, w, h int) {
	bgColor := color.RGBA{R: 60, G: 60, B: 60, A: 255}
	if node.Style.Background != nil {
		bgColor = color.RGBA{
			R: node.Style.Background.R,
			G: node.Style.Background.G,
			B: node.Style.Background.B,
			A: node.Style.Background.A,
		}
	}

	padding := 2
	borderRadius := node.Style.BorderRadius
	if borderRadius > 0 {
		c.DrawRoundedRect(x+padding, y+padding, w-2*padding, h-2*padding, borderRadius, bgColor)
	} else {
		c.DrawFilledRect(x+padding, y+padding, w-2*padding, h-2*padding, bgColor)
	}
}
