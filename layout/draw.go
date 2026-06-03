package layout

import (
	"sort"

	"toolkit/flex"
	"toolkit/render"
	"toolkit/styles"
)

// DrawOpKind categorises the type of draw operation.
type DrawOpKind uint8

const (
	DrawOpRect    DrawOpKind = iota // filled rectangle (background)
	DrawOpBorder                    // border lines
	DrawOpText                      // text rendering
	DrawOpImage                     // image rendering
	DrawOpClip                      // push clip region
	DrawOpClipPop                   // pop clip region
)

// DrawOp is a positioned draw operation built from a laid-out node.
type DrawOp struct {
	Kind        DrawOpKind
	Rect        flex.Rect
	Style       styles.ID
	InstanceKey render.InstanceKey
	Z           int
	Data        any // extra data (text content, image ref, border widths, input props, etc.)
	Payload     any // arbitrary payload data
}

// BorderDesc describes border widths for a node.
type BorderDesc struct {
	Top, Right, Bottom, Left float64
}

// InputFieldData carries rendered input field state (text, cursor, selection,
// placeholder, focus, conditional styles, hover/error) from layout to
// renderers. The renderer reads this from DrawOp.Data when the op represents
// an input field and uses these fields to resolve the final style per D003
// priority: error > focused > hover > base.
type InputFieldData struct {
	Text                        string
	CursorPos                   int // rune offset
	SelectionStart              int // rune offset
	SelectionEnd                int // rune offset
	Placeholder                 string
	ScrollOffset                int // horizontal content scroll offset in pixels
	Alignment                   int // core.InputAlignment value for anchoring when content fits
	HasFocus                    bool
	Hovered                     bool // pointer is over this field
	HasError                    bool // binding has a validation error
	StyleHover                  styles.ID
	StyleFocused                styles.ID
	StyleError                  styles.ID
	OverflowIndicatorLeftStyle  styles.ID
	OverflowIndicatorRightStyle styles.ID
}

// DrawOpBuilder builds draw ops from positioned nodes.
type DrawOpBuilder struct {
	ops []DrawOp
}

// NewDrawOpBuilder creates a new builder.
func NewDrawOpBuilder() *DrawOpBuilder {
	return &DrawOpBuilder{}
}

// sortNodesByPaintOrder sorts positioned nodes by (Z, PaintOrder) so that
// draw ops for flex items with lower PaintOrder emit first (paint behind).
// Items with the same Z and PaintOrder preserve their input (source) order.
func sortNodesByPaintOrder(nodes []PositionedNode) {
	sort.SliceStable(nodes, func(i, j int) bool {
		if nodes[i].Z != nodes[j].Z {
			return nodes[i].Z < nodes[j].Z
		}
		return nodes[i].PaintOrder < nodes[j].PaintOrder
	})
}

// Build generates draw ops for the given positioned nodes and returns them.
// Draw ops are emitted in order-modified visual order (sorted by Z then PaintOrder)
// so that overlapping flex items paint correctly.
func (b *DrawOpBuilder) Build(nodes []PositionedNode) []DrawOp {
	b.ops = b.ops[:0]

	// Sort a copy so caller's slice is not mutated.
	sorted := make([]PositionedNode, len(nodes))
	copy(sorted, nodes)
	sortNodesByPaintOrder(sorted)

	for i := range sorted {
		b.emit(&sorted[i])
	}
	return b.ops
}

func (b *DrawOpBuilder) emit(pn *PositionedNode) {
	n := &pn.Node

	// Background: emit DrawRect if the node has a style ID and no size constraints
	// make it a background rectangle.
	if n.Style != "" {
		b.ops = append(b.ops, DrawOp{
			Kind:        DrawOpRect,
			Rect:        pn.Rect,
			Style:       n.Style,
			InstanceKey: n.InstanceKey,
			Z:           pn.Z,
			Payload:     n.Payload,
		})
	}

	// Borders: emit if the node has a border descriptor in Actions or
	// a BorderDesc can be inferred. For now, emit border ops for any node
	// that has a non-zero border in an associated BorderDesc.
	if n.Kind == render.KindView || n.Kind == flex.KindRow || n.Kind == flex.KindCol {
		// Emit a border outline for any node that represents a view/container.
		// Default border width = 1px for view nodes.
		borderWidth := 1.0
		if bd, ok := b.borderFor(n); ok {
			// Use actual border widths if available; default to 1.
			_ = bd
		}
		if pn.Rect.Width > 0 && pn.Rect.Height > 0 && borderWidth > 0 {
			r := pn.Rect
			b.ops = append(b.ops,
				DrawOp{
					Kind:        DrawOpBorder,
					Rect:        flex.Rect{X: r.X, Y: r.Y, Width: r.Width, Height: borderWidth},
					Style:       n.Style,
					InstanceKey: n.InstanceKey,
					Z:           pn.Z + 1,
					Data:        BorderDesc{Top: borderWidth},
					Payload:     n.Payload,
				},
				DrawOp{
					Kind:        DrawOpBorder,
					Rect:        flex.Rect{X: r.X, Y: r.Y + r.Height - borderWidth, Width: r.Width, Height: borderWidth},
					Style:       n.Style,
					InstanceKey: n.InstanceKey,
					Z:           pn.Z + 1,
					Data:        BorderDesc{Bottom: borderWidth},
					Payload:     n.Payload,
				},
				DrawOp{
					Kind:        DrawOpBorder,
					Rect:        flex.Rect{X: r.X, Y: r.Y, Width: borderWidth, Height: r.Height},
					Style:       n.Style,
					InstanceKey: n.InstanceKey,
					Z:           pn.Z + 1,
					Data:        BorderDesc{Left: borderWidth},
					Payload:     n.Payload,
				},
				DrawOp{
					Kind:        DrawOpBorder,
					Rect:        flex.Rect{X: r.X + r.Width - borderWidth, Y: r.Y, Width: borderWidth, Height: r.Height},
					Style:       n.Style,
					InstanceKey: n.InstanceKey,
					Z:           pn.Z + 1,
					Data:        BorderDesc{Right: borderWidth},
					Payload:     n.Payload,
				},
			)
		}
	}

	// Input field nodes carry text, cursor, selection, placeholder, and focus
	// data via InputFieldData. This must come before the text-bearing check so
	// that input fields with non-empty Text are not emitted as plain strings.
	// Conditional style fields (HoverStyle, FocusedStyle, ErrorStyle) are copied
	// from the RenderNode for style resolution in the renderer (D003 priority).
	if n.InputProps != nil {
		data := InputFieldData{
			Text:                        n.Text,
			CursorPos:                   n.CursorPos,
			SelectionStart:              n.SelectionStart,
			SelectionEnd:                n.SelectionEnd,
			Placeholder:                 n.Placeholder,
			ScrollOffset:                n.ScrollOffset,
			Alignment:                   n.Alignment,
			HasFocus:                    n.HasFocus,
			StyleHover:                  n.HoverStyle,
			StyleFocused:                n.FocusedStyle,
			StyleError:                  n.ErrorStyle,
			OverflowIndicatorLeftStyle:  n.OverflowIndicatorLeftStyle,
			OverflowIndicatorRightStyle: n.OverflowIndicatorRightStyle,
		}
		b.ops = append(b.ops, DrawOp{
			Kind:        DrawOpText,
			Rect:        pn.Rect,
			Style:       n.Style,
			InstanceKey: n.InstanceKey,
			Z:           pn.Z,
			Data:        data,
			Payload:     n.Payload,
		})
		return
	}

	// Text-bearing nodes carry text content in Data. This includes plain text
	// nodes and custom leaves such as buttons.
	if n.Kind == render.KindText || n.Text != "" {
		b.ops = append(b.ops, DrawOp{
			Kind:        DrawOpText,
			Rect:        pn.Rect,
			Style:       n.Style,
			InstanceKey: n.InstanceKey,
			Z:           pn.Z,
			Data:        n.Text,
			Payload:     n.Payload,
		})
	}

	// Image nodes: carry image source in Data and InstanceKey/Payload.
	if n.Kind == render.KindImage {
		b.ops = append(b.ops, DrawOp{
			Kind:        DrawOpImage,
			Rect:        pn.Rect,
			Style:       n.Style,
			InstanceKey: n.InstanceKey,
			Z:           pn.Z,
			Data:        n.ImageSource,
			Payload:     n.Payload,
		})
	}

	// Clip for stack containers
	if n.Kind == render.KindStack {
		b.ops = append(b.ops, DrawOp{
			Kind:        DrawOpClip,
			Rect:        pn.Rect,
			InstanceKey: n.InstanceKey,
			Z:           pn.Z,
			Payload:     n.Payload,
		})
	}
}

// borderFor returns a BorderDesc for the node if one exists.
func (b *DrawOpBuilder) borderFor(n *render.RenderNode) (BorderDesc, bool) {
	if raw, ok := n.Actions["border"]; ok {
		// Attempt to extract border info; for now return zero.
		_ = raw
		return BorderDesc{}, true
	}
	return BorderDesc{}, false
}

// BuildDrawOps is a convenience wrapper for NewDrawOpBuilder().Build(nodes).
func BuildDrawOps(nodes []PositionedNode) []DrawOp {
	return NewDrawOpBuilder().Build(nodes)
}
