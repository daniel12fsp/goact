package headless

import (
	"fmt"
	"image"
	"math"
	"reflect"
	"sort"
	"strings"

	adapter "toolkit/adapter/headless"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/font"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/styles"
)

// SelectionHighlightColor is the colour used for selected text background.
var SelectionHighlightColor = styles.NewColor(59, 130, 246, 180) // blue-ish, more visible than 80 alpha

// Rasterizer renders layout.DrawOp slices into RGBA PixelBuffers.
//
// Dependencies (style registry, font provider) are injected at construction.
// Image pixel providers are supplied per Rasterize call because images
// are resource handles resolved per frame.
type Rasterizer struct {
	registry           *styles.Registry
	fontProvider       font.Provider
	cursorBlinkVisible bool

	// fontCache stores loaded font faces keyed by "family:size".
	// Faces are reused across frames for performance.
	fontCache map[string]font.Face
}

// NewRasterizer creates a Rasterizer that resolves styles via registry and
// loads glyphs via fontProvider. Both may be nil (styles default to zero,
// text ops render nothing). Cursor blink starts visible.
func NewRasterizer(registry *styles.Registry, fontProvider font.Provider) *Rasterizer {
	return &Rasterizer{
		registry:           registry,
		fontProvider:       fontProvider,
		cursorBlinkVisible: true,
		fontCache:          make(map[string]font.Face),
	}
}

// SetCursorBlinkVisible sets whether the cursor blink is in the visible
// phase. The renderer draws a cursor for focused input fields only when
// this is true.
func (r *Rasterizer) SetCursorBlinkVisible(v bool) {
	r.cursorBlinkVisible = v
}

// Rasterize renders ops into buf in order. imageProviders maps an image
// source path (the value carried in layout.DrawOp.Data) to a
// core.PixelImageProvider for sampled rendering.
//
// The clip stack is local to this call — subsequent calls start with an
// empty clip stack (i.e. no clipping).
func (r *Rasterizer) Rasterize(buf *adapter.PixelBuffer, ops []layout.DrawOp, imageProviders map[string]core.PixelImageProvider) {
	if buf == nil || len(ops) == 0 {
		return
	}

	clipStack := newClipStack(buf.Width, buf.Height)

	for _, op := range ops {
		switch op.Kind {
		case layout.DrawOpRect:
			r.rasterizeRect(buf, &op, clipStack)
		case layout.DrawOpBorder:
			r.rasterizeBorder(buf, &op, clipStack)
		case layout.DrawOpText:
			r.rasterizeText(buf, &op, clipStack)
		case layout.DrawOpImage:
			r.rasterizeImage(buf, &op, clipStack, imageProviders)
		case layout.DrawOpClip:
			clipStack.push(rectFromDrawOp(&op))
		case layout.DrawOpClipPop:
			clipStack.pop()
		}
	}
}

// --- rect fill ---

func (r *Rasterizer) rasterizeRect(buf *adapter.PixelBuffer, op *layout.DrawOp, cs *clipStack) {
	style := r.resolveConditionalStyleFromOp(op)
	rs, ok := r.resolveStyle(style)
	if !ok {
		return
	}

	rr := rectFromDrawOp(op)
	cr := cs.current()
	if rr.Dx() <= 0 || rr.Dy() <= 0 {
		return
	}

	if !rs.Shadow.IsZero() {
		drawRoundedShadow(buf, rr, rs.Radius, rs.Shadow, cr)
	}

	fillRR := intersectRect(rr, cr)
	if fillRR.Dx() > 0 && fillRR.Dy() > 0 {
		if rs.Gradient.Enabled {
			fillVerticalGradientRounded(buf, rr, fillRR, rs.Radius, rs.Gradient)
		} else if visibleColor(rs.Background) {
			fillRoundedRect(buf, fillRR, rs.Radius, cr, rs.Background)
		}
		drawRoundedBorder(buf, rr, rs.Radius, rs.Border, cr)
	}
}

func (r *Rasterizer) resolveStyle(sid styles.ID) (styles.ResolvedStyle, bool) {
	if r.registry == nil || sid == "" {
		return styles.ResolvedStyle{}, false
	}
	return r.registry.Resolve(sid)
}

func (r *Rasterizer) resolveFillColor(sid styles.ID) *styles.Color {
	if r.registry == nil || sid == "" {
		return nil
	}
	rs, ok := r.registry.Resolve(sid)
	if !ok {
		return nil
	}
	c := rs.Background
	_, _, _, a := c.RGBA()
	if a == 0 {
		return nil
	}
	return &c
}

func (r *Rasterizer) resolveFGColor(sid styles.ID) *styles.Color {
	if r.registry == nil || sid == "" {
		return nil
	}
	rs, ok := r.registry.Resolve(sid)
	if !ok {
		return nil
	}
	c := rs.Foreground
	return &c
}

func (r *Rasterizer) resolveBorderColor(sid styles.ID) *styles.Color {
	rs, ok := r.resolveStyle(sid)
	if !ok || rs.Border.Width <= 0 || !visibleColor(rs.Border.Color) {
		return nil
	}
	c := rs.Border.Color
	return &c
}

// --- borders ---

func (r *Rasterizer) rasterizeBorder(buf *adapter.PixelBuffer, op *layout.DrawOp, cs *clipStack) {
	var bd layout.BorderDesc
	if op.Data != nil {
		if d, ok := op.Data.(layout.BorderDesc); ok {
			bd = d
		}
	}

	style := r.resolveConditionalStyleFromOp(op)
	fill := r.resolveBorderColor(style)
	if fill == nil {
		fill = r.resolveFillColor(style)
	}
	if fill == nil {
		// Fall back to foreground if background not set.
		fill = r.resolveFGColor(style)
	}
	if fill == nil {
		// If neither, use a default medium gray so borders are visible.
		dflt := styles.NewColor(128, 128, 128, 255)
		fill = &dflt
	}

	rr := rectFromDrawOp(op)
	cr := cs.current()
	rr = intersectRect(rr, cr)
	if rr.Dx() <= 0 || rr.Dy() <= 0 {
		return
	}

	if roundedBorderDesc(bd) {
		rs, ok := r.resolveStyle(style)
		if ok && rs.Radius > 0 {
			outer := rectFromFlexRect(bd.Outer)
			width := borderDescWidth(bd)
			if rs.Border.Width > width {
				width = rs.Border.Width
			}
			drawRoundedBorderSegment(buf, rr, outer, rs.Radius, width, *fill, cr)
			return
		}
	}

	// Border segments without rounded metadata are already thin strips.
	fillRect(buf, rr, *fill)
}

// Snapshot renders ops into a new PixelBuffer of the given dimensions
// and returns the buffer. This is a convenience for snapshot capture and
// PNG encoding — the caller can immediately pass the result to EncodePNG
// or SavePNG without creating an intermediate buffer.
//
// imageProviders may be nil when no DrawOpImage ops use custom providers.
func (r *Rasterizer) Snapshot(width, height int, ops []layout.DrawOp, imageProviders map[string]core.PixelImageProvider) *adapter.PixelBuffer {
	buf := adapter.NewPixelBuffer(width, height)
	r.Rasterize(buf, ops, imageProviders)
	return buf
}

// --- bitmap text + input field (cursor, selection, placeholder) ---

func (r *Rasterizer) rasterizeText(buf *adapter.PixelBuffer, op *layout.DrawOp, cs *clipStack) {
	cr := cs.current()

	// Load the font face from the style's font properties.
	if r.fontProvider == nil {
		return
	}
	fontFamily, fontSize := r.resolveFont(op.Style)
	face := r.getFontFace(fontFamily, fontSize)
	if face == nil {
		return
	}

	inp, isInput := op.Data.(layout.InputFieldData)

	_, padLeft := r.resolveTextPadding(op.Style)

	// Calculate rect boundaries.
	rectX := int(math.Round(op.Rect.X))
	rectY := int(math.Round(op.Rect.Y))
	rectW := int(math.Round(op.Rect.Width))
	rectH := int(math.Round(op.Rect.Height))

	lineHeight := face.Metrics().LineHeight
	if lineHeight < 1 {
		lineHeight = face.Metrics().Height
	}

	originX := rectX + int(padLeft)

	// Vertical centering: center text/caret within the input rect.
	originY := rectY
	if isInput {
		originY = rectY + (rectH-lineHeight)/2
	}
	baseline := originY + face.Metrics().Ascent

	// Input-local clip: pixels must not appear outside input content rect.
	contentRect := image.Rect(originX, originY, originX+rectW-int(padLeft)*2, originY+lineHeight)
	if isInput {
		clipRect := intersectRect(contentRect, cr)
		cs.push(clipRect)
		defer cs.pop()
	}

	// Resolve conditional style per D003 priority: error > focused > hover > base.
	resolvedStyle := r.resolveConditionalStyle(op.Style, inp)

	// Determine what text to render: for input fields, use Text if non-empty,
	// otherwise Placeholder. For plain string ops, use the string directly.
	var text string
	var isPlaceholder bool
	if isInput {
		if inp.Text != "" {
			text = inp.Text
		} else {
			text = inp.Placeholder
			isPlaceholder = true
		}
	} else {
		text = textFromDrawOpData(op.Data)
	}

	if text == "" {
		// Still draw cursor on empty focused field when blink visible.
		if isInput && inp.HasFocus && r.cursorBlinkVisible {
			drawCursor(buf, face, originX, originY, baseline, inp.CursorPos, fgOrDefault(r, resolvedStyle), cr)
		}
		return
	}

	fg := fgOrDefault(r, resolvedStyle)

	glyphAdvances := computeGlyphAdvances(face, text)
	totalTextW := sumAdvances(glyphAdvances, 0, len(glyphAdvances))

	viewportW := rectW - int(padLeft)*2
	if viewportW < 1 {
		viewportW = 1
	}
	scrollX, drawOriginX := r.computeTextScroll(inp, isInput, viewportW, originX, glyphAdvances, totalTextW)

	r.renderTextContent(buf, cs, inp, isInput, face, text, isPlaceholder,
		fg, glyphAdvances, totalTextW, viewportW, drawOriginX, originY, baseline, lineHeight, scrollX)
}

func (r *Rasterizer) computeTextScroll(inp layout.InputFieldData, isInput bool, viewportW, originX int, glyphAdvances []int, totalTextW int) (scrollX, drawOriginX int) {
	if isInput {
		scrollX = core.ClampInputScrollOffset(inp.ScrollOffset, viewportW, glyphAdvances)
		if totalTextW > viewportW {
			scrollX = core.EnsureInputCursorVisible(inp.CursorPos, viewportW, scrollX, glyphAdvances)
		}
	}
	drawOriginX = originX - scrollX
	if isInput && totalTextW <= viewportW && inp.Alignment == int(core.InputAlignEnd) {
		drawOriginX = originX + viewportW - totalTextW
	}
	return
}

func (r *Rasterizer) renderTextContent(buf *adapter.PixelBuffer, cs *clipStack, inp layout.InputFieldData, isInput bool, face font.Face, text string, isPlaceholder bool, fg *styles.Color, glyphAdvances []int, totalTextW, viewportW, drawOriginX, originY, baseline, lineHeight, scrollX int) {
	// Selection highlight: draw behind the text.
	if isInput && inp.SelectionStart != inp.SelectionEnd {
		selStart, selEnd := normalizeSelection(inp.SelectionStart, inp.SelectionEnd, len([]rune(text)))
		selX := drawOriginX + sumAdvances(glyphAdvances, 0, selStart)
		selW := sumAdvances(glyphAdvances, selStart, selEnd)
		if selW > 0 {
			selRect := image.Rect(selX, originY, selX+selW, originY+lineHeight)
			selRect = intersectRect(selRect, cs.current())
			fillRect(buf, selRect, SelectionHighlightColor)
		}
	}

	// For placeholder text, dim the foreground.
	drawColor := fg
	if isPlaceholder {
		dimmed := dimColor(*fg, 100)
		drawColor = &dimmed
	}

	// Draw text glyphs.
	x := drawOriginX
	for i, rn := range text {
		g := face.Glyph(rn)
		if g == nil {
			x += glyphAdvances[i]
			continue
		}
		drawX := x + g.BearingX
		drawY := baseline - g.BearingY
		rasterizeGlyph(buf, g, drawX, drawY, drawColor, cs.current())
		x += g.Advance + face.Kerning(0, rn)
	}

	if isInput {
		drawInputOverflowIndicators(buf, r, inp, drawOriginX+scrollX, originY, viewportW, lineHeight, scrollX, totalTextW, cs.current())

		// Cursor bar: drawn after text only when blink is visible.
		if inp.HasFocus && r.cursorBlinkVisible {
			cursorPos := inp.CursorPos
			runes := []rune(text)
			if cursorPos > len(runes) {
				cursorPos = len(runes)
			}
			if cursorPos < 0 {
				cursorPos = 0
			}
			cursorDrawX := drawOriginX + sumAdvances(glyphAdvances, 0, cursorPos)
			drawCursor(buf, face, cursorDrawX, originY, baseline, 0, fg, cs.current())
		}
	}
}

func drawInputOverflowIndicators(buf *adapter.PixelBuffer, r *Rasterizer, inp layout.InputFieldData, originX, originY, viewportW, lineHeight, scrollX, totalTextW int, clipRect image.Rectangle) {
	if totalTextW <= viewportW {
		return
	}
	if scrollX > 0 {
		fillRect(buf, intersectRect(image.Rect(originX, originY, originX+2, originY+lineHeight), clipRect), overflowIndicatorColor(r, inp.OverflowIndicatorLeftStyle))
	}
	if scrollX < totalTextW-viewportW {
		fillRect(buf, intersectRect(image.Rect(originX+viewportW-2, originY, originX+viewportW, originY+lineHeight), clipRect), overflowIndicatorColor(r, inp.OverflowIndicatorRightStyle))
	}
}

func overflowIndicatorColor(r *Rasterizer, sid styles.ID) styles.Color {
	if c := r.resolveFGColor(sid); c != nil {
		return *c
	}
	return styles.NewColor(255, 255, 255, 96)
}

// drawCursor draws a 1px-wide vertical cursor bar at the given x position.
// The cursor spans the full line height (LineHeight from font metrics).
func drawCursor(buf *adapter.PixelBuffer, face font.Face, x, y, _, _ int, color *styles.Color, clipRect image.Rectangle) {
	cursorH := face.Metrics().LineHeight
	if cursorH < 1 {
		cursorH = face.Metrics().Height
	}
	if cursorH < 1 {
		cursorH = 10
	}
	cursorRect := image.Rect(x, y, x+1, y+cursorH)
	cursorRect = intersectRect(cursorRect, clipRect)
	if cursorRect.Dx() <= 0 || cursorRect.Dy() <= 0 {
		return
	}
	fillRect(buf, cursorRect, *color)
}

// computeGlyphAdvances returns the pixel advance width for each rune in text,
// clamped to at least 1 for zero-advance glyphs.
func computeGlyphAdvances(face font.Face, text string) []int {
	runes := []rune(text)
	adv := make([]int, len(runes))
	for i, rn := range runes {
		g := face.Glyph(rn)
		if g != nil && g.Advance > 0 {
			adv[i] = g.Advance
		} else {
			adv[i] = 1
		}
	}
	return adv
}

// sumAdvances sums glyph advances from start (inclusive) to end (exclusive).
func sumAdvances(adv []int, start, end int) int {
	if start < 0 {
		start = 0
	}
	if end > len(adv) {
		end = len(adv)
	}
	if start >= end {
		return 0
	}
	s := 0
	for i := start; i < end; i++ {
		s += adv[i]
	}
	return s
}

// normalizeSelection returns normalized (start, end) with start ≤ end.
func normalizeSelection(start, end, runeCount int) (int, int) {
	if start > end {
		start, end = end, start
	}
	if start < 0 {
		start = 0
	}
	if end > runeCount {
		end = runeCount
	}
	return start, end
}

// dimColor returns a color with reduced alpha.
func dimColor(c styles.Color, alpha uint8) styles.Color {
	_, _, _, a := c.RGBA()
	if a > alpha {
		a = alpha
	}
	r, g, b, _ := c.RGBA()
	return styles.NewColor(r, g, b, a)
}

// resolveConditionalStyle selects the active style using browser-like state
// flags. Error remains highest priority; focus-visible narrows focus.
func (r *Rasterizer) resolveConditionalStyle(base styles.ID, inp layout.InputFieldData) styles.ID {
	if inp.HasError && inp.StyleError != "" {
		return inp.StyleError
	}
	if inp.FocusVisible && inp.StyleFocusVisible != "" {
		return inp.StyleFocusVisible
	}
	if inp.HasFocus && inp.StyleFocused != "" {
		return inp.StyleFocused
	}
	if inp.Hovered && inp.StyleHover != "" {
		return inp.StyleHover
	}
	return base
}

// resolveConditionalStyleFromOp selects the active style for any draw op using
// its NodeStatus and conditional style fields.
func (r *Rasterizer) resolveConditionalStyleFromOp(op *layout.DrawOp) styles.ID {
	s := op.NodeStatus
	if s&render.StatusError != 0 && op.StyleError != "" {
		return op.StyleError
	}
	if s&render.StatusFocusVisible != 0 && op.StyleFocusVisible != "" {
		return op.StyleFocusVisible
	}
	if s&render.StatusFocused != 0 && op.StyleFocused != "" {
		return op.StyleFocused
	}
	if s&render.StatusPressed != 0 && op.StylePressed != "" {
		return op.StylePressed
	}
	if s&render.StatusHovered != 0 && op.StyleHover != "" {
		return op.StyleHover
	}
	return op.Style
}

// fgOrDefault resolves the foreground color, returning white as default.
func fgOrDefault(r *Rasterizer, sid styles.ID) *styles.Color {
	fg := r.resolveFGColor(sid)
	if fg == nil {
		dflt := styles.NewColor(255, 255, 255, 255)
		fg = &dflt
	}
	return fg
}

// getFontFace returns a cached font.Face for the given family and size.
// Returns nil if the face cannot be loaded.
func (r *Rasterizer) getFontFace(family string, size float64) font.Face {
	key := fmt.Sprintf("%s:%.1f", family, size)
	if f, ok := r.fontCache[key]; ok {
		return f
	}
	f, err := r.fontProvider.Face(family, size)
	if err != nil {
		return nil
	}
	r.fontCache[key] = f
	return f
}

// defaultFontCandidates lists common system fonts in priority order.
// The first font found on the system is used when no explicit family is set.
var defaultFontCandidates = []string{
	"arial",           // Windows, macOS, often Linux
	"dejavu sans",     // Linux staple
	"liberation sans", // Linux (Red Hat family)
	"helvetica",       // macOS
	"noto sans",       // Cross-platform (Google)
}

// resolveFont returns the font family and size to use for the given style.
// Size falls back to 12px when unset. Family falls back to the requested
// provider's available fonts: explicit style family, common system defaults,
// then the first available family.
func (r *Rasterizer) resolveFont(sid styles.ID) (family string, size float64) {
	size = 12
	if r.registry != nil && sid != "" {
		if rs, ok := r.registry.Resolve(sid); ok {
			family = strings.TrimSpace(rs.FontFamily)
			if rs.FontSize > 0 {
				size = rs.FontSize
			}
		}
	}

	avail := append([]string(nil), r.fontProvider.Available()...)
	sort.Strings(avail)
	availByLower := make(map[string]string, len(avail))
	for _, a := range avail {
		key := strings.ToLower(strings.TrimSpace(a))
		if key != "" {
			availByLower[key] = a
		}
	}

	if actual, ok := availByLower[strings.ToLower(family)]; ok {
		return actual, size
	}

	for _, candidate := range defaultFontCandidates {
		if actual, ok := availByLower[candidate]; ok {
			return actual, size
		}
	}

	if len(avail) > 0 {
		return avail[0], size
	}
	return "bitmap", size
}

func (r *Rasterizer) resolveTextPadding(sid styles.ID) (top, left float64) {
	if r.registry == nil || sid == "" {
		return 0, 0
	}
	rs, ok := r.registry.Resolve(sid)
	if !ok {
		return 0, 0
	}
	return rs.Padding[0], rs.Padding[3]
}

func textFromDrawOpData(data any) string {
	if text, ok := data.(string); ok {
		return text
	}
	if inp, ok := data.(layout.InputFieldData); ok {
		if inp.Text != "" {
			return inp.Text
		}
		return inp.Placeholder
	}
	v := reflect.ValueOf(data)
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return ""
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return ""
	}
	field := v.FieldByName("Placeholder")
	if !field.IsValid() || field.Kind() != reflect.String {
		return ""
	}
	return field.String()
}

func rasterizeGlyph(buf *adapter.PixelBuffer, g *font.Glyph, originX, originY int, color *styles.Color, clip image.Rectangle) {
	r, gComp, b, a := color.RGBA()
	for row := 0; row < g.Height; row++ {
		for col := 0; col < g.Width; col++ {
			px := originX + col
			py := originY + row
			if px < 0 || px >= buf.Width || py < 0 || py >= buf.Height {
				continue
			}
			if !clipRectContains(clip, px, py) {
				continue
			}
			// Read 8-bit alpha directly (row-major, no padding).
			pixelIdx := row*g.Width + col
			if pixelIdx >= len(g.Pixels) {
				continue
			}
			glyphAlpha := g.Pixels[pixelIdx]
			if glyphAlpha == 0 {
				continue
			}
			// Scale glyph colour alpha by glyph pixel alpha.
			scaledA := uint8(uint32(a) * uint32(glyphAlpha) / 255)
			idx := (py*buf.Width + px) * 4
			blendPixel(buf.Pixels, idx, r, gComp, b, scaledA)
		}
	}
}

// --- images ---

func (r *Rasterizer) rasterizeImage(buf *adapter.PixelBuffer, op *layout.DrawOp, cs *clipStack, providers map[string]core.PixelImageProvider) {
	source, ok := op.Data.(string)
	if !ok || source == "" {
		return
	}
	if providers == nil {
		return
	}
	prov, ok := providers[source]
	if !ok {
		return
	}

	imgW, imgH := prov.Size()
	if imgW <= 0 || imgH <= 0 {
		return
	}
	imgPixels := prov.Pixels()

	rr := rectFromDrawOp(op)
	cr := cs.current()
	rr = intersectRect(rr, cr)
	if rr.Dx() <= 0 || rr.Dy() <= 0 {
		return
	}

	// Nearest-neighbour bilinear-ish scale — for MVP simplicity use
	// point sampling (nearest neighbour).
	drawScaledImage(buf, rr, imgW, imgH, imgPixels)
}

func drawScaledImage(buf *adapter.PixelBuffer, dst image.Rectangle, srcW, srcH int, srcPixels []byte) {
	dxMin := max(0, dst.Min.X)
	dyMin := max(0, dst.Min.Y)
	dxMax := min(buf.Width, dst.Max.X)
	dyMax := min(buf.Height, dst.Max.Y)

	scaleX := float64(srcW) / float64(dst.Dx())
	scaleY := float64(srcH) / float64(dst.Dy())

	for dy := dyMin; dy < dyMax; dy++ {
		sy := int(float64(dy-dst.Min.Y) * scaleY)
		sy = clamp(sy, 0, srcH-1)
		for dx := dxMin; dx < dxMax; dx++ {
			sx := int(float64(dx-dst.Min.X) * scaleX)
			sx = clamp(sx, 0, srcW-1)

			srcIdx := (sy*srcW + sx) * 4
			if srcIdx+3 >= len(srcPixels) {
				continue
			}
			dstIdx := (dy*buf.Width + dx) * 4
			buf.Pixels[dstIdx+0] = srcPixels[srcIdx+0]
			buf.Pixels[dstIdx+1] = srcPixels[srcIdx+1]
			buf.Pixels[dstIdx+2] = srcPixels[srcIdx+2]
			buf.Pixels[dstIdx+3] = srcPixels[srcIdx+3]
		}
	}
}

// --- helpers ---

func visibleColor(c styles.Color) bool {
	_, _, _, a := c.RGBA()
	return a > 0
}

func fillRoundedRect(buf *adapter.PixelBuffer, rr image.Rectangle, radius float64, clip image.Rectangle, c styles.Color) {
	if radius <= 0 {
		fillRect(buf, intersectRect(rr, clip), c)
		return
	}
	full := rr
	clipped := intersectRect(rr, clip)
	if clipped.Dx() <= 0 || clipped.Dy() <= 0 {
		return
	}
	r, g, b, a := c.RGBA()
	for y := clipped.Min.Y; y < clipped.Max.Y; y++ {
		for x := clipped.Min.X; x < clipped.Max.X; x++ {
			if !insideRoundedRect(x, y, full, radius) {
				continue
			}
			idx := (y*buf.Width + x) * 4
			blendPixel(buf.Pixels, idx, r, g, b, a)
		}
	}
}

func fillVerticalGradientRounded(buf *adapter.PixelBuffer, full, clipped image.Rectangle, radius float64, gradient styles.Gradient) {
	if clipped.Dx() <= 0 || clipped.Dy() <= 0 {
		return
	}
	if radius <= 0 {
		for y := clipped.Min.Y; y < clipped.Max.Y; y++ {
			fillRect(buf, image.Rect(clipped.Min.X, y, clipped.Max.X, y+1), gradientColorAt(full, y, gradient))
		}
		return
	}
	for y := clipped.Min.Y; y < clipped.Max.Y; y++ {
		c := gradientColorAt(full, y, gradient)
		r, g, b, a := c.RGBA()
		for x := clipped.Min.X; x < clipped.Max.X; x++ {
			if !insideRoundedRect(x, y, full, radius) {
				continue
			}
			idx := (y*buf.Width + x) * 4
			blendPixel(buf.Pixels, idx, r, g, b, a)
		}
	}
}

func gradientColorAt(rr image.Rectangle, y int, gradient styles.Gradient) styles.Color {
	denom := rr.Dy() - 1
	if denom <= 0 {
		return gradient.From
	}
	t := float64(y-rr.Min.Y) / float64(denom)
	fr, fg, fb, fa := gradient.From.RGBA()
	tr, tg, tb, ta := gradient.To.RGBA()
	return styles.NewColor(lerpU8(fr, tr, t), lerpU8(fg, tg, t), lerpU8(fb, tb, t), lerpU8(fa, ta, t))
}

func lerpU8(a, b uint8, t float64) uint8 {
	return uint8(math.Round(float64(a) + (float64(b)-float64(a))*t))
}

func drawRoundedBorder(buf *adapter.PixelBuffer, rr image.Rectangle, radius float64, border styles.Border, clip image.Rectangle) {
	if border.Width <= 0 || !visibleColor(border.Color) {
		return
	}
	outer := intersectRect(rr, clip)
	if outer.Dx() <= 0 || outer.Dy() <= 0 {
		return
	}
	w := int(math.Ceil(border.Width))
	if w < 1 {
		w = 1
	}
	inner := image.Rect(rr.Min.X+w, rr.Min.Y+w, rr.Max.X-w, rr.Max.Y-w)
	r, g, b, a := border.Color.RGBA()
	innerRadius := maxFloat(0, radius-float64(w))
	for y := outer.Min.Y; y < outer.Max.Y; y++ {
		for x := outer.Min.X; x < outer.Max.X; x++ {
			if !insideRoundedRect(x, y, rr, radius) {
				continue
			}
			if inner.Dx() > 0 && inner.Dy() > 0 && insideRoundedRect(x, y, inner, innerRadius) {
				continue
			}
			idx := (y*buf.Width + x) * 4
			blendPixel(buf.Pixels, idx, r, g, b, a)
		}
	}
}

func drawRoundedBorderSegment(buf *adapter.PixelBuffer, strip, outer image.Rectangle, radius, width float64, c styles.Color, clip image.Rectangle) {
	if width <= 0 || outer.Dx() <= 0 || outer.Dy() <= 0 {
		return
	}
	segment := intersectRect(strip, clip)
	segment = intersectRect(segment, outer)
	if segment.Dx() <= 0 || segment.Dy() <= 0 {
		return
	}
	w := int(math.Ceil(width))
	if w < 1 {
		w = 1
	}
	inner := image.Rect(outer.Min.X+w, outer.Min.Y+w, outer.Max.X-w, outer.Max.Y-w)
	innerRadius := maxFloat(0, radius-float64(w))
	r, g, b, a := c.RGBA()
	for y := segment.Min.Y; y < segment.Max.Y; y++ {
		for x := segment.Min.X; x < segment.Max.X; x++ {
			if !insideRoundedRect(x, y, outer, radius) {
				continue
			}
			if inner.Dx() > 0 && inner.Dy() > 0 && insideRoundedRect(x, y, inner, innerRadius) {
				continue
			}
			idx := (y*buf.Width + x) * 4
			blendPixel(buf.Pixels, idx, r, g, b, a)
		}
	}
}

func drawRoundedShadow(buf *adapter.PixelBuffer, rr image.Rectangle, radius float64, shadow styles.Shadow, clip image.Rectangle) {
	_, _, _, a := shadow.Color.RGBA()
	if a == 0 {
		return
	}
	blur := int(math.Round(shadow.Blur))
	steps := max(1, blur/2+1)
	xOff := int(math.Round(shadow.OffsetX))
	yOff := int(math.Round(shadow.OffsetY))
	for i := steps; i >= 1; i-- {
		expand := i - 1
		alphaScale := float64(i) / float64(steps*steps)
		shadowColor := scaleAlpha(shadow.Color, alphaScale)
		shadowRect := image.Rect(rr.Min.X+xOff-expand, rr.Min.Y+yOff-expand, rr.Max.X+xOff+expand, rr.Max.Y+yOff+expand)
		fillRoundedRect(buf, shadowRect, radius+float64(expand), clip, shadowColor)
	}
}

func scaleAlpha(c styles.Color, scale float64) styles.Color {
	r, g, b, a := c.RGBA()
	return styles.NewColor(r, g, b, uint8(math.Round(float64(a)*scale)))
}

func insideRoundedRect(x, y int, rr image.Rectangle, radius float64) bool {
	if x < rr.Min.X || x >= rr.Max.X || y < rr.Min.Y || y >= rr.Max.Y {
		return false
	}
	if radius <= 0 {
		return true
	}
	r := minFloat(radius, float64(min(rr.Dx(), rr.Dy()))/2)
	if r <= 0 {
		return true
	}
	px := float64(x) + 0.5
	py := float64(y) + 0.5
	left := float64(rr.Min.X) + r
	right := float64(rr.Max.X) - r
	top := float64(rr.Min.Y) + r
	bottom := float64(rr.Max.Y) - r
	cx := px
	if px < left {
		cx = left
	} else if px > right {
		cx = right
	}
	cy := py
	if py < top {
		cy = top
	} else if py > bottom {
		cy = bottom
	}
	dx := px - cx
	dy := py - cy
	return dx*dx+dy*dy <= r*r
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// fillRect fills rr with the given color, clipped by buf bounds.
func fillRect(buf *adapter.PixelBuffer, rr image.Rectangle, c styles.Color) {
	r, g, b, a := c.RGBA()
	if a == 255 {
		// Fully opaque — direct fill (fast path).
		x0 := max(0, rr.Min.X)
		y0 := max(0, rr.Min.Y)
		x1 := min(buf.Width, rr.Max.X)
		y1 := min(buf.Height, rr.Max.Y)
		rowStride := buf.Width * 4
		for y := y0; y < y1; y++ {
			base := y*rowStride + x0*4
			for x := x0; x < x1; x++ {
				idx := base + (x-x0)*4
				buf.Pixels[idx+0] = r
				buf.Pixels[idx+1] = g
				buf.Pixels[idx+2] = b
				buf.Pixels[idx+3] = 255
			}
		}
		return
	}
	if a == 0 {
		return
	}
	// Alpha blending path for semi-transparent fills.
	x0 := max(0, rr.Min.X)
	y0 := max(0, rr.Min.Y)
	x1 := min(buf.Width, rr.Max.X)
	y1 := min(buf.Height, rr.Max.Y)
	rowStride := buf.Width * 4
	sa := uint32(a)
	for y := y0; y < y1; y++ {
		base := y*rowStride + x0*4
		for x := x0; x < x1; x++ {
			idx := base + (x-x0)*4
			da := uint32(buf.Pixels[idx+3])
			oa := sa + da*(255-sa)/255
			if oa == 0 {
				continue
			}
			buf.Pixels[idx+0] = uint8((uint32(r)*sa + uint32(buf.Pixels[idx+0])*da*(255-sa)/255) / oa)
			buf.Pixels[idx+1] = uint8((uint32(g)*sa + uint32(buf.Pixels[idx+1])*da*(255-sa)/255) / oa)
			buf.Pixels[idx+2] = uint8((uint32(b)*sa + uint32(buf.Pixels[idx+2])*da*(255-sa)/255) / oa)
			buf.Pixels[idx+3] = uint8(oa)
		}
	}
}

func blendPixel(pixels []byte, idx int, r, g, b, a uint8) {
	sa := uint32(a)
	da := uint32(pixels[idx+3])
	oa := sa + da*(255-sa)/255
	if oa == 0 {
		return
	}
	pixels[idx+0] = uint8((uint32(r)*sa + uint32(pixels[idx+0])*da*(255-sa)/255) / oa)
	pixels[idx+1] = uint8((uint32(g)*sa + uint32(pixels[idx+1])*da*(255-sa)/255) / oa)
	pixels[idx+2] = uint8((uint32(b)*sa + uint32(pixels[idx+2])*da*(255-sa)/255) / oa)
	pixels[idx+3] = uint8(oa)
}

// rectFromDrawOp converts a layout.DrawOp rect (flex.Rect with X,Y,Width,Height)
// into an image.Rectangle for clipping math.
func rectFromDrawOp(op *layout.DrawOp) image.Rectangle {
	return rectFromFlexRect(op.Rect)
}

func rectFromFlexRect(r flex.Rect) image.Rectangle {
	x := int(math.Round(r.X))
	y := int(math.Round(r.Y))
	w := int(math.Round(r.Width))
	h := int(math.Round(r.Height))
	return image.Rect(x, y, x+w, y+h)
}

func roundedBorderDesc(bd layout.BorderDesc) bool {
	return bd.Outer.Width > 0 && bd.Outer.Height > 0
}

func borderDescWidth(bd layout.BorderDesc) float64 {
	w := maxFloat(bd.Top, bd.Right)
	w = maxFloat(w, bd.Bottom)
	w = maxFloat(w, bd.Left)
	return w
}

// intersectRect returns the intersection of a and b.
func intersectRect(a, b image.Rectangle) image.Rectangle {
	return a.Intersect(b)
}

func clipRectContains(r image.Rectangle, x, y int) bool {
	return x >= r.Min.X && x < r.Max.X && y >= r.Min.Y && y < r.Max.Y
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// --- clip stack ---

type clipStack struct {
	stack []image.Rectangle
	// defaultClip is the full-buffer rectangle used when stack is empty.
	defaultClip image.Rectangle
}

func newClipStack(bufW, bufH int) *clipStack {
	return &clipStack{
		stack:       nil,
		defaultClip: image.Rect(0, 0, bufW, bufH),
	}
}

func (cs *clipStack) push(r image.Rectangle) {
	cr := cs.current()
	r = cr.Intersect(r)
	cs.stack = append(cs.stack, r)
}

func (cs *clipStack) pop() {
	if len(cs.stack) > 0 {
		cs.stack = cs.stack[:len(cs.stack)-1]
	}
}

func (cs *clipStack) current() image.Rectangle {
	if len(cs.stack) == 0 {
		return cs.defaultClip
	}
	return cs.stack[len(cs.stack)-1]
}
