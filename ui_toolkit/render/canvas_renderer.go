package render

import (
	"image"
	"image/color"
	"strings"

	flex "ui_toolkit/flex"
	"ui_toolkit/log"
	"ui_toolkit/ui/components"
)

type CanvasRenderer interface {
	Theme() ThemeConfig
	SetTheme(theme ThemeConfig)
	MeasureNode(node *components.RenderNode) int
	Image(trees []*components.RenderTree, width, height int, bg, fg *components.RenderColor, units []components.LayoutUnit) (*image.RGBA, []ClickRegion, error)
}

type canvasRenderer struct {
	fonts       FontManager
	images      ImageProvider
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

func NewCanvasRenderer(fonts FontManager) (CanvasRenderer, error) {
	return &canvasRenderer{fonts: fonts, images: NoopImageProvider{}, theme: DefaultThemeConfig()}, nil
}

func NewCanvasRendererWithImages(fonts FontManager, images ImageProvider) (CanvasRenderer, error) {
	if images == nil {
		images = NoopImageProvider{}
	}
	return &canvasRenderer{fonts: fonts, images: images, theme: DefaultThemeConfig()}, nil
}

func (r *canvasRenderer) SetTheme(theme ThemeConfig) {
	r.theme = theme
}

func (r *canvasRenderer) Theme() ThemeConfig {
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
		IconSpacing:    0,
		SeparatorWidth: 0,
		BorderRadius:   0,
	}
}

func (r *canvasRenderer) SetDebugRender(enabled bool) {
	r.debugRender = enabled
}

type RenderOutput struct {
	Objects []image.Image
	Regions []ClickRegion
	Width   int
	Height  int
}

//nolint:gocyclo,nestif,funlen // renderer handles layout-unit and fallback rendering paths with many style branches
func (r *canvasRenderer) Image(trees []*components.RenderTree, width, height int, bg, fg *components.RenderColor, units []components.LayoutUnit) (*image.RGBA, []ClickRegion, error) {
	log.Debug("canvas: Image called", "tree_count", len(trees), "width", width, "height", height)

	canvas := NewCanvas(width, height, r.fonts)
	canvas.ClearClickRegions()
	if bg != nil {
		bgColor := color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: bg.A}
		canvas.Clear(bgColor)
	} else {
		canvas.Clear(mustRGBAFromHex("#000000ff"))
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

//nolint:gocyclo // justify modes with gap handling are implemented inline
func (r *canvasRenderer) computeContainerChildLayout(node *components.RenderNode, parentW, parentH int) []flex.Rect {
	if node == nil || len(node.Children) == 0 {
		return nil
	}

	direction := convertRenderDirection(node.Style.Direction)
	justify := convertRenderJustify(node.Style.Justify)
	align := convertRenderAlign(node.Style.Align)
	gap := node.Style.Gap
	if gap <= 0 {
		gap = r.theme.IconSpacing
		if node.ModuleName == "" && node.Style.Background == nil && len(node.Children) > 1 {
			for _, child := range node.Children {
				if child != nil && child.ModuleName != "" {
					gap = r.theme.ModuleGap
					break
				}
			}
		}
	}
	if gap < 0 {
		gap = 0
	}

	items := make([]flex.Item, 0, len(node.Children))
	for _, child := range node.Children {
		if child == nil {
			items = append(items, flex.Item{})
			continue
		}
		childW, childH := r.measureNodeDimensions(child)
		if childW <= 0 {
			childW = r.measureNode(child)
		}
		if childH <= 0 {
			childH = parentH
		} else if node.ModuleName == "" && child.Type == components.RenderNodeContainer && child.Style.Background != nil {
			childH = parentH
		}
		items = append(items, flex.Item{
			IntrinsicW: childW,
			IntrinsicH: childH,
			FlexGrow:   float64(child.Style.Flex),
			FlexShrink: float64(child.Style.FlexShrink),
			FlexBasis:  child.Style.FlexBasis,
		})
	}

	container := flex.Container{
		Direction:      direction,
		JustifyContent: justify,
		AlignItems:     align,
		Gap:            gap,
	}
	return flex.Compute(container, parentW, parentH, items)
}

func convertRenderDirection(raw string) flex.Direction {
	switch raw {
	case "column":
		return flex.Column
	default:
		return flex.Row
	}
}

func convertRenderJustify(raw string) flex.JustifyContent {
	switch raw {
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
	default:
		return flex.JustifyFlexStart
	}
}

func convertRenderAlign(raw string) flex.AlignItems {
	switch raw {
	case "flex-start", "start":
		return flex.AlignFlexStart
	case "center":
		return flex.AlignCenter
	case "flex-end", "end":
		return flex.AlignFlexEnd
	case "baseline":
		return flex.AlignBaseline
	default:
		return flex.AlignCenter
	}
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

func (r *canvasRenderer) measureNode(node *components.RenderNode) int {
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
		w := 0
		if node.Style.Width > 0 {
			w = node.Style.Width
		} else {
			textWidth, _ := r.measureText(node.Text, fontSize)
			w = textWidth
		}
		return w + paddingW + marginW + borderW
	case components.RenderNodeImage:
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
		if iconSpacing < 0 {
			iconSpacing = 0
		}
		if node.Style.Width > 0 {
			return node.Style.Width + paddingW + marginW + borderW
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

func (r *canvasRenderer) MeasureNode(node *components.RenderNode) int {
	return r.measureNode(node)
}

func (r *canvasRenderer) measureNodeDimensions(node *components.RenderNode) (width, height int) {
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
		if node.Style.Width > 0 {
			width = node.Style.Width
		} else {
			width = textWidth
		}
		width += paddingW + marginW + borderW
		height = textHeight + paddingH + marginH + borderW
	case components.RenderNodeImage:
		width = fontSize
		if node.Style.Width > 0 {
			width = node.Style.Width
		}
		height = fontSize
		width += paddingW + marginW + borderW
		height += paddingH + marginH + borderW
	case components.RenderNodeProgress:
		width = 100
		height = fontSize
		width += paddingW + marginW + borderW
		height += paddingH + marginH + borderW
	case components.RenderNodeContainer:
		totalW := 0
		maxH := 0
		iconSpacing := r.theme.IconSpacing
		if iconSpacing < 0 {
			iconSpacing = 0
		}
		if node.Style.Width > 0 {
			width = node.Style.Width + paddingW + marginW + borderW
		} else {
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
		}
		height = maxH + paddingH + marginH + borderW
	default:
		width = 50 + paddingW + marginW + borderW
		height = 20 + paddingH + marginH + borderW
	}

	return
}

func (r *canvasRenderer) MeasureNodeDimensions(node *components.RenderNode) (int, int) {
	return r.measureNodeDimensions(node)
}

func (r *canvasRenderer) measureText(text string, fontSize int) (int, int) {
	if r.fonts != nil {
		w, h, err := r.fonts.MeasureText(text, fontSize)
		if err == nil {
			return w, h
		}
	}
	return len(text) * fontSize / 2, fontSize
}

func (r *canvasRenderer) renderNodeToImage(node *components.RenderNode, c *Canvas, x, y, width, height int) {
	r.renderNodeToImageWithFg(node, c, x, y, width, height, nil)
}

//nolint:gocyclo // rendering path handles node types, nesting, spacing, and alignment in one switch
func (r *canvasRenderer) renderNodeToImageWithFg(node *components.RenderNode, c *Canvas, x, y, width, height int, defaultFg *color.RGBA) {
	if node == nil {
		return
	}

	nodeX, nodeY, nodeW, nodeH := marginAdjustedRect(node.Style, x, y, width, height)
	if nodeW <= 0 || nodeH <= 0 {
		return
	}

	r.renderBackground(node, c, nodeX, nodeY, nodeW, nodeH)

	if nodeW > 0 && nodeH > 0 {
		bounds := image.Rect(nodeX, nodeY, nodeX+nodeW, nodeY+nodeH)
		payload := node.EventPayload
		interactive := node.Interactive
		c.SetClickRegion(bounds, node.ModuleName, payload, interactive)
		if r.debugRender && interactive {
			c.DrawBorderedRect(nodeX, nodeY, nodeW, nodeH, mustRGBAFromHex("#00000000"), mustRGBAFromHex("#ff0000ff"), 1)
		}
	}

	switch node.Type {
	case components.RenderNodeText:
		r.renderTextWithFg(node, c, nodeX, nodeY, nodeW, nodeH, defaultFg)
	case components.RenderNodeImage:
		r.renderImageWithFallback(node, c, nodeX, nodeY, nodeW, nodeH)
	case components.RenderNodeContainer:
		paddingLeft := node.Style.Padding[3]
		paddingRight := node.Style.Padding[1]
		paddingTop := node.Style.Padding[0]
		paddingBottom := node.Style.Padding[2]
		border := node.Style.BorderWidth
		innerX := nodeX + paddingLeft + border
		innerY := nodeY + paddingTop + border
		innerW := nodeW - paddingLeft - paddingRight - border*2
		innerH := nodeH - paddingTop - paddingBottom - border*2
		if innerW < 0 {
			innerW = 0
		}
		if innerH < 0 {
			innerH = 0
		}
		layout := r.computeContainerChildLayout(node, innerW, innerH)
		for i, child := range node.Children {
			if child == nil || i >= len(layout) {
				continue
			}
			rect := layout[i]
			r.renderNodeToImageWithFg(child, c, innerX+rect.X, innerY+rect.Y, rect.W, rect.H, defaultFg)
		}
	case components.RenderNodeProgress:
		r.renderProgressToImage(node, c, nodeX, nodeY, nodeW, nodeH)
	}
}

//nolint:nestif // background drawing combines fill/border/radius permutations
func (r *canvasRenderer) renderBackground(node *components.RenderNode, c *Canvas, x, y, width, height int) {
	if node.Style.Background == nil && node.Style.BorderWidth == 0 {
		return
	}

	bgX := x
	bgY := y
	bgW := width
	bgH := height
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
			c.DrawBorderedRoundedRect(bgX, bgY, bgW, bgH, borderRadius, mustRGBAFromHex("#00000000"), borderColor, node.Style.BorderWidth)
		} else {
			c.DrawBorderedRect(bgX, bgY, bgW, bgH, mustRGBAFromHex("#00000000"), borderColor, node.Style.BorderWidth)
		}
	}
}

func (r *canvasRenderer) renderTextWithFg(node *components.RenderNode, c *Canvas, x, y, width, height int, defaultFg *color.RGBA) {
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
		textColor = mustRGBAFromHex("#c8c8c8ff")
	}

	face, err := r.fonts.GetFace(fontSize)
	if err != nil {
		return
	}

	paddingLeft := node.Style.Padding[3]
	paddingRight := node.Style.Padding[1]
	paddingTop := node.Style.Padding[0]
	paddingBottom := node.Style.Padding[2]
	borderOffset := node.Style.BorderWidth

	textX := x + paddingLeft + borderOffset
	textY := y + paddingTop + borderOffset

	_, textHeight := r.measureText(node.Text, fontSize)
	contentHeight := height - paddingTop - paddingBottom - borderOffset*2
	if contentHeight < 0 {
		contentHeight = 0
	}
	verticalOffset := (contentHeight - textHeight) / 2
	if verticalOffset < 0 {
		verticalOffset = 0
	}
	textY += verticalOffset

	availableWidth := width - paddingLeft - paddingRight - borderOffset*2
	if availableWidth <= 0 {
		return
	}

	text := node.Text
	tailClip := strings.HasPrefix(node.EventPayload, "input:")
	text = r.clipTextToWidth(text, availableWidth, fontSize, tailClip)
	if text == "" {
		return
	}
	_ = c.DrawText(textX, textY, text, face, textColor)
}

func (r *canvasRenderer) clipTextToWidth(text string, width, fontSize int, tail bool) string {
	if text == "" || width <= 0 {
		return ""
	}
	if w, _ := r.measureText(text, fontSize); w <= width {
		return text
	}

	runes := []rune(text)
	if len(runes) == 0 {
		return ""
	}

	if tail {
		for len(runes) > 0 {
			candidate := string(runes)
			w, _ := r.measureText(candidate, fontSize)
			if w <= width {
				return candidate
			}
			runes = runes[1:]
		}
		return ""
	}

	for len(runes) > 0 {
		candidate := string(runes)
		w, _ := r.measureText(candidate, fontSize)
		if w <= width {
			return candidate
		}
		runes = runes[:len(runes)-1]
	}
	return ""
}

func marginAdjustedRect(style components.RenderStyle, x, y, width, height int) (int, int, int, int) {
	marginLeft := style.Margin[3]
	marginTop := style.Margin[0]
	marginRight := style.Margin[1]
	marginBottom := style.Margin[2]

	nodeX := x + marginLeft
	nodeY := y + marginTop
	nodeW := width - marginLeft - marginRight
	nodeH := height - marginTop - marginBottom
	if nodeW < 0 {
		nodeW = 0
	}
	if nodeH < 0 {
		nodeH = 0
	}

	return nodeX, nodeY, nodeW, nodeH
}

//nolint:gocyclo,nestif // image rendering supports compositing and fallback paths
func (r *canvasRenderer) renderImageWithFallback(node *components.RenderNode, c *Canvas, x, y, width, height int) {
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

	if r.images != nil && node.ImageSrc != "" {
		drawable, err := r.images.GetImage(node.ImageSrc, imgSize)
		if err == nil && drawable != nil && drawable.Image() != nil {
			srcImg := drawable.Image()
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

	alt := node.ImageAlt
	if alt == "" {
		alt = "No image"
	}
	r.drawImagePlaceholder(c, x, y, width, height, alt)
}

func (r *canvasRenderer) drawImagePlaceholder(c *Canvas, x, y, width, height int, text string) {
	if width <= 0 || height <= 0 {
		return
	}
	placeholderBg := mustRGBAFromHex("#3c3c3cff")
	placeholderFg := mustRGBAFromHex("#dcdcdcff")
	c.DrawBorderedRect(x, y, width, height, placeholderBg, placeholderFg, 1)

	if text == "" || r.fonts == nil {
		return
	}

	fontSize := r.theme.TextFontSize
	if fontSize <= 0 {
		fontSize = 12
	}
	face, err := r.fonts.GetFace(fontSize)
	if err != nil {
		return
	}
	maxChars := width / (fontSize / 2)
	if maxChars <= 0 {
		return
	}
	if len(text) > maxChars {
		if maxChars > 3 {
			text = text[:maxChars-3] + "..."
		} else {
			text = text[:maxChars]
		}
	}
	_ = c.DrawText(x+2, y+(height-fontSize)/2, text, face, placeholderFg)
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

func (r *canvasRenderer) renderProgressToImage(node *components.RenderNode, c *Canvas, x, y, w, h int) {
	bgColor := mustRGBAFromHex("#3c3c3cff")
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
