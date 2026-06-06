// Package layout provides headless layout computation, hit regions,
// measurement caching, and draw-op building from a render tree.
package layout

import (
	"math"
	"strings"

	"toolkit/cursor"
	"toolkit/flex"
	"toolkit/render"
)

// PositionedNode is a render node with its computed absolute layout rect.
type PositionedNode struct {
	Node       render.RenderNode
	Rect       flex.Rect
	Z          int
	PaintOrder int // visual paint position (order-modified). 0 for non-flex-item nodes.
}

// ScrollAxis indicates which direction(s) a container can scroll.
type ScrollAxis int

const (
	ScrollNone       ScrollAxis = 0
	ScrollVertical   ScrollAxis = 1
	ScrollHorizontal ScrollAxis = 2
	ScrollBoth       ScrollAxis = 3
)

// HitRegion defines an interactive area in screen coordinates.
type HitRegion struct {
	Rect         flex.Rect
	Action       render.ActionID
	EventActions map[string]render.ActionID // full map of event actions (click, focus, shortcut:*, etc.)
	Z            int
	NodeKind     render.Kind
	InstanceKey  render.InstanceKey
	InputBinding any // core.InputBinding for focus/key routing

	TabIndex      int          // sort key for Tab navigation; -1=unset/order last, 0=first
	ScrollAxis    int          // scroll direction (0=none, 1=vertical, 2=horizontal, 3=both)
	CursorShape   cursor.Shape // cursor to display on hover
	GlyphAdvances []int        // per-rune pixel advance widths (nil when unavailable)
	ScrollOffset  int          // input horizontal content scroll offset in pixels

	Focusable             bool   // participates in toolkit focus
	FocusVisibleOnPointer bool   // pointer focus should set focus-visible
	AutoFocus             bool   // request initial focus on first appearance
	FocusabilitySource    string // FocusEnabled, styles.focus, styles.focusVisible, or input
}

const (
	// DefaultCanvasWidth is the default viewport width when no size is specified.
	DefaultCanvasWidth float64 = 800
	// DefaultCanvasHeight is the default viewport height when no size is specified.
	DefaultCanvasHeight float64 = 600

	// stackZStride isolates each direct Stack child into its own paint plane.
	// This keeps a later overlay above all descendants of earlier content.
	stackZStride = 1024
)

// LayoutNode walks a render node tree (by pointer to preserve flex metadata)
// and returns flat lists of positioned nodes and hit regions.
//
// Supported scope: LTR horizontal-tb only. Non-LTR or vertical writing mode
// inputs are treated as unsupported and may produce incorrect results.
func LayoutNode(root *render.RenderNode, viewport flex.Rect) ([]PositionedNode, []HitRegion) {
	if root == nil {
		return nil, nil
	}
	return layoutNode(root, viewport, 0)
}

// Layout is a convenience wrapper over LayoutNode using the tree's root
// and the default viewport. NOTE: because flex stores metadata by node pointer,
// calling Layout with a tree value that was copied will lose flex metadata.
// Prefer LayoutNode when possible.
func Layout(tree render.RenderTree) ([]PositionedNode, []HitRegion) {
	return LayoutNode(&tree.Root, flex.Rect{Width: DefaultCanvasWidth, Height: DefaultCanvasHeight})
}

// ClampAndFloorRect converts a float64 Rect to a canonical integer-pixel Rect
// by clamping negative values to 0 and flooring X, Y, Width, and Height.
// This is the canonical rounding rule for fixture parity (REQ-GEOM-001).
func ClampAndFloorRect(r flex.Rect) flex.Rect {
	if r.X < 0 {
		r.X = 0
	}
	if r.Y < 0 {
		r.Y = 0
	}
	if r.Width < 0 {
		r.Width = 0
	}
	if r.Height < 0 {
		r.Height = 0
	}
	r.X = math.Floor(r.X)
	r.Y = math.Floor(r.Y)
	r.Width = math.Floor(r.Width)
	r.Height = math.Floor(r.Height)
	return r
}

func buildHitRegion(n *render.RenderNode, myRect flex.Rect, z int) HitRegion {
	ea := make(map[string]render.ActionID, len(n.EventActions))
	for k, v := range n.EventActions {
		ea[k] = v
	}
	focusable, source := resolveFocusability(n)
	return HitRegion{
		Rect:                  myRect,
		Action:                n.EventActions["click"],
		EventActions:          ea,
		Z:                     z,
		NodeKind:              n.Kind,
		InstanceKey:           n.InstanceKey,
		InputBinding:          n.InputBinding,
		TabIndex:              n.TabIndex,
		ScrollAxis:            n.ScrollAxis,
		CursorShape:           n.CursorShape,
		GlyphAdvances:         n.GlyphAdvances,
		ScrollOffset:          n.ScrollOffset,
		Focusable:             focusable,
		FocusVisibleOnPointer: n.FocusVisibleOnPointer,
		AutoFocus:             n.AutoFocus,
		FocusabilitySource:    source,
	}
}

func buildHitRegionNoAction(n *render.RenderNode, myRect flex.Rect, z int) HitRegion {
	focusable, source := resolveFocusability(n)
	return HitRegion{
		Rect:                  myRect,
		Action:                "",
		Z:                     z,
		NodeKind:              n.Kind,
		InstanceKey:           n.InstanceKey,
		InputBinding:          n.InputBinding,
		TabIndex:              n.TabIndex,
		ScrollAxis:            n.ScrollAxis,
		CursorShape:           n.CursorShape,
		GlyphAdvances:         n.GlyphAdvances,
		ScrollOffset:          n.ScrollOffset,
		Focusable:             focusable,
		FocusVisibleOnPointer: n.FocusVisibleOnPointer,
		AutoFocus:             n.AutoFocus,
		FocusabilitySource:    source,
	}
}

func layoutNode(n *render.RenderNode, containerRect flex.Rect, z int) ([]PositionedNode, []HitRegion) {
	isFlex := n.Kind == flex.KindRow || n.Kind == flex.KindCol

	var nodes []PositionedNode
	var regions []HitRegion

	myRect := containerRect
	nodes = append(nodes, PositionedNode{Node: *n, Rect: myRect, Z: z})

	regions = appendHitRegions(regions, n, myRect, z)

	if len(n.Children) == 0 {
		return nodes, regions
	}

	if isFlex {
		cn, cr := layoutFlexChildren(n, myRect, z)
		nodes = append(nodes, cn...)
		regions = append(regions, cr...)
	} else {
		for i := range n.Children {
			childZ := z + 1
			if n.Kind == render.KindStack {
				childZ = z + 1 + i*stackZStride
			}
			cn, cr := layoutNode(&n.Children[i], myRect, childZ)
			nodes = append(nodes, cn...)
			regions = append(regions, cr...)
		}
	}

	return nodes, regions
}

func appendHitRegions(regions []HitRegion, n *render.RenderNode, myRect flex.Rect, z int) []HitRegion {
	needsRegion := false
	for key := range n.EventActions {
		if key == "click" || key == "focus" || key == "blur" || key == "change" || key == "scroll-up" || key == "scroll-down" || strings.HasPrefix(key, "shortcut:") || key == "contextmenu" {
			needsRegion = true
			break
		}
	}
	focusable, _ := resolveFocusability(n)
	if needsRegion {
		regions = append(regions, buildHitRegion(n, myRect, z))
	}
	if !needsRegion && (n.InputBinding != nil || focusable || n.AutoFocus) {
		regions = append(regions, buildHitRegionNoAction(n, myRect, z))
	}
	return regions
}

func resolveFocusability(n *render.RenderNode) (bool, string) {
	if n == nil || n.Disabled || n.FocusMode == render.FocusDisabled {
		return false, ""
	}
	if n.FocusMode == render.FocusEnabled {
		return true, "FocusEnabled"
	}
	if n.FocusedStyle != "" {
		return true, "styles.focus"
	}
	if n.FocusVisibleStyle != "" {
		return true, "styles.focusVisible"
	}
	if n.InputBinding != nil {
		return true, "input"
	}
	return false, ""
}

func layoutFlexChildren(n *render.RenderNode, myRect flex.Rect, z int) ([]PositionedNode, []HitRegion) {
	c := flex.ContainerFor(n)
	if c == (flex.Container{}) {
		if n.Kind == flex.KindCol {
			c = flex.NewContainer(flex.WithDirection(flex.DirectionColumn))
		} else {
			c = flex.NewContainer()
		}
	}
	if c.Width == 0 {
		c.Width = myRect.Width
	}
	if c.Height == 0 {
		c.Height = myRect.Height
	}

	items := make([]flex.Item, len(n.Children))
	for i := range n.Children {
		items[i] = flex.ItemFor(&n.Children[i])
	}

	childRects := flex.Compute(c, items)

	orders := make([]int, len(n.Children))
	for i := range n.Children {
		orders[i] = items[i].Order
	}
	paintOrder := flex.PaintOrderFromVisual(flex.VisualOrder(orders))

	var nodes []PositionedNode
	var regions []HitRegion
	for i := range n.Children {
		childRect := childRects[i]
		childRect.X += myRect.X
		childRect.Y += myRect.Y
		cn, cr := layoutNode(&n.Children[i], childRect, z+1)
		for j := range cn {
			cn[j].PaintOrder = paintOrder[i]
		}
		nodes = append(nodes, cn...)
		regions = append(regions, cr...)
	}
	return nodes, regions
}
