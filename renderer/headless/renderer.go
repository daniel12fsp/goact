package headless

import (
	"fmt"
	"image"
	"math"
	"reflect"
	"sort"
	"strings"
	"sync"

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

	// shadowCache caches rasterized shadow pixel buffers. Shadows with
	// identical dimensions, radius, blur, offsets, and colour are reused
	// across frames to avoid re-rendering the multi-pass blur.
	shadowMu    sync.Mutex
	shadowCache map[string]*cachedShadow

	// gradientTextureCache caches precomputed gradient textures as RGBA pixel
	// strips. A texture is a 1D array of pixels along the gradient direction.
	// This replaces per-pixel gradient colour computation with a simple byte
	// lookup. Opaque textures skip blendPixel entirely (direct write).
	gradientTextureCache map[string]*gradientTexture

	// target is an optional pre-allocated buffer reused by Snapshot.
	// When nil, Snapshot allocates a new buffer each call.
	target *adapter.PixelBuffer
}

// NewRasterizer creates a Rasterizer that resolves styles via registry and
// loads glyphs via fontProvider. Both may be nil (styles default to zero,
// text ops render nothing). Cursor blink starts visible.
func NewRasterizer(registry *styles.Registry, fontProvider font.Provider) *Rasterizer {
	return &Rasterizer{
		registry:             registry,
		fontProvider:         fontProvider,
		cursorBlinkVisible:   true,
		fontCache:            make(map[string]font.Face),
		shadowCache:          make(map[string]*cachedShadow),
		gradientTextureCache: make(map[string]*gradientTexture),
	}
}

// SetCursorBlinkVisible sets whether the cursor blink is in the visible
// phase. The renderer draws a cursor for focused input fields only when
// this is true.
func (r *Rasterizer) SetCursorBlinkVisible(v bool) {
	r.cursorBlinkVisible = v
}

// Rasterize renders ops into buf in order. DrawOpImage ops must carry
// layout.ImageData in their Data field with pre-loaded pixel data.
//
// The clip stack is local to this call — subsequent calls start with an
// empty clip stack (i.e. no clipping).
func (r *Rasterizer) Rasterize(buf *adapter.PixelBuffer, ops []layout.DrawOp) {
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
			r.rasterizeImage(buf, &op, clipStack)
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
		r.drawRoundedShadow(buf, rr, rs.Radius, rs.Shadow, cr)
	}

	fillRR := intersectRect(rr, cr)
	if fillRR.Dx() > 0 && fillRR.Dy() > 0 {
		if rs.Gradient.Enabled {
			r.fillLinearGradientRounded(buf, rr, fillRR, rs.Radius, rs.Gradient)
		} else if visibleColor(rs.Background) {
			fillRoundedRect(buf, rr, rs.Radius, cr, rs.Background)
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

// SetTarget sets a pre-allocated PixelBuffer that Snapshot reuses across
// frames. When nil (default), Snapshot allocates a new buffer each call.
// The buffer is resized if dimensions change.
func (r *Rasterizer) SetTarget(buf *adapter.PixelBuffer) {
	r.target = buf
}

// Snapshot renders ops into a PixelBuffer. When a target buffer is set via
// SetTarget, it is reused (resized if needed). Otherwise a new buffer is
// allocated.
func (r *Rasterizer) Snapshot(width, height int, ops []layout.DrawOp) *adapter.PixelBuffer {
	var buf *adapter.PixelBuffer
	switch {
	case r.target != nil && r.target.Width == width && r.target.Height == height:
		// Reuse: clear to transparent.
		for i := range r.target.Pixels {
			r.target.Pixels[i] = 0
		}
		buf = r.target
	case r.target != nil:
		// Dimensions changed, resize in place.
		r.target.Width = width
		r.target.Height = height
		r.target.Pixels = make([]byte, width*height*4)
		buf = r.target
	default:
		buf = adapter.NewPixelBuffer(width, height)
	}
	r.Rasterize(buf, ops)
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

	_, padRight, _, padLeft := r.resolveTextPadding(op.Style)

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

	// Vertical centering: center text/caret within the available rect.
	originY := rectY
	if rectH > lineHeight {
		originY = rectY + (rectH-lineHeight)/2
	}
	baseline := originY + face.Metrics().Ascent

	// Input-local clip: pixels must not appear outside input content rect.
	contentRect := image.Rect(originX, originY, originX+rectW-int(padLeft)-int(padRight), originY+lineHeight)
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

	// Wrapped text is opt-in through style. Default plain text remains a single
	// line except for explicit newlines, preserving existing behavior.
	if !isInput && r.textWrapEnabled(resolvedStyle) {
		lines := wrapTextLines(face, text, rectW-int(padLeft)-int(padRight))
		r.rasterizeTextLines(buf, cs, face, lines, fg, rectX, rectY, rectW, rectH, lineHeight, int(padLeft), int(padRight))
		return
	}

	// Multi-line text (non-input only): stack lines separated by '\n',
	// vertically centering the whole block. The input-field path never
	// contains newlines and keeps its single-line behavior unchanged.
	if !isInput && strings.Contains(text, "\n") {
		r.rasterizeMultilineText(buf, cs, face, text, fg, rectX, rectY, rectW, rectH, lineHeight, int(padLeft), int(padRight))
		return
	}

	glyphAdvances := computeGlyphAdvances(face, text)
	totalTextW := sumAdvances(glyphAdvances, 0, len(glyphAdvances))

	viewportW := rectW - int(padLeft) - int(padRight)
	if viewportW < 1 {
		viewportW = 1
	}
	scrollX, drawOriginX := r.computeTextScroll(inp, isInput, viewportW, originX, glyphAdvances, totalTextW)

	r.renderTextContent(buf, cs, inp, isInput, face, text, isPlaceholder,
		fg, glyphAdvances, totalTextW, viewportW, drawOriginX, originY, baseline, lineHeight, scrollX)
}

func (r *Rasterizer) textWrapEnabled(sid styles.ID) bool {
	rs, ok := r.resolveStyle(sid)
	return ok && rs.TextWrap == styles.TextWrapWrap
}

func (r *Rasterizer) computeTextScroll(inp layout.InputFieldData, isInput bool, viewportW, originX int, glyphAdvances []int, totalTextW int) (scrollX, drawOriginX int) {
	if isInput {
		scrollX = core.ClampInputScrollOffset(inp.ScrollOffset, viewportW, glyphAdvances)
		if totalTextW > viewportW {
			scrollX = core.EnsureInputCursorVisible(inp.CursorPos, viewportW, scrollX, glyphAdvances)
		}
	}
	drawOriginX = originX - scrollX
	if totalTextW <= viewportW {
		switch inp.Alignment {
		case int(core.InputAlignEnd):
			drawOriginX = originX + viewportW - totalTextW
		case int(core.InputAlignCenter):
			drawOriginX = originX + (viewportW-totalTextW)/2
		}
	}
	return
}

// rasterizeMultilineText draws each '\n'-separated line of a non-input text
// op, advancing the baseline by lineHeight per line and vertically centering
// the whole block within the op rect. Each line is left-aligned, matching the
// single-line non-input path.
func (r *Rasterizer) rasterizeMultilineText(buf *adapter.PixelBuffer, cs *clipStack, face font.Face, text string, fg *styles.Color, rectX, rectY, rectW, rectH, lineHeight, padLeft, padRight int) {
	lines := strings.Split(text, "\n")
	r.rasterizeTextLines(buf, cs, face, lines, fg, rectX, rectY, rectW, rectH, lineHeight, padLeft, padRight)
}

func (r *Rasterizer) rasterizeTextLines(buf *adapter.PixelBuffer, cs *clipStack, face font.Face, lines []string, fg *styles.Color, rectX, rectY, rectW, rectH, lineHeight, padLeft, padRight int) {
	blockH := len(lines) * lineHeight
	startY := rectY
	if rectH > blockH {
		startY = rectY + (rectH-blockH)/2
	}
	originX := rectX + padLeft
	viewportW := rectW - padLeft - padRight
	if viewportW < 1 {
		viewportW = 1
	}
	ascent := face.Metrics().Ascent
	for i, line := range lines {
		advances := computeGlyphAdvances(face, line)
		lineW := sumAdvances(advances, 0, len(advances))
		lineY := startY + i*lineHeight
		baseline := lineY + ascent
		r.renderTextContent(buf, cs, layout.InputFieldData{}, false, face, line, false,
			fg, advances, lineW, viewportW, originX, lineY, baseline, lineHeight, 0)
	}
}

func wrapTextLines(face font.Face, text string, maxWidth int) []string {
	if maxWidth < 1 {
		maxWidth = 1
	}
	paragraphs := strings.Split(text, "\n")
	lines := make([]string, 0, len(paragraphs))
	for _, paragraph := range paragraphs {
		lines = append(lines, wrapParagraph(face, paragraph, maxWidth)...)
	}
	if len(lines) == 0 {
		return []string{""}
	}
	return lines
}

func wrapParagraph(face font.Face, paragraph string, maxWidth int) []string {
	words := strings.Fields(paragraph)
	if len(words) == 0 {
		return []string{""}
	}
	lines := make([]string, 0, len(words))
	current := ""
	for _, word := range words {
		parts := splitLongWord(face, word, maxWidth)
		for _, part := range parts {
			if current == "" {
				current = part
				continue
			}
			candidate := current + " " + part
			if textPixelWidth(face, candidate) <= maxWidth {
				current = candidate
				continue
			}
			lines = append(lines, current)
			current = part
		}
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}

func splitLongWord(face font.Face, word string, maxWidth int) []string {
	if textPixelWidth(face, word) <= maxWidth {
		return []string{word}
	}
	runes := []rune(word)
	parts := make([]string, 0, len(runes))
	start := 0
	for start < len(runes) {
		end := start + 1
		lastFit := end
		for end <= len(runes) {
			candidate := string(runes[start:end])
			if textPixelWidth(face, candidate) > maxWidth {
				break
			}
			lastFit = end
			end++
		}
		if lastFit == start {
			lastFit = start + 1
		}
		parts = append(parts, string(runes[start:lastFit]))
		start = lastFit
	}
	return parts
}

func textPixelWidth(face font.Face, text string) int {
	advances := computeGlyphAdvances(face, text)
	return sumAdvances(advances, 0, len(advances))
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
		dimmed := dimColor(*fg, 150)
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

func (r *Rasterizer) resolveTextPadding(sid styles.ID) (top, right, bottom, left float64) {
	if r.registry == nil || sid == "" {
		return 0, 0, 0, 0
	}
	rs, ok := r.registry.Resolve(sid)
	if !ok {
		return 0, 0, 0, 0
	}
	return rs.Padding[0], rs.Padding[1], rs.Padding[2], rs.Padding[3]
}

func textFromDrawOpData(data interface{}) string {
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

func (r *Rasterizer) rasterizeImage(buf *adapter.PixelBuffer, op *layout.DrawOp, cs *clipStack) {
	imgData, ok := op.Data.(layout.ImageData)
	if !ok || len(imgData.Pixels) == 0 {
		return
	}
	if imgData.Width <= 0 || imgData.Height <= 0 {
		return
	}

	rr := rectFromDrawOp(op)
	cr := cs.current()
	rr = intersectRect(rr, cr)
	if rr.Dx() <= 0 || rr.Dy() <= 0 {
		return
	}

	drawScaledImage(buf, rr, imgData.Width, imgData.Height, imgData.Pixels)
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
			blendPixel(buf.Pixels, dstIdx, srcPixels[srcIdx+0], srcPixels[srcIdx+1], srcPixels[srcIdx+2], srcPixels[srcIdx+3])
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
	clipped := intersectRect(rr, clip)
	if clipped.Dx() <= 0 || clipped.Dy() <= 0 {
		return
	}
	r, g, b, a := c.RGBA()
	geom := roundedRectGeometry(rr, radius)
	for y := clipped.Min.Y; y < clipped.Max.Y; y++ {
		for x := clipped.Min.X; x < clipped.Max.X; x++ {
			coverage := roundedRectCoverage(x, y, geom)
			if coverage <= 0 {
				continue
			}
			idx := (y*buf.Width + x) * 4
			blendPixel(buf.Pixels, idx, r, g, b, scaleAlphaByte(a, coverage))
		}
	}
}

// gradientTexture is a precomputed 1D strip of RGBA pixels along the gradient
// direction. It replaces per-pixel ramp lookup and colour interpolation with a
// byte-array lookup. When opaque is true, all pixels have alpha=255 and
// blendPixel can be skipped entirely (direct write).
type gradientTexture struct {
	pixels []byte // RGBA, len = length*4
	length int    // pixel count along the gradient direction
	opaque bool   // true when every stop colour has alpha=255
}

// gradientTextureKey builds a cache key that distinguishes gradient spec,
// direction, and size along that direction (w for horizontal, h for vertical).
func gradientTextureKey(gradient styles.Gradient, w, h int) string {
	fr, fg, fb, fa := gradient.From.RGBA()
	tr, tg, tb, ta := gradient.To.RGBA()
	var b strings.Builder
	b.Grow(128)
	fmt.Fprintf(&b, "gt_%02x%02x%02x%02x_%02x%02x%02x%02x_%d", fr, fg, fb, fa, tr, tg, tb, ta, gradient.Direction)
	for _, stop := range gradient.Stops {
		sr, sg, sb, sa := stop.Color.RGBA()
		fmt.Fprintf(&b, "_%d_%02x%02x%02x%02x", int(stop.Offset*1000), sr, sg, sb, sa)
	}
	fmt.Fprintf(&b, "_%dx%d", w, h)
	return b.String()
}

// getGradientTexture returns a cached or newly built gradient texture for the
// given gradient and bounding rectangle dimensions.
func (r *Rasterizer) getGradientTexture(gradient styles.Gradient, w, h int) *gradientTexture {
	key := gradientTextureKey(gradient, w, h)
	if gt, ok := r.gradientTextureCache[key]; ok {
		return gt
	}

	var length int
	switch gradient.Direction {
	case styles.GradientDown, styles.GradientUp:
		length = h
	default:
		length = w
	}
	if length <= 0 {
		length = 1
	}

	pixels := make([]byte, length*4)
	allOpaque := true
	for i := 0; i < length; i++ {
		t := float64(i) / float64(length-1)
		if length == 1 {
			t = 0
		}
		c := gradientColorAt(gradient, t)
		rv, gv, bv, av := c.RGBA()
		if av != 255 {
			allOpaque = false
		}
		off := i * 4
		pixels[off+0] = rv
		pixels[off+1] = gv
		pixels[off+2] = bv
		pixels[off+3] = av
	}

	gt := &gradientTexture{pixels: pixels, length: length, opaque: allOpaque}
	r.gradientTextureCache[key] = gt
	return gt
}

// gradientColorAt returns the interpolated colour at position t [0,1].
func gradientColorAt(gradient styles.Gradient, t float64) styles.Color {
	stops := gradient.Stops
	if len(stops) == 0 {
		return lerpColor(gradient.From, gradient.To, t)
	}
	if t <= stops[0].Offset {
		return stops[0].Color
	}
	for i := 1; i < len(stops); i++ {
		prev := stops[i-1]
		next := stops[i]
		if t <= next.Offset {
			span := next.Offset - prev.Offset
			if span <= 0 {
				return next.Color
			}
			return lerpColor(prev.Color, next.Color, (t-prev.Offset)/span)
		}
	}
	return stops[len(stops)-1].Color
}

// lerpColor linearly interpolates between two colours.
func lerpColor(from, to styles.Color, t float64) styles.Color {
	fr, fg, fb, fa := from.RGBA()
	tr, tg, tb, ta := to.RGBA()
	return styles.NewColor(lerpU8(fr, tr, t), lerpU8(fg, tg, t), lerpU8(fb, tb, t), lerpU8(fa, ta, t))
}

func (r *Rasterizer) fillLinearGradientRounded(buf *adapter.PixelBuffer, full, clipped image.Rectangle, radius float64, gradient styles.Gradient) {
	if clipped.Dx() <= 0 || clipped.Dy() <= 0 {
		return
	}
	tex := r.getGradientTexture(gradient, full.Dx(), full.Dy())

	if radius <= 0 {
		r.fillLinearGradientNoRadius(buf, full, clipped, gradient, tex)
		return
	}
	r.fillLinearGradientRadius(buf, full, clipped, radius, gradient, tex)
}

// fillLinearGradientNoRadius fills a non-rounded rectangle with a gradient.
func (r *Rasterizer) fillLinearGradientNoRadius(buf *adapter.PixelBuffer, full, clipped image.Rectangle, gradient styles.Gradient, tex *gradientTexture) {
	if tex.opaque {
		r.fillLinearGradientOpaque(buf, full, clipped, gradient, tex)
		return
	}
	direction := gradient.Direction
	for y := clipped.Min.Y; y < clipped.Max.Y; y++ {
		for x := clipped.Min.X; x < clipped.Max.X; x++ {
			ti := gradientTexIndex(direction, full, x, y, tex.length)
			off := ti * 4
			idx := (y*buf.Width + x) * 4
			blendPixel(buf.Pixels, idx, tex.pixels[off+0], tex.pixels[off+1], tex.pixels[off+2], tex.pixels[off+3])
		}
	}
}

// fillLinearGradientOpaque fills a non-rounded rectangle with an opaque
// gradient, writing pixels directly without alpha blending.
func (r *Rasterizer) fillLinearGradientOpaque(buf *adapter.PixelBuffer, full, clipped image.Rectangle, gradient styles.Gradient, tex *gradientTexture) {
	direction := gradient.Direction
	rowStride := buf.Width * 4
	for y := clipped.Min.Y; y < clipped.Max.Y; y++ {
		rowBase := y * rowStride
		for x := clipped.Min.X; x < clipped.Max.X; x++ {
			ti := gradientTexIndex(direction, full, x, y, tex.length)
			off := ti * 4
			idx := rowBase + x*4
			buf.Pixels[idx+0] = tex.pixels[off+0]
			buf.Pixels[idx+1] = tex.pixels[off+1]
			buf.Pixels[idx+2] = tex.pixels[off+2]
			buf.Pixels[idx+3] = 255
		}
	}
}

// fillLinearGradientRadius fills a rounded rectangle with a gradient,
// using per-pixel coverage for anti-aliased edges.
func (r *Rasterizer) fillLinearGradientRadius(buf *adapter.PixelBuffer, full, clipped image.Rectangle, radius float64, gradient styles.Gradient, tex *gradientTexture) {
	geom := roundedRectGeometry(full, radius)
	direction := gradient.Direction
	for y := clipped.Min.Y; y < clipped.Max.Y; y++ {
		for x := clipped.Min.X; x < clipped.Max.X; x++ {
			coverage := roundedRectCoverage(x, y, geom)
			if coverage <= 0 {
				continue
			}
			ti := gradientTexIndex(direction, full, x, y, tex.length)
			off := ti * 4
			a := tex.pixels[off+3]
			idx := (y*buf.Width + x) * 4
			if tex.opaque && coverage >= 1 {
				// Opaque source + full coverage = direct write.
				buf.Pixels[idx+0] = tex.pixels[off+0]
				buf.Pixels[idx+1] = tex.pixels[off+1]
				buf.Pixels[idx+2] = tex.pixels[off+2]
				buf.Pixels[idx+3] = 255
			} else {
				blendPixel(buf.Pixels, idx, tex.pixels[off+0], tex.pixels[off+1], tex.pixels[off+2], scaleAlphaByte(a, coverage))
			}
		}
	}
}

// gradientTexIndex returns the texture pixel index for a given (x,y) position.
func gradientTexIndex(direction styles.GradientDirection, full image.Rectangle, x, y, texLen int) int {
	var pos int
	switch direction {
	case styles.GradientRight:
		pos = x - full.Min.X
	case styles.GradientUp:
		pos = full.Max.Y - 1 - y
	case styles.GradientLeft:
		pos = full.Max.X - 1 - x
	default: // GradientDown
		pos = y - full.Min.Y
	}
	if pos <= 0 {
		return 0
	}
	if pos >= texLen-1 {
		return texLen - 1
	}
	return pos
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
	r, g, b, a := border.Color.RGBA()
	outerGeom := roundedRectGeometry(rr, radius)
	innerGeom := insetRoundedRectGeometry(outerGeom, border.Width)
	for y := outer.Min.Y; y < outer.Max.Y; y++ {
		for x := outer.Min.X; x < outer.Max.X; x++ {
			coverage := roundedBorderCoverage(x, y, outerGeom, innerGeom)
			if coverage <= 0 {
				continue
			}
			idx := (y*buf.Width + x) * 4
			blendPixel(buf.Pixels, idx, r, g, b, scaleAlphaByte(a, coverage))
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
	outerGeom := roundedRectGeometry(outer, radius)
	innerGeom := insetRoundedRectGeometry(outerGeom, width)
	r, g, b, a := c.RGBA()
	for y := segment.Min.Y; y < segment.Max.Y; y++ {
		for x := segment.Min.X; x < segment.Max.X; x++ {
			coverage := roundedBorderCoverage(x, y, outerGeom, innerGeom)
			if coverage <= 0 {
				continue
			}
			idx := (y*buf.Width + x) * 4
			blendPixel(buf.Pixels, idx, r, g, b, scaleAlphaByte(a, coverage))
		}
	}
}

// cachedShadow stores a pre-rendered shadow pixel buffer for reuse across frames.
type cachedShadow struct {
	pixels []byte
	w, h   int
}

// shadowCacheKey builds a deterministic cache key from all shadow inputs.
func shadowCacheKey(w, h int, radius, blur, ox, oy float64, c styles.Color) string {
	r, g, b, a := c.RGBA()
	packed := uint32(r)<<24 | uint32(g)<<16 | uint32(b)<<8 | uint32(a)
	return fmt.Sprintf("%dx%d_r%.1f_b%.1f_o%.1f:%.1f_%08x", w, h, radius, blur, ox, oy, packed)
}

func (r *Rasterizer) drawRoundedShadow(buf *adapter.PixelBuffer, rr image.Rectangle, radius float64, shadow styles.Shadow, clip image.Rectangle) {
	_, _, _, a := shadow.Color.RGBA()
	if a == 0 {
		return
	}

	blur := int(math.Round(shadow.Blur))
	if blur <= 0 && shadow.OffsetX == 0 && shadow.OffsetY == 0 {
		fillRoundedRect(buf, rr, radius, clip, shadow.Color)
		return
	}

	steps := max(1, blur/2+1)
	xOff := int(math.Round(shadow.OffsetX))
	yOff := int(math.Round(shadow.OffsetY))

	// Shadow extends beyond rr by blur on all sides.
	pad := steps - 1
	sw := rr.Dx() + 2*pad
	sh := rr.Dy() + 2*pad
	if sw <= 0 || sh <= 0 {
		return
	}

	key := shadowCacheKey(rr.Dx(), rr.Dy(), radius, shadow.Blur, shadow.OffsetX, shadow.OffsetY, shadow.Color)
	r.shadowMu.Lock()
	cached, ok := r.shadowCache[key]
	r.shadowMu.Unlock()

	if !ok {
		// Render full multi-step shadow into a temporary buffer.
		tmpRR := image.Rect(pad, pad, pad+rr.Dx(), pad+rr.Dy())
		tmpClip := image.Rect(0, 0, sw, sh)
		tmp := getShadowBuf(sw * sh * 4)
		tmp.Width = sw
		tmp.Height = sh
		for p := range tmp.Pixels {
			tmp.Pixels[p] = 0
		}

		for i := steps; i >= 1; i-- {
			expand := i - 1
			alphaScale := float64(i) / float64(steps*steps)
			shadowColor := scaleAlpha(shadow.Color, alphaScale)
			shadowRect := image.Rect(
				tmpRR.Min.X+xOff-expand,
				tmpRR.Min.Y+yOff-expand,
				tmpRR.Max.X+xOff+expand,
				tmpRR.Max.Y+yOff+expand,
			)
			fillRoundedRect(tmp, shadowRect, radius+float64(expand), tmpClip, shadowColor)
		}

		// Copy pixels out of the pooled buffer into a dedicated slice.
		pix := make([]byte, sw*sh*4)
		copy(pix, tmp.Pixels)
		cached = &cachedShadow{pixels: pix, w: sw, h: sh}

		r.shadowMu.Lock()
		r.shadowCache[key] = cached
		r.shadowMu.Unlock()
	}

	// Blend cached shadow onto output buffer.
	blendShadowBuf(buf, cached.pixels, cached.w, cached.h, rr.Min.X-pad, rr.Min.Y-pad, clip)
}

// shadowBufPool is a pooled temporary buffer for shadow rendering.
var shadowBufPool = &adapter.PixelBuffer{Pixels: make([]byte, 0, 4<<20)} // 4 MiB initial

func getShadowBuf(size int) *adapter.PixelBuffer {
	if cap(shadowBufPool.Pixels) < size {
		shadowBufPool.Pixels = make([]byte, size)
	}
	shadowBufPool.Pixels = shadowBufPool.Pixels[:size]
	return shadowBufPool
}

// blendShadowBuf blends srcPixels onto dst at position (dx, dy), respecting clip.
func blendShadowBuf(dst *adapter.PixelBuffer, srcPixels []byte, srcW, srcH, dx, dy int, clip image.Rectangle) {
	for sy := 0; sy < srcH; sy++ {
		for sx := 0; sx < srcW; sx++ {
			px := dx + sx
			py := dy + sy
			if px < clip.Min.X || px >= clip.Max.X || py < clip.Min.Y || py >= clip.Max.Y {
				continue
			}
			if px < 0 || px >= dst.Width || py < 0 || py >= dst.Height {
				continue
			}
			si := (sy*srcW + sx) * 4
			sa := srcPixels[si+3]
			if sa == 0 {
				continue
			}
			di := (py*dst.Width + px) * 4
			blendPixel(dst.Pixels, di, srcPixels[si], srcPixels[si+1], srcPixels[si+2], sa)
		}
	}
}

func scaleAlpha(c styles.Color, scale float64) styles.Color {
	r, g, b, a := c.RGBA()
	return styles.NewColor(r, g, b, uint8(math.Round(float64(a)*scale)))
}

const roundedRectAASamples = 3

type roundedRectGeom struct {
	x0, y0 float64
	x1, y1 float64
	radius float64
}

func roundedRectGeometry(rr image.Rectangle, radius float64) roundedRectGeom {
	g := roundedRectGeom{
		x0: float64(rr.Min.X),
		y0: float64(rr.Min.Y),
		x1: float64(rr.Max.X),
		y1: float64(rr.Max.Y),
	}
	g.radius = normalizeRoundedRectRadius(g, radius)
	return g
}

func insetRoundedRectGeometry(g roundedRectGeom, inset float64) roundedRectGeom {
	if inset < 0 {
		inset = 0
	}
	inner := roundedRectGeom{
		x0: g.x0 + inset,
		y0: g.y0 + inset,
		x1: g.x1 - inset,
		y1: g.y1 - inset,
	}
	inner.radius = normalizeRoundedRectRadius(inner, g.radius-inset)
	return inner
}

func normalizeRoundedRectRadius(g roundedRectGeom, radius float64) float64 {
	if radius <= 0 || g.x1 <= g.x0 || g.y1 <= g.y0 {
		return 0
	}
	return minFloat(radius, minFloat(g.x1-g.x0, g.y1-g.y0)/2)
}

func roundedBorderCoverage(x, y int, outer, inner roundedRectGeom) float64 {
	coverage := roundedRectCoverage(x, y, outer)
	if coverage <= 0 || inner.x1 <= inner.x0 || inner.y1 <= inner.y0 {
		return coverage
	}
	coverage -= roundedRectCoverage(x, y, inner)
	if coverage < 0 {
		return 0
	}
	return coverage
}

func roundedRectCoverage(x, y int, g roundedRectGeom) float64 {
	if g.x1 <= g.x0 || g.y1 <= g.y0 {
		return 0
	}
	px0 := float64(x)
	py0 := float64(y)
	px1 := float64(x + 1)
	py1 := float64(y + 1)
	if px1 <= g.x0 || px0 >= g.x1 || py1 <= g.y0 || py0 >= g.y1 {
		return 0
	}
	if g.radius <= 0 {
		if px0 >= g.x0 && px1 <= g.x1 && py0 >= g.y0 && py1 <= g.y1 {
			return 1
		}
		return 0
	}
	if (px0 >= g.x0+g.radius && px1 <= g.x1-g.radius) || (py0 >= g.y0+g.radius && py1 <= g.y1-g.radius) {
		return 1
	}
	inside := 0
	const total = roundedRectAASamples * roundedRectAASamples
	for sy := 0; sy < roundedRectAASamples; sy++ {
		py := float64(y) + (float64(sy)+0.5)/roundedRectAASamples
		for sx := 0; sx < roundedRectAASamples; sx++ {
			px := float64(x) + (float64(sx)+0.5)/roundedRectAASamples
			if insideRoundedRectPoint(px, py, g) {
				inside++
			}
		}
	}
	return float64(inside) / total
}

func insideRoundedRectPoint(px, py float64, g roundedRectGeom) bool {
	if px < g.x0 || px >= g.x1 || py < g.y0 || py >= g.y1 {
		return false
	}
	if g.radius <= 0 {
		return true
	}
	left := g.x0 + g.radius
	right := g.x1 - g.radius
	top := g.y0 + g.radius
	bottom := g.y1 - g.radius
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
	return dx*dx+dy*dy <= g.radius*g.radius
}

func scaleAlphaByte(alpha uint8, scale float64) uint8 {
	if scale >= 1 {
		return alpha
	}
	if scale <= 0 || alpha == 0 {
		return 0
	}
	return uint8(math.Round(float64(alpha) * scale))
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
