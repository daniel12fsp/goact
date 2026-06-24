// Package layout provides headless layout computation, hit regions,
// measurement caching, and draw-op building from a render tree.
package layout

import (
	"math"
	"strings"
	"unicode/utf8"

	"toolkit/arena"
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
	InputBinding render.InputBindingRef // core.InputBinding for focus/key routing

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

	// Heuristic: each child produces ~2 positioned nodes (self + content).
	estNodes := 2 + len(n.Children)*2
	var nodes []PositionedNode
	var regions []HitRegion
	if frameArena != nil {
		nodes = arena.AllocSlice[PositionedNode](frameArena, estNodes)
		nodes = nodes[:0]
		regions = arena.AllocSlice[HitRegion](frameArena, estNodes)
		regions = regions[:0]
	} else {
		nodes = make([]PositionedNode, 0, estNodes)
		regions = make([]HitRegion, 0, estNodes)
	}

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
		childContainerRect := nonFlexContentRect(n, myRect)
		for i := range n.Children {
			childZ := z + 1
			childRect := childContainerRect
			if n.Kind == render.KindStack {
				childZ = z + 1 + i*stackZStride
				childRect = myRect
			} else {
				childRect = nonFlexChildRect(&n.Children[i], childRect)
			}
			cn, cr := layoutNode(&n.Children[i], childRect, childZ)
			nodes = append(nodes, cn...)
			regions = append(regions, cr...)
		}
	}

	return nodes, regions
}

func nonFlexContentRect(n *render.RenderNode, r flex.Rect) flex.Rect {
	if n == nil || n.Kind != render.KindView {
		return r
	}
	c := flex.ContainerFor(n)
	return insetRect(r, c.Padding[0], c.Padding[1], c.Padding[2], c.Padding[3])
}

func nonFlexChildRect(n *render.RenderNode, r flex.Rect) flex.Rect {
	item := flex.ItemFor(n)
	return insetRect(r, item.Margin[0], item.Margin[1], item.Margin[2], item.Margin[3])
}

func insetRect(r flex.Rect, top, right, bottom, left float64) flex.Rect {
	r.X += left
	r.Y += top
	r.Width -= left + right
	r.Height -= top + bottom
	if r.Width < 0 {
		r.Width = 0
	}
	if r.Height < 0 {
		r.Height = 0
	}
	return r
}

func appendHitRegions(regions []HitRegion, n *render.RenderNode, myRect flex.Rect, z int) []HitRegion {
	needsRegion := false
	for key := range n.EventActions {
		if key == "click" || key == "focus" || key == "blur" || key == "change" || key == "scroll-up" || key == "scroll-down" || key == "keydown" || key == "keyup" || strings.HasPrefix(key, "shortcut:") || key == "contextmenu" {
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
	if n.InputBinding != nil {
		return true, "input"
	}
	return false, ""
}

const defaultTextAdvance = 7

// naturalMainSize computes the natural size of n along the parent's
// main axis (parentMainIsWidth=true for Row, false for Col).
// Leaves return explicit min size, then intrinsic content size when known.
//
// When the requested axis is the child's own main axis, children's sizes
// are summed with gaps. When it's the child's cross axis, the max child
// size is used. Zero-sized cross-axis items stay zero so AlignItemsStretch
// can fill the container.
func naturalMainSize(n *render.RenderNode, parentMainIsWidth bool) float64 {
	if n == nil {
		return 0
	}
	childIsRow := n.Kind == flex.KindRow
	childIsCol := n.Kind == flex.KindCol
	isFlex := childIsRow || childIsCol
	if !isFlex {
		it := flex.ItemFor(n)
		if parentMainIsWidth && it.MinWidth > 0 {
			return it.MinWidth
		}
		if !parentMainIsWidth && it.MinHeight > 0 {
			return it.MinHeight
		}
		return intrinsicLeafMainSize(n, parentMainIsWidth)
	}

	childCnt := flex.ContainerFor(n)

	// Requested axis is the child's main axis: sum children's sizes.
	requestMain := (parentMainIsWidth && childIsRow) || (!parentMainIsWidth && childIsCol)

	if requestMain {
		if parentMainIsWidth {
			return sumRowNaturalWidth(n, childCnt, parentMainIsWidth)
		}
		return sumColNaturalHeight(n, childCnt, parentMainIsWidth)
	}

	// Requested axis is the child's cross axis: max children's sizes.
	if parentMainIsWidth {
		return maxColNaturalWidth(n, childCnt)
	}
	return maxRowNaturalHeight(n, childCnt)
}

func intrinsicLeafMainSize(n *render.RenderNode, parentMainIsWidth bool) float64 {
	if n == nil {
		return 0
	}
	if parentMainIsWidth {
		switch {
		case len(n.GlyphAdvances) > 0:
			sum := 0
			for _, advance := range n.GlyphAdvances {
				sum += advance
			}
			return float64(sum)
		case n.Kind == render.KindText && n.Text != "":
			return float64(utf8.RuneCountInString(n.Text) * defaultTextAdvance)
		case n.Kind == render.KindImage && n.ImageWidth > 0:
			return float64(n.ImageWidth)
		}
		return 0
	}
	if n.Kind == render.KindImage && n.ImageHeight > 0 {
		return float64(n.ImageHeight)
	}
	return 0
}

func sumRowNaturalWidth(n *render.RenderNode, childCnt flex.Container, parentMainIsWidth bool) float64 {
	total := 0.0
	count := 0
	for i := range n.Children {
		childIt := flex.ItemFor(&n.Children[i])
		w := naturalChildOuterSize(&n.Children[i], childIt, parentMainIsWidth)
		if w > 0 {
			total += w
			count++
		}
	}
	if count > 1 {
		total += childCnt.Gap * float64(count-1)
	}
	return total + childCnt.Padding[1] + childCnt.Padding[3]
}

func sumColNaturalHeight(n *render.RenderNode, childCnt flex.Container, parentMainIsWidth bool) float64 {
	total := 0.0
	count := 0
	for i := range n.Children {
		childIt := flex.ItemFor(&n.Children[i])
		h := naturalChildOuterSize(&n.Children[i], childIt, parentMainIsWidth)
		if h > 0 {
			total += h
			count++
		}
	}
	if count > 1 {
		total += childCnt.CrossGap * float64(count-1)
	}
	return total + childCnt.Padding[0] + childCnt.Padding[2]
}

func maxColNaturalWidth(n *render.RenderNode, childCnt flex.Container) float64 {
	maxW := 0.0
	for i := range n.Children {
		childIt := flex.ItemFor(&n.Children[i])
		w := naturalChildOuterSize(&n.Children[i], childIt, true)
		if w > maxW {
			maxW = w
		}
	}
	return maxW + childCnt.Padding[1] + childCnt.Padding[3]
}

func maxRowNaturalHeight(n *render.RenderNode, childCnt flex.Container) float64 {
	maxH := 0.0
	for i := range n.Children {
		childIt := flex.ItemFor(&n.Children[i])
		h := naturalChildOuterSize(&n.Children[i], childIt, false)
		if h > maxH {
			maxH = h
		}
	}
	return maxH + childCnt.Padding[0] + childCnt.Padding[2]
}

func naturalChildOuterSize(n *render.RenderNode, item flex.Item, axisIsWidth bool) float64 {
	content := item.Height
	paddingBorder := item.Padding[0] + item.Padding[2] + item.Border[0] + item.Border[2]
	margin := item.Margin[0] + item.Margin[2]
	if axisIsWidth {
		content = item.Width
		paddingBorder = item.Padding[3] + item.Padding[1] + item.Border[3] + item.Border[1]
		margin = item.Margin[3] + item.Margin[1]
	}
	if content == 0 && item.Grow == 0 {
		content = naturalMainSize(n, axisIsWidth)
	}
	return content + paddingBorder + margin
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

	// Auto-size items with no explicit main-axis size and no grow factor.
	// Zero-size flex items in space-between layouts push to the viewport
	// edge; natural-size resolution keeps them within the container.
	// Only the main axis is resolved here; cross-axis zero sizing is
	// handled by AlignItemsStretch in positionCrossAxis.
	mainIsWidth := c.Direction == flex.DirectionRow || c.Direction == flex.DirectionRowReverse
	for i := range items {
		if mainIsWidth && items[i].Width == 0 && items[i].Grow == 0 {
			items[i].Width = naturalMainSize(&n.Children[i], mainIsWidth)
		} else if !mainIsWidth && items[i].Height == 0 && items[i].Grow == 0 {
			items[i].Height = naturalMainSize(&n.Children[i], mainIsWidth)
		}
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
