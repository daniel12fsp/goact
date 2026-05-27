package layout

import (
	"toolkit/flex"
	"toolkit/render"
	"toolkit/styles"
)

// DrawOpKind categorises the type of draw operation.
type DrawOpKind uint8

const (
	DrawOpRect  DrawOpKind = iota // filled rectangle (background)
	DrawOpBorder                  // border lines
	DrawOpText                    // text rendering
	DrawOpImage                   // image rendering
	DrawOpClip                    // push clip region
	DrawOpClipPop                 // pop clip region
)

// DrawOp is a positioned draw operation built from a laid-out node.
type DrawOp struct {
	Kind  DrawOpKind
	Rect  flex.Rect
	Style styles.ID
	Z     int
	Data  any // extra data (text content, image ref, border widths, etc.)
}

// BorderDesc describes border widths for a node.
type BorderDesc struct {
	Top, Right, Bottom, Left float64
}

// DrawOpBuilder builds draw ops from positioned nodes.
type DrawOpBuilder struct {
	ops []DrawOp
}

// NewDrawOpBuilder creates a new builder.
func NewDrawOpBuilder() *DrawOpBuilder {
	return &DrawOpBuilder{}
}

// Build generates draw ops for the given positioned nodes and returns them.
func (b *DrawOpBuilder) Build(nodes []PositionedNode) []DrawOp {
	b.ops = b.ops[:0]
	for _, pn := range nodes {
		b.emit(&pn)
	}
	return b.ops
}

func (b *DrawOpBuilder) emit(pn *PositionedNode) {
	n := &pn.Node

	// Background: emit DrawRect if the node has a style ID and no size constraints
	// make it a background rectangle.
	if n.Style != "" {
		b.ops = append(b.ops, DrawOp{
			Kind:  DrawOpRect,
			Rect:  pn.Rect,
			Style: n.Style,
			Z:     pn.Z,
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
					Kind:  DrawOpBorder,
					Rect:  flex.Rect{X: r.X, Y: r.Y, Width: r.Width, Height: borderWidth},
					Style: n.Style,
					Z:     pn.Z + 1,
					Data:  BorderDesc{Top: borderWidth},
				},
				DrawOp{
					Kind:  DrawOpBorder,
					Rect:  flex.Rect{X: r.X, Y: r.Y + r.Height - borderWidth, Width: r.Width, Height: borderWidth},
					Style: n.Style,
					Z:     pn.Z + 1,
					Data:  BorderDesc{Bottom: borderWidth},
				},
				DrawOp{
					Kind:  DrawOpBorder,
					Rect:  flex.Rect{X: r.X, Y: r.Y, Width: borderWidth, Height: r.Height},
					Style: n.Style,
					Z:     pn.Z + 1,
					Data:  BorderDesc{Left: borderWidth},
				},
				DrawOp{
					Kind:  DrawOpBorder,
					Rect:  flex.Rect{X: r.X + r.Width - borderWidth, Y: r.Y, Width: borderWidth, Height: r.Height},
					Style: n.Style,
					Z:     pn.Z + 1,
					Data:  BorderDesc{Right: borderWidth},
				},
			)
		}
	}

	// Text nodes
	if n.Kind == render.KindText {
		b.ops = append(b.ops, DrawOp{
			Kind:  DrawOpText,
			Rect:  pn.Rect,
			Style: n.Style,
			Z:     pn.Z,
		})
	}

	// Image nodes
	if n.Kind == render.KindImage {
		b.ops = append(b.ops, DrawOp{
			Kind:  DrawOpImage,
			Rect:  pn.Rect,
			Style: n.Style,
			Z:     pn.Z,
		})
	}

	// Clip for stack containers
	if n.Kind == render.KindStack {
		b.ops = append(b.ops, DrawOp{
			Kind: DrawOpClip,
			Rect: pn.Rect,
			Z:    pn.Z,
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
