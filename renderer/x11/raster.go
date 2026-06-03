//go:build !nox11

// Package x11 — real X11 app-tree raster path.
//
// Rasterizer processes layout.DrawOp slices and draws them into
// an X11 window using xgb/xproto primitives. This is the real
// raster path that replaces the placeholder-only renderer.
//
// Supported ops:
//   - DrawOpRect:  filled rectangles via PolyFillRectangle
//   - DrawOpBorder: border strips via PolyFillRectangle
//   - DrawOpClip / DrawOpClipPop: rectangle clip tracking
//
// Text and image ops are no-ops in this minimal pass. The clip
// stack is local to each Rasterize call.
package x11

import (
	"fmt"
	"image"
	"math"

	xgb "github.com/BurntSushi/xgb"
	"github.com/BurntSushi/xgb/xproto"

	"toolkit/core"
	"toolkit/font"
	"toolkit/layout"
	"toolkit/styles"
)

// Rasterizer draws layout.DrawOp slices into an X11 window using
// xgb/xproto primitives. A styles.Registry is optional for resolving
// style IDs to concrete colours.
type Rasterizer struct {
	conn               *xgb.Conn
	window             xproto.Window
	width              int
	height             int
	registry           *styles.Registry
	fontProvider       font.Provider
	cursorBlinkVisible bool
}

// NewRasterizer creates an X11 Rasterizer that draws into the given
// window. The connection and window must already be initialised by
// the X11 driver. If registry is nil, style IDs are not resolved.
// Cursor blink starts visible.
func NewRasterizer(conn *xgb.Conn, window xproto.Window, width, height int, registry *styles.Registry) *Rasterizer {
	return &Rasterizer{
		conn:               conn,
		window:             window,
		width:              width,
		height:             height,
		registry:           registry,
		cursorBlinkVisible: true,
	}
}

// SetCursorBlinkVisible sets whether the cursor blink is in the visible
// phase. The renderer draws a cursor for focused input fields only when
// this is true.
func (r *Rasterizer) SetCursorBlinkVisible(v bool) {
	r.cursorBlinkVisible = v
}

// SetFontProvider sets the font provider used for text rendering.
// Text ops are no-ops when no font provider is set.
func (r *Rasterizer) SetFontProvider(fp font.Provider) {
	r.fontProvider = fp
}

// Rasterize renders ops into the X11 window using the given graphics
// context. If gc is 0, a temporary GC is created for the call and
// freed before return.
func (r *Rasterizer) Rasterize(ops []layout.DrawOp, gc xproto.Gcontext) error {
	if r.conn == nil {
		return fmt.Errorf("x11: rasterizer: nil connection")
	}
	if len(ops) == 0 {
		return nil
	}

	paintGC := gc
	if paintGC == 0 {
		newGC, err := xproto.NewGcontextId(r.conn)
		if err != nil {
			return fmt.Errorf("x11: rasterizer: NewGcontextId: %w", err)
		}
		err = xproto.CreateGCChecked(r.conn, newGC, xproto.Drawable(r.window), 0, nil).Check()
		if err != nil {
			return fmt.Errorf("x11: rasterizer: CreateGC: %w", err)
		}
		paintGC = newGC
		defer xproto.FreeGC(r.conn, paintGC)
	}

	clipStack := newRasterClipStack(r.width, r.height)

	for i := range ops {
		op := &ops[i]
		switch op.Kind {
		case layout.DrawOpRect:
			if err := r.rasterizeRect(op, paintGC, clipStack); err != nil {
				return err
			}
		case layout.DrawOpBorder:
			if err := r.rasterizeBorder(op, paintGC, clipStack); err != nil {
				return err
			}
		case layout.DrawOpText:
			if err := r.rasterizeText(op, paintGC, clipStack); err != nil {
				return err
			}
		case layout.DrawOpImage:
			// No-op: minimal pass.
		case layout.DrawOpClip:
			clipStack.push(rectFromLayoutOp(op))
		case layout.DrawOpClipPop:
			clipStack.pop()
		}
	}

	return nil
}

// rasterizeRect fills a rectangle with the resolved style colour.
func (r *Rasterizer) rasterizeRect(op *layout.DrawOp, gc xproto.Gcontext, cs *rasterClipStack) error {
	pixel, err := r.resolvePixelColor(op.Style)
	if err != nil {
		return nil
	}

	rr := rectFromLayoutOp(op)
	cr := cs.current()
	rr = rr.Intersect(cr)
	if rr.Dx() <= 0 || rr.Dy() <= 0 {
		return nil
	}

	xproto.ChangeGC(r.conn, gc, xproto.GcForeground, []uint32{pixel})
	return xproto.PolyFillRectangleChecked(r.conn, xproto.Drawable(r.window), gc, []xproto.Rectangle{
		{X: int16(rr.Min.X), Y: int16(rr.Min.Y), Width: uint16(rr.Dx()), Height: uint16(rr.Dy())},
	}).Check()
}

// rasterizeBorder fills a border strip rectangle.
func (r *Rasterizer) rasterizeBorder(op *layout.DrawOp, gc xproto.Gcontext, cs *rasterClipStack) error {
	pixel, err := r.resolvePixelColor(op.Style)
	if err != nil {
		pixel = 0x808080 // default medium gray
	}

	rr := rectFromLayoutOp(op)
	cr := cs.current()
	rr = rr.Intersect(cr)
	if rr.Dx() <= 0 || rr.Dy() <= 0 {
		return nil
	}

	xproto.ChangeGC(r.conn, gc, xproto.GcForeground, []uint32{pixel})
	return xproto.PolyFillRectangleChecked(r.conn, xproto.Drawable(r.window), gc, []xproto.Rectangle{
		{X: int16(rr.Min.X), Y: int16(rr.Min.Y), Width: uint16(rr.Dx()), Height: uint16(rr.Dy())},
	}).Check()
}

// resolvePixelColor resolves a style ID to an X11 pixel value (BGR).
// Returns error when no colour can be resolved (caller skips the op).
func (r *Rasterizer) resolvePixelColor(sid styles.ID) (uint32, error) {
	if sid == "" || r.registry == nil {
		return 0, fmt.Errorf("x11: no colour for style %q", sid)
	}
	rs, ok := r.registry.Resolve(sid)
	if !ok {
		return 0, fmt.Errorf("x11: style %q not found", sid)
	}

	_, _, _, a := rs.Background.RGBA()
	if a > 0 {
		return colorToPixel(rs.Background), nil
	}

	_, _, _, a = rs.Foreground.RGBA()
	if a > 0 {
		return colorToPixel(rs.Foreground), nil
	}

	return 0, fmt.Errorf("x11: style %q has no visible colour", sid)
}

// colorToPixel converts a styles.Color to an X11 pixel (BGR order).
func colorToPixel(c styles.Color) uint32 {
	r, g, b, _ := c.RGBA()
	return uint32(b)<<16 | uint32(g)<<8 | uint32(r)
}

// rectFromLayoutOp converts a layout.DrawOp Rect to image.Rectangle.
func rectFromLayoutOp(op *layout.DrawOp) image.Rectangle {
	x := int(math.Round(op.Rect.X))
	y := int(math.Round(op.Rect.Y))
	w := int(math.Round(op.Rect.Width))
	h := int(math.Round(op.Rect.Height))
	return image.Rect(x, y, x+w, y+h)
}

// --- text, cursor, selection ---

const selectionPixelX11 uint32 = 0xF4823B // BGR: (59,130,246) → 0xF4823B

func (r *Rasterizer) rasterizeText(op *layout.DrawOp, gc xproto.Gcontext, cs *rasterClipStack) error {
	cr := cs.current()

	if r.fontProvider == nil {
		return nil
	}
	face, err := r.fontProvider.Face("bitmap", 12)
	if err != nil {
		return nil
	}

	inp, isInput := op.Data.(layout.InputFieldData)

	padLeft := 0.0

	rectX := int(math.Round(op.Rect.X))
	rectY := int(math.Round(op.Rect.Y))
	rectW := int(math.Round(op.Rect.Width))
	rectH := int(math.Round(op.Rect.Height))

	lineH := face.Metrics().LineHeight
	if lineH < 1 {
		lineH = face.Metrics().Height
	}

	originX := rectX + int(padLeft)
	originY := rectY
	if isInput {
		originY = rectY + (rectH-lineH)/2
	}
	baseline := originY + face.Metrics().Ascent

	resolvedStyle := r.resolveConditionalStyle(op.Style, inp)

	text, isPlaceholder := r.extractText(op, inp, isInput)
	if text == "" {
		if isInput && inp.HasFocus && r.cursorBlinkVisible {
			fgPixelEmpty := r.resolveFGPixel(resolvedStyle)
			xproto.ChangeGC(r.conn, gc, xproto.GcForeground, []uint32{fgPixelEmpty})
			drawCursorX11(r.conn, r.window, gc, originX, originY, face)
		}
		return nil
	}

	fgPixel := r.resolveFGPixel(resolvedStyle)
	runes := []rune(text)
	glyphAdvances := computeGlyphAdvancesX11(face, runes)
	totalW := sumAdvancesX11(glyphAdvances)

	viewportW := rectW - int(padLeft)*2
	if viewportW < 1 {
		viewportW = 1
	}
	scrollX, drawOriginX := r.computeTextScrollX11(inp, isInput, viewportW, originX, glyphAdvances, totalW)

	if isInput {
		contentClip := image.Rect(originX, originY, originX+viewportW, originY+lineH)
		cs.push(contentClip)
		defer cs.pop()
		cr = cs.current()
	}

	if err := r.renderTextPixels(face, runes, glyphAdvances, drawOriginX, baseline, originY, lineH,
		totalW, fgPixel, isPlaceholder, cr, inp, isInput, gc); err != nil {
		return err
	}

	if isInput {
		drawOverflowIndicatorsX11(r, gc, inp, originX, originY, viewportW, lineH, scrollX, totalW)
	}

	r.drawCursorIfFocused(isInput, inp, runes, fgPixel, drawOriginX, originY, face, glyphAdvances, gc)
	return nil
}

func (r *Rasterizer) computeTextScrollX11(inp layout.InputFieldData, isInput bool, viewportW, originX int, glyphAdvances []int, totalW int) (scrollX, drawOriginX int) {
	if isInput {
		scrollX = core.ClampInputScrollOffset(inp.ScrollOffset, viewportW, glyphAdvances)
		if totalW > viewportW {
			scrollX = core.EnsureInputCursorVisible(inp.CursorPos, viewportW, scrollX, glyphAdvances)
		}
	}
	drawOriginX = originX - scrollX
	if isInput && totalW <= viewportW && inp.Alignment == int(core.InputAlignEnd) {
		drawOriginX = originX + viewportW - totalW
	}
	return
}

func (r *Rasterizer) drawCursorIfFocused(isInput bool, inp layout.InputFieldData, runes []rune, fgPixel uint32, drawOriginX, originY int, face font.Face, glyphAdvances []int, gc xproto.Gcontext) {
	if !isInput || !inp.HasFocus || !r.cursorBlinkVisible {
		return
	}
	cursorPos := inp.CursorPos
	if cursorPos > len(runes) {
		cursorPos = len(runes)
	}
	if cursorPos < 0 {
		cursorPos = 0
	}
	cursorDrawX := drawOriginX + sumAdvancesRangeX11(glyphAdvances, 0, cursorPos)
	xproto.ChangeGC(r.conn, gc, xproto.GcForeground, []uint32{fgPixel})
	drawCursorX11(r.conn, r.window, gc, cursorDrawX, originY, face)
}

// extractText returns the text content and whether it's a placeholder
// from an input field or plain string draw op.
func (r *Rasterizer) extractText(op *layout.DrawOp, inp layout.InputFieldData, isInput bool) (string, bool) {
	if isInput {
		if inp.Text != "" {
			return inp.Text, false
		}
		return inp.Placeholder, true
	}
	if s, ok := op.Data.(string); ok {
		return s, false
	}
	return "", false
}

// renderTextPixels renders selection highlight and glyphs into a BGR
// pixel buffer and sends it to the X11 window via PutImage.
func (r *Rasterizer) renderTextPixels(
	face font.Face, runes []rune, glyphAdvances []int,
	drawOriginX, baseline, originY, lineH, totalW int,
	fgPixel uint32, isPlaceholder bool, clip image.Rectangle,
	inp layout.InputFieldData, isInput bool, gc xproto.Gcontext,
) error {
	textX0 := drawOriginX
	textX1 := drawOriginX + totalW
	dstX0 := max(0, textX0)
	dstY0 := max(0, originY)
	dstX1 := min(r.width, textX1)
	dstY1 := min(r.height, originY+lineH)
	if dstX0 >= dstX1 || dstY0 >= dstY1 {
		return nil
	}

	imgW := dstX1 - dstX0
	imgH := dstY1 - dstY0
	imgData := make([]byte, imgW*imgH*4)

	// Selection highlight behind text.
	r.drawSelectionHighlightX11(imgData, isInput, inp, runes, drawOriginX, glyphAdvances, dstX0, imgW, imgH)

	drawColor := fgPixel
	if isPlaceholder {
		drawColor = dimPixelX11(fgPixel)
	}

	// Render glyphs into BGR buffer.
	x := drawOriginX
	for _, rn := range runes {
		g := face.Glyph(rn)
		if g == nil {
			x += 8
			continue
		}
		for row := 0; row < g.Height && row < lineH; row++ {
			for col := 0; col < g.Width; col++ {
				byteIdx := row*((g.Width+7)/8) + col/8
				bitIdx := uint(col % 8)
				if byteIdx >= len(g.Pixels) {
					continue
				}
				if g.Pixels[byteIdx]&(0x80>>bitIdx) == 0 {
					continue
				}
				px := x + g.BearingX + col
				py := baseline - g.BearingY + row
				if px < dstX0 || px >= dstX1 || py < dstY0 || py >= dstY1 {
					continue
				}
				if !clipRectContainsX11(clip, px, py) {
					continue
				}
				idx := ((py-dstY0)*imgW + (px - dstX0)) * 4
				imgData[idx+0] = byte(drawColor >> 16) // B
				imgData[idx+1] = byte(drawColor >> 8)  // G
				imgData[idx+2] = byte(drawColor >> 0)  // R
				imgData[idx+3] = 255
			}
		}
		x += g.Advance
	}

	return xproto.PutImageChecked(
		r.conn,
		xproto.ImageFormatZPixmap,
		xproto.Drawable(r.window),
		gc,
		uint16(imgW), uint16(imgH),
		int16(dstX0), int16(dstY0),
		0,
		24,
		imgData,
	).Check()
}

func (r *Rasterizer) drawSelectionHighlightX11(imgData []byte, isInput bool, inp layout.InputFieldData, runes []rune, drawOriginX int, glyphAdvances []int, dstX0, imgW, imgH int) {
	if !isInput || inp.SelectionStart == inp.SelectionEnd {
		return
	}
	selStart, selEnd := normalizeSelectionX11(inp.SelectionStart, inp.SelectionEnd, len(runes))
	selXStart := drawOriginX + sumAdvancesRangeX11(glyphAdvances, 0, selStart) - dstX0
	selXEnd := drawOriginX + sumAdvancesRangeX11(glyphAdvances, 0, selEnd) - dstX0
	selPix := selectionPixelX11
	for py := 0; py < imgH; py++ {
		for px := selXStart; px < selXEnd && px < imgW; px++ {
			if px < 0 {
				continue
			}
			idx := (py*imgW + px) * 4
			imgData[idx+0] = byte(selPix >> 16)
			imgData[idx+1] = byte(selPix >> 8)
			imgData[idx+2] = byte(selPix >> 0)
			imgData[idx+3] = 255
		}
	}
}

// dimPixelX11 approximates 40% brightness for placeholder text.
func dimPixelX11(pixel uint32) uint32 {
	r8 := uint8((pixel >> 0) & 0xFF)
	g8 := uint8((pixel >> 8) & 0xFF)
	b8 := uint8((pixel >> 16) & 0xFF)
	dimR := uint32(r8) * 100 / 255
	dimG := uint32(g8) * 100 / 255
	dimB := uint32(b8) * 100 / 255
	return dimB<<16 | dimG<<8 | dimR
}

func drawOverflowIndicatorsX11(r *Rasterizer, gc xproto.Gcontext, inp layout.InputFieldData, originX, originY, viewportW, lineH, scrollX, totalW int) {
	if totalW <= viewportW {
		return
	}
	if scrollX > 0 {
		xproto.ChangeGC(r.conn, gc, xproto.GcForeground, []uint32{overflowIndicatorPixelX11(r, inp.OverflowIndicatorLeftStyle)})
		xproto.PolyFillRectangle(r.conn, xproto.Drawable(r.window), gc, []xproto.Rectangle{{X: int16(originX), Y: int16(originY), Width: 2, Height: uint16(lineH)}})
	}
	if scrollX < totalW-viewportW {
		xproto.ChangeGC(r.conn, gc, xproto.GcForeground, []uint32{overflowIndicatorPixelX11(r, inp.OverflowIndicatorRightStyle)})
		xproto.PolyFillRectangle(r.conn, xproto.Drawable(r.window), gc, []xproto.Rectangle{{X: int16(originX + viewportW - 2), Y: int16(originY), Width: 2, Height: uint16(lineH)}})
	}
}

func overflowIndicatorPixelX11(r *Rasterizer, sid styles.ID) uint32 {
	if sid == "" {
		return 0x606060
	}
	return r.resolveFGPixel(sid)
}

func drawCursorX11(conn *xgb.Conn, window xproto.Window, gc xproto.Gcontext, x, y int, face font.Face) {
	cursorH := face.Metrics().LineHeight
	if cursorH < 1 {
		cursorH = face.Metrics().Height
	}
	if cursorH < 1 {
		cursorH = 10
	}
	xproto.PolyFillRectangle(conn, xproto.Drawable(window), gc, []xproto.Rectangle{
		{X: int16(x), Y: int16(y), Width: 1, Height: uint16(cursorH)},
	})
}

// resolveConditionalStyle selects the active style per D003 priority:
// error > focused > hover > base (op.Style). Returns the base style when
// no conditional style applies or the conditional style is empty.
func (r *Rasterizer) resolveConditionalStyle(base styles.ID, inp layout.InputFieldData) styles.ID {
	// Error > focused > hover > base.
	if inp.HasError && inp.StyleError != "" {
		return inp.StyleError
	}
	if inp.HasFocus && inp.StyleFocused != "" {
		return inp.StyleFocused
	}
	if inp.Hovered && inp.StyleHover != "" {
		return inp.StyleHover
	}
	return base
}

func (r *Rasterizer) resolveFGPixel(sid styles.ID) uint32 {
	if sid == "" || r.registry == nil {
		return 0xFFFFFF // white
	}
	rs, ok := r.registry.Resolve(sid)
	if !ok {
		return 0xFFFFFF
	}
	_, _, _, a := rs.Foreground.RGBA()
	if a > 0 {
		return colorToPixel(rs.Foreground)
	}
	_, _, _, a = rs.Background.RGBA()
	if a > 0 {
		return colorToPixel(rs.Background)
	}
	return 0xFFFFFF
}

// computeGlyphAdvancesX11 returns pixel advance for each rune.
func computeGlyphAdvancesX11(face font.Face, runes []rune) []int {
	adv := make([]int, len(runes))
	for i, rn := range runes {
		g := face.Glyph(rn)
		if g != nil && g.Advance > 0 {
			adv[i] = g.Advance
		} else {
			adv[i] = 8
		}
	}
	return adv
}

func sumAdvancesX11(adv []int) int {
	s := 0
	for _, a := range adv {
		s += a
	}
	return s
}

func sumAdvancesRangeX11(adv []int, start, end int) int {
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

func normalizeSelectionX11(start, end, runeCount int) (int, int) {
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

func clipRectContainsX11(r image.Rectangle, x, y int) bool {
	return x >= r.Min.X && x < r.Max.X && y >= r.Min.Y && y < r.Max.Y
}

// --- clip stack ---

type rasterClipStack struct {
	stack       []image.Rectangle
	defaultClip image.Rectangle
}

func newRasterClipStack(bufW, bufH int) *rasterClipStack {
	return &rasterClipStack{
		stack:       nil,
		defaultClip: image.Rect(0, 0, bufW, bufH),
	}
}

func (cs *rasterClipStack) push(r image.Rectangle) {
	cs.stack = append(cs.stack, cs.current().Intersect(r))
}

func (cs *rasterClipStack) pop() {
	if len(cs.stack) > 0 {
		cs.stack = cs.stack[:len(cs.stack)-1]
	}
}

func (cs *rasterClipStack) current() image.Rectangle {
	if len(cs.stack) == 0 {
		return cs.defaultClip
	}
	return cs.stack[len(cs.stack)-1]
}
