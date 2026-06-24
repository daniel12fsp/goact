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
	Kind              DrawOpKind
	Rect              flex.Rect
	Style             styles.ID
	NodeStatus        render.Status // bitmask for conditional style resolution
	StyleHover        styles.ID     // style ID applied on hover
	StylePressed      styles.ID     // style ID applied when pressed
	StyleFocused      styles.ID     // style ID applied when focused
	StyleFocusVisible styles.ID     // style ID applied when focus-visible
	StyleError        styles.ID     // style ID applied on error state
	InstanceKey       render.InstanceKey
	Z                 int
	Data              interface{} // extra data (text content, image ref, border widths, input props, etc.)
	Payload           interface{} // arbitrary payload data
}

// ImageData carries pre-loaded pixel data for an image draw operation.
type ImageData struct {
	Pixels []byte
	Width  int
	Height int
}

// BorderDesc describes border widths for a node.
// Outer carries the full border box when a side op represents only one strip.
type BorderDesc struct {
	Top, Right, Bottom, Left float64
	Outer                    flex.Rect
}

// InputFieldData carries rendered input field state (text, cursor, selection,
// placeholder, focus, conditional styles, hover/error) from layout to
// renderers. The renderer reads this from DrawOp.Data when the op represents
// an input field and uses these fields to resolve the final conditional style.
type InputFieldData struct {
	Text                        string
	CursorPos                   int // rune offset
	SelectionStart              int // rune offset
	SelectionEnd                int // rune offset
	Placeholder                 string
	ScrollOffset                int // horizontal content scroll offset in pixels
	Alignment                   int // core.InputAlignment value for anchoring when content fits
	HasFocus                    bool
	FocusVisible                bool
	Hovered                     bool // pointer is over this field
	HasError                    bool // binding has a validation error
	StyleHover                  styles.ID
	StyleFocused                styles.ID
	StyleFocusVisible           styles.ID
	StyleError                  styles.ID
	OverflowIndicatorLeftStyle  styles.ID
	OverflowIndicatorRightStyle styles.ID
}

// DrawOpBuilder builds draw ops from positioned nodes.
type DrawOpBuilder struct {
	ops                 []DrawOp
	focusBorderOverlays []DrawOp
	sorted              []PositionedNode // reused across frames to avoid allocation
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
	b.focusBorderOverlays = b.focusBorderOverlays[:0]

	// Reuse sorted slice capacity across frames.
	if cap(b.sorted) < len(nodes) {
		b.sorted = make([]PositionedNode, len(nodes))
	} else {
		b.sorted = b.sorted[:len(nodes)]
	}
	copy(b.sorted, nodes)
	sortNodesByPaintOrder(b.sorted)

	for i := range b.sorted {
		b.emit(&b.sorted[i])
	}
	if len(b.focusBorderOverlays) > 0 {
		b.ops = append(b.ops, b.focusBorderOverlays...)
	}
	return b.ops
}

func (b *DrawOpBuilder) emit(pn *PositionedNode) {
	n := &pn.Node

	// Background: emit DrawRect if the node has a style ID and no size constraints
	// make it a background rectangle.
	if n.Style != "" && !n.SuppressStyleBoxPaint {
		b.ops = append(b.ops, DrawOp{
			Kind:              DrawOpRect,
			Rect:              pn.Rect,
			Style:             n.Style,
			NodeStatus:        n.NodeStatus,
			StyleHover:        n.HoverStyle,
			StylePressed:      n.PressedStyle,
			StyleFocused:      n.FocusedStyle,
			StyleFocusVisible: n.FocusVisibleStyle,
			StyleError:        n.ErrorStyle,
			InstanceKey:       n.InstanceKey,
			Z:                 pn.Z,
			Payload:           n.Payload,
		})
	}

	// Borders: emit border ops for view/container nodes.
	// Default border width = 1px for view nodes.
	if n.Kind == render.KindView || n.Kind == flex.KindRow || n.Kind == flex.KindCol {
		borderWidth := 1.0
		_ = b.borderFor(n) // reserved for future per-border extraction
		if pn.Rect.Width > 0 && pn.Rect.Height > 0 && borderWidth > 0 {
			r := pn.Rect
			borderOps := []DrawOp{
				{
					Kind:              DrawOpBorder,
					Rect:              flex.Rect{X: r.X, Y: r.Y, Width: r.Width, Height: borderWidth},
					Style:             n.Style,
					NodeStatus:        n.NodeStatus,
					StyleHover:        n.HoverStyle,
					StylePressed:      n.PressedStyle,
					StyleFocused:      n.FocusedStyle,
					StyleFocusVisible: n.FocusVisibleStyle,
					StyleError:        n.ErrorStyle,
					InstanceKey:       n.InstanceKey,
					Z:                 pn.Z + 1,
					Data:              BorderDesc{Top: borderWidth, Outer: r},
					Payload:           n.Payload,
				},
				{
					Kind:              DrawOpBorder,
					Rect:              flex.Rect{X: r.X, Y: r.Y + r.Height - borderWidth, Width: r.Width, Height: borderWidth},
					Style:             n.Style,
					NodeStatus:        n.NodeStatus,
					StyleHover:        n.HoverStyle,
					StylePressed:      n.PressedStyle,
					StyleFocused:      n.FocusedStyle,
					StyleFocusVisible: n.FocusVisibleStyle,
					StyleError:        n.ErrorStyle,
					InstanceKey:       n.InstanceKey,
					Z:                 pn.Z + 1,
					Data:              BorderDesc{Bottom: borderWidth, Outer: r},
					Payload:           n.Payload,
				},
				{
					Kind:              DrawOpBorder,
					Rect:              flex.Rect{X: r.X, Y: r.Y, Width: borderWidth, Height: r.Height},
					Style:             n.Style,
					NodeStatus:        n.NodeStatus,
					StyleHover:        n.HoverStyle,
					StylePressed:      n.PressedStyle,
					StyleFocused:      n.FocusedStyle,
					StyleFocusVisible: n.FocusVisibleStyle,
					StyleError:        n.ErrorStyle,
					InstanceKey:       n.InstanceKey,
					Z:                 pn.Z + 1,
					Data:              BorderDesc{Left: borderWidth, Outer: r},
					Payload:           n.Payload,
				},
				{
					Kind:              DrawOpBorder,
					Rect:              flex.Rect{X: r.X + r.Width - borderWidth, Y: r.Y, Width: borderWidth, Height: r.Height},
					Style:             n.Style,
					NodeStatus:        n.NodeStatus,
					StyleHover:        n.HoverStyle,
					StylePressed:      n.PressedStyle,
					StyleFocused:      n.FocusedStyle,
					StyleFocusVisible: n.FocusVisibleStyle,
					StyleError:        n.ErrorStyle,
					InstanceKey:       n.InstanceKey,
					Z:                 pn.Z + 1,
					Data:              BorderDesc{Right: borderWidth, Outer: r},
					Payload:           n.Payload,
				},
			}
			b.ops = append(b.ops, borderOps...)
			if n.NodeStatus&(render.StatusFocused|render.StatusFocusVisible) != 0 {
				b.focusBorderOverlays = append(b.focusBorderOverlays, borderOps...)
			}
		}
	}

	// Input field nodes carry text, cursor, selection, placeholder, and focus
	// data via InputFieldData. This must come before the text-bearing check so
	// that input fields with non-empty Text are not emitted as plain strings.
	if n.InputProps != nil {
		data := InputFieldData{
			Text:                        n.Text,
			CursorPos:                   n.CursorPos,
			SelectionStart:              n.SelectionStart,
			SelectionEnd:                n.SelectionEnd,
			Placeholder:                 n.Placeholder,
			ScrollOffset:                n.ScrollOffset,
			Alignment:                   n.Alignment,
			HasFocus:                    n.NodeStatus&render.StatusFocused != 0,
			FocusVisible:                n.NodeStatus&render.StatusFocusVisible != 0,
			Hovered:                     n.NodeStatus&render.StatusHovered != 0,
			HasError:                    n.NodeStatus&render.StatusError != 0,
			StyleHover:                  n.HoverStyle,
			StyleFocused:                n.FocusedStyle,
			StyleFocusVisible:           n.FocusVisibleStyle,
			StyleError:                  n.ErrorStyle,
			OverflowIndicatorLeftStyle:  n.OverflowIndicatorLeftStyle,
			OverflowIndicatorRightStyle: n.OverflowIndicatorRightStyle,
		}
		b.ops = append(b.ops, DrawOp{
			Kind:              DrawOpText,
			Rect:              pn.Rect,
			Style:             n.Style,
			NodeStatus:        n.NodeStatus,
			StyleHover:        n.HoverStyle,
			StylePressed:      n.PressedStyle,
			StyleFocused:      n.FocusedStyle,
			StyleFocusVisible: n.FocusVisibleStyle,
			StyleError:        n.ErrorStyle,
			InstanceKey:       n.InstanceKey,
			Z:                 pn.Z,
			Data:              data,
			Payload:           n.Payload,
		})
		return
	}

	// Text-bearing nodes carry text content in Data. This includes plain text
	// nodes and custom leaves such as buttons.
	if n.Kind == render.KindText || n.Text != "" {
		data := interface{}(n.Text)
		if n.Alignment != 0 {
			// Buttons with non-default alignment pass InputFieldData
			// so the rasterizer can center the text.
			data = InputFieldData{
				Text:      n.Text,
				Alignment: n.Alignment,
			}
		}
		b.ops = append(b.ops, DrawOp{
			Kind:              DrawOpText,
			Rect:              pn.Rect,
			Style:             n.Style,
			NodeStatus:        n.NodeStatus,
			StyleHover:        n.HoverStyle,
			StylePressed:      n.PressedStyle,
			StyleFocused:      n.FocusedStyle,
			StyleFocusVisible: n.FocusVisibleStyle,
			StyleError:        n.ErrorStyle,
			InstanceKey:       n.InstanceKey,
			Z:                 pn.Z,
			Data:              data,
			Payload:           n.Payload,
		})
	}

	// Image nodes: carry pixel data in Data.
	if n.Kind == render.KindImage {
		if len(n.ImagePixels) > 0 {
			b.ops = append(b.ops, DrawOp{
				Kind:              DrawOpImage,
				Rect:              pn.Rect,
				Style:             n.Style,
				NodeStatus:        n.NodeStatus,
				StyleHover:        n.HoverStyle,
				StylePressed:      n.PressedStyle,
				StyleFocused:      n.FocusedStyle,
				StyleFocusVisible: n.FocusVisibleStyle,
				StyleError:        n.ErrorStyle,
				InstanceKey:       n.InstanceKey,
				Z:                 pn.Z,
				Data: ImageData{
					Pixels: n.ImagePixels,
					Width:  n.ImageWidth,
					Height: n.ImageHeight,
				},
				Payload: n.Payload,
			})
		}
	}

	// Clip for stack containers
	if n.Kind == render.KindStack {
		b.ops = append(b.ops, DrawOp{
			Kind:              DrawOpClip,
			Rect:              pn.Rect,
			NodeStatus:        n.NodeStatus,
			StyleHover:        n.HoverStyle,
			StylePressed:      n.PressedStyle,
			StyleFocused:      n.FocusedStyle,
			StyleFocusVisible: n.FocusVisibleStyle,
			StyleError:        n.ErrorStyle,
			InstanceKey:       n.InstanceKey,
			Z:                 pn.Z,
			Payload:           n.Payload,
		})
		// ClipPop must sort after all Stack children.
		// Children Z is z+1 + i*stackZStride. Use max child Z + 1.
		popZ := pn.Z + 1
		if len(n.Children) > 0 {
			popZ = pn.Z + 2 + stackZStride*(len(n.Children)-1)
		}
		b.ops = append(b.ops, DrawOp{
			Kind: DrawOpClipPop,
			Rect: pn.Rect,
			Z:    popZ,
		})
	}
}

// borderFor reports whether the node has a border action.
func (b *DrawOpBuilder) borderFor(n *render.RenderNode) bool {
	_, ok := n.Actions["border"]
	return ok
}

// BuildDrawOps is a convenience wrapper for NewDrawOpBuilder().Build(nodes).
func BuildDrawOps(nodes []PositionedNode) []DrawOp {
	return NewDrawOpBuilder().Build(nodes)
}
