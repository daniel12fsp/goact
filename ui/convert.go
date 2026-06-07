package ui

import (
	"context"
	"fmt"
	"hash/fnv"
	"sync"

	"toolkit/flex"
	"toolkit/render"
	"toolkit/styles"
)

// ImageLoader loads pixel data from a source path.
// Returns pixels, width, height, and error.
type ImageLoader func(src string) (pixels []byte, width, height int, err error)

// Convert resolves the tree (renders Components, calls Funcs), mounts
// any MountedComponent instances discovered during resolution, and converts
// the result to a render.RenderTree. Mounted components are returned for
// later Unmount by the framework.
func Convert(root *Node, ctx context.Context, imgLoader ImageLoader) (render.RenderTree, []MountedComponent) {
	tracker := &mountTracker{mounted: make(map[MountedComponent]bool)}
	resolved := resolveWithMount(root, ctx, tracker)
	rn := convertNode(resolved, imgLoader)
	return render.RenderTree{Root: *rn}, tracker.list()
}

type mountTracker struct {
	mu      sync.Mutex
	mounted map[MountedComponent]bool
	order   []MountedComponent
}

func (t *mountTracker) mountOnce(c MountedComponent, ctx context.Context) error {
	t.mu.Lock()
	if t.mounted[c] {
		t.mu.Unlock()
		return nil
	}
	t.mounted[c] = true
	t.order = append(t.order, c)
	t.mu.Unlock()
	return c.Mount(ctx)
}

func (t *mountTracker) list() []MountedComponent {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]MountedComponent, len(t.order))
	copy(out, t.order)
	return out
}

// resolveWithMount walks the node tree, rendering Components and Funcs,
// and mounts any MountedComponent instances on first encounter.
func resolveWithMount(n *Node, ctx context.Context, tracker *mountTracker) *Node {
	if n == nil {
		return nil
	}

	out := &Node{
		Kind:        n.Kind,
		Props:       n.Props,
		Item:        n.Item,
		InstanceKey: n.InstanceKey,
	}

	if len(n.Children) > 0 {
		out.Children = make([]any, 0, len(n.Children))
		for _, child := range n.Children {
			resolved := resolveChildWithMount(child, ctx, tracker)
			if resolved != nil {
				out.Children = append(out.Children, resolved)
			}
		}
	}

	return out
}

func resolveChildWithMount(child any, ctx context.Context, tracker *mountTracker) *Node {
	switch v := child.(type) {
	case *Node:
		return resolveWithMount(v, ctx, tracker)

	case Component:
		if mc, ok := v.(MountedComponent); ok {
			if err := tracker.mountOnce(mc, ctx); err != nil {
				return nil
			}
		}
		n := v.Render(nil)
		if n != nil {
			if ident, ok := v.(interface{ NodeIdentity() string }); ok {
				n.InstanceKey = InstanceKey(ident.NodeIdentity())
			}
			return resolveWithMount(n, ctx, tracker)
		}
		return nil

	case Func:
		return resolveWithMount(v(), ctx, tracker)

	default:
		return nil
	}
}

func convertNode(n *Node, imgLoader ImageLoader) *render.RenderNode {
	if n == nil {
		return nil
	}

	rn := &render.RenderNode{
		Kind:        convertKind(n.Kind),
		InstanceKey: render.InstanceKey(n.InstanceKey),
	}

	// Convert children
	if len(n.Children) > 0 {
		rn.Children = make([]render.RenderNode, 0, len(n.Children))
		for _, child := range n.Children {
			if cn, ok := child.(*Node); ok && cn != nil {
				converted := convertNode(cn, imgLoader)
				if converted != nil {
					rn.Children = append(rn.Children, *converted)
					// flex item metadata is keyed by *RenderNode. Re-attach it to the
					// actual slice element used by layout, not only to the temporary
					// converted pointer that was copied into Children.
					if cn.Item != nil {
						convertFlexItem(&rn.Children[len(rn.Children)-1], cn.Item)
					}
				}
			}
		}
	}

	// Convert props-specific data
	convertProps(rn, n, imgLoader)

	// Convert flex item props if present
	if n.Item != nil {
		convertFlexItem(rn, n.Item)
	}

	return rn
}

func convertProps(rn *render.RenderNode, n *Node, imgLoader ImageLoader) {
	switch p := n.Props.(type) {
	case *TextProps:
		rn.Text = p.Content
		rn.Actions = map[string]render.ActionID{
			"content": render.ActionID(p.Content),
		}
		rn.Style = registerStyle(p.Style)
		rn.HoverStyle = registerStyle(p.Hover)
		rn.PressedStyle = registerStyle(p.Pressed)
		rn.FocusedStyle = registerStyle(p.Focused)
		rn.FocusVisibleStyle = registerStyle(p.FocusVisible)
		rn.ErrorStyle = registerStyle(p.Error)
		rn.CursorShape = p.Cursor

	case *ButtonProps:
		rn.Text = p.Label
		rn.Alignment = p.Alignment
		rn.Actions = map[string]render.ActionID{
			"label": render.ActionID(p.Label),
		}
		rn.Style = registerStyle(p.Style)
		rn.HoverStyle = registerStyle(p.Hover)
		rn.PressedStyle = registerStyle(p.Pressed)
		rn.FocusedStyle = registerStyle(p.Focused)
		rn.FocusVisibleStyle = registerStyle(p.FocusVisible)
		rn.ErrorStyle = registerStyle(p.Error)
		rn.CursorShape = p.Cursor
		rn.TabIndex = p.TabIndex
		rn.AutoFocus = p.AutoFocus
		if p.OnClick != nil {
			rn.EventActions = map[string]render.ActionID{
				"click": render.ActionID(registerHandler(p.OnClick)),
			}
		}

	case *ImageProps:
		rn.ImageSource = p.Source
		rn.Actions = map[string]render.ActionID{
			"source": render.ActionID(p.Source),
		}
		rn.Style = registerStyle(p.Style)
		if p.Pixels == nil && imgLoader != nil {
			if pixels, iw, ih, err := imgLoader(p.Source); err == nil {
				p.Pixels = pixels
				p.ImgWidth = iw
				p.ImgHeight = ih
			}
		}
		rn.ImagePixels = tintImagePixels(p.Pixels, p.Style.Foreground)
		rn.ImageWidth = p.ImgWidth
		rn.ImageHeight = p.ImgHeight

	case *InputProps:
		convertInputProps(rn, p)

	case *FlexProps:
		convertFlexContainer(rn, p)

	case *rectProps:
		rn.Style = registerStyle(p.Style)
		if p.OnClick != nil {
			rn.EventActions = map[string]render.ActionID{
				"click": render.ActionID(registerHandler(p.OnClick)),
			}
		}

	case *stackProps:
		// Stack nodes carry no own props; style comes from children.

	case *leafProps:
		rn.Style = registerStyle(p.Style)
	}
}

func tintImagePixels(pixels []byte, fg styles.Color) []byte {
	if len(pixels) == 0 {
		return pixels
	}
	r, g, b, a := fg.RGBA()
	if a == 0 {
		return pixels
	}

	tinted := make([]byte, len(pixels))
	copy(tinted, pixels)
	for i := 0; i+3 < len(tinted); i += 4 {
		srcA := tinted[i+3]
		if srcA == 0 {
			continue
		}
		tinted[i+0] = r
		tinted[i+1] = g
		tinted[i+2] = b
		tinted[i+3] = uint8(uint32(srcA) * uint32(a) / 255)
	}
	return tinted
}

func convertInputProps(rn *render.RenderNode, p *InputProps) {
	rn.Text = p.Text
	rn.Style = registerStyle(p.Style)
	rn.HoverStyle = registerStyle(p.Hover)
	rn.FocusedStyle = registerStyle(p.Focused)
	rn.FocusVisibleStyle = registerStyle(p.FocusVisible)
	rn.ErrorStyle = registerStyle(p.Error)
	rn.CursorShape = p.Cursor
	rn.TabIndex = p.TabIndex
	rn.AutoFocus = p.AutoFocus
	rn.InputProps = p
	rn.InputBinding = p
	if p.Binding != nil {
		rn.InputBinding = p.Binding
	}
	rn.FocusVisibleOnPointer = true
	rn.Actions = map[string]render.ActionID{
		"content": render.ActionID(p.Text),
	}
	if p.Placeholder != "" {
		if rn.Actions == nil {
			rn.Actions = make(map[string]render.ActionID)
		}
		rn.Actions["placeholder"] = render.ActionID(p.Placeholder)
	}
	rn.CursorPos = p.CursorPos
	rn.SelectionStart = p.SelectionStart
	rn.SelectionEnd = p.SelectionEnd
	rn.Placeholder = p.Placeholder
	rn.ScrollOffset = p.ScrollOffset
	rn.Alignment = p.Alignment
	rn.GlyphAdvances = p.GlyphAdvances
	rn.OverflowIndicatorLeftStyle = registerStyle(p.OverflowLeftStyle)
	rn.OverflowIndicatorRightStyle = registerStyle(p.OverflowRightStyle)
	if p.OnChange != nil {
		rn.EventActions = map[string]render.ActionID{
			"change": render.ActionID(registerHandler(func() {})),
		}
	}
}

func convertFlexContainer(rn *render.RenderNode, p *FlexProps) {
	rn.Style = registerStyle(p.Style)
	rn.FocusedStyle = registerStyle(p.Focused)
	rn.FocusVisibleStyle = registerStyle(p.FocusVisible)
	rn.TabIndex = p.TabIndex
	rn.AutoFocus = p.AutoFocus
	c := flex.Container{
		Direction:      convertDirection(p.Direction),
		JustifyContent: convertJustify(p.JustifyContent),
		AlignItems:     convertAlign(p.AlignItems),
		AlignContent:   convertAlignContent(p.AlignContent),
		Wrap:           convertWrap(p.Wrap),
		Gap:            p.Gap,
		CrossGap:       p.CrossGap,
		Padding:        p.Padding,
		Margin:         p.Margin,
	}
	flex.WithContainer(rn,
		flex.WithDirection(c.Direction),
		flex.WithJustifyContent(c.JustifyContent),
		flex.WithAlignItems(c.AlignItems),
		flex.WithAlignContent(c.AlignContent),
		flex.WithWrap(c.Wrap),
		flex.WithGap(c.Gap),
		flex.WithCrossGap(c.CrossGap),
	)
	if p.OnClick != nil || p.OnScrollUp != nil || p.OnScrollDown != nil {
		rn.EventActions = make(map[string]render.ActionID)
	}
	if p.OnClick != nil {
		rn.EventActions["click"] = render.ActionID(registerHandler(p.OnClick))
	}
	if p.OnScrollUp != nil {
		rn.EventActions["scroll-up"] = render.ActionID(registerHandler(p.OnScrollUp))
	}
	if p.OnScrollDown != nil {
		rn.EventActions["scroll-down"] = render.ActionID(registerHandler(p.OnScrollDown))
	}
}

func convertDirection(d Direction) flex.Direction {
	switch d {
	case DirectionRow:
		return flex.DirectionRow
	case DirectionColumn:
		return flex.DirectionColumn
	case DirectionRowReverse:
		return flex.DirectionRowReverse
	case DirectionColumnReverse:
		return flex.DirectionColumnReverse
	default:
		return flex.DirectionRow
	}
}

func convertJustify(j Justify) flex.Justify {
	switch j {
	case JustifyFlexStart:
		return flex.JustifyFlexStart
	case JustifyFlexEnd:
		return flex.JustifyFlexEnd
	case JustifyCenter:
		return flex.JustifyCenter
	case JustifySpaceBetween:
		return flex.JustifySpaceBetween
	case JustifySpaceAround:
		return flex.JustifySpaceAround
	case JustifySpaceEvenly:
		return flex.JustifySpaceEvenly
	default:
		return flex.JustifyFlexStart
	}
}

func convertAlign(a Align) flex.AlignItems {
	switch a {
	case AlignFlexStart:
		return flex.AlignItemsFlexStart
	case AlignFlexEnd:
		return flex.AlignItemsFlexEnd
	case AlignCenter:
		return flex.AlignItemsCenter
	case AlignStretch:
		return flex.AlignItemsStretch
	case AlignBaseline:
		return flex.AlignItemsBaseline
	default:
		return flex.AlignItemsStretch
	}
}

func convertAlignContent(a Align) flex.AlignContent {
	switch a {
	case AlignFlexStart:
		return flex.AlignContentFlexStart
	case AlignFlexEnd:
		return flex.AlignContentFlexEnd
	case AlignCenter:
		return flex.AlignContentCenter
	default:
		return flex.AlignContentStretch
	}
}

func convertWrap(w Wrap) flex.Wrap {
	switch w {
	case WrapNoWrap:
		return flex.WrapNoWrap
	case WrapWrap:
		return flex.WrapWrap
	case WrapReverse:
		return flex.WrapReverse
	default:
		return flex.WrapNoWrap
	}
}

func convertFlexItem(rn *render.RenderNode, item *FlexItemProps) {
	it := flex.Item{
		Width:     item.Width,
		Height:    item.Height,
		MinWidth:  item.MinWidth,
		MaxWidth:  item.MaxWidth,
		MinHeight: item.MinHeight,
		MaxHeight: item.MaxHeight,
		Grow:      item.Grow,
		Shrink:    item.Shrink,
		Order:     item.Order,
		Padding:   item.Padding,
		Border:    item.Border,
		Margin:    item.Margin,
	}
	if item.AlignSelf != nil {
		as := convertAlignSelf(*item.AlignSelf)
		it.AlignSelf = &as
	}
	flex.WithItem(rn,
		flex.WithItemWidth(it.Width),
		flex.WithItemHeight(it.Height),
		flex.WithItemMinWidth(it.MinWidth),
		flex.WithItemMaxWidth(it.MaxWidth),
		flex.WithItemMinHeight(it.MinHeight),
		flex.WithItemMaxHeight(it.MaxHeight),
		flex.WithItemGrow(it.Grow),
		flex.WithItemShrink(it.Shrink),
		flex.WithItemOrder(it.Order),
	)
	if it.AlignSelf != nil {
		flex.WithItem(rn, flex.WithItemAlignSelf(*it.AlignSelf))
	}
}

func convertAlignSelf(a Align) flex.AlignSelf {
	switch a {
	case AlignFlexStart:
		return flex.AlignSelfFlexStart
	case AlignFlexEnd:
		return flex.AlignSelfFlexEnd
	case AlignCenter:
		return flex.AlignSelfCenter
	case AlignStretch:
		return flex.AlignSelfStretch
	case AlignBaseline:
		return flex.AlignSelfBaseline
	default:
		return flex.AlignSelfAuto
	}
}

func convertKind(k Kind) render.Kind {
	switch k {
	case KindView:
		return render.KindView
	case KindText:
		return render.KindText
	case KindImage:
		return render.KindImage
	case KindStack:
		return render.KindStack
	case KindRow:
		return flex.KindRow
	case KindCol:
		return flex.KindCol
	case KindButton:
		return render.Kind(200)
	case KindInputField:
		return render.Kind(201)
	case KindRect:
		return render.Kind(202)
	case KindSeparator:
		return render.Kind(203)
	case KindSpacer:
		return render.Kind(204)
	default:
		return render.KindUnknown
	}
}

var (
	handlerMu      sync.Mutex
	handlerByID    = make(map[string]func())
	handlerCounter int
)

func registerHandler(fn func()) string {
	if fn == nil {
		return ""
	}
	handlerMu.Lock()
	defer handlerMu.Unlock()
	handlerCounter++
	id := fmt.Sprintf("ui-handler-%d", handlerCounter)
	handlerByID[id] = fn
	return id
}

// LookupHandler returns the handler function for the given action ID.
func LookupHandler(id string) func() {
	handlerMu.Lock()
	defer handlerMu.Unlock()
	return handlerByID[id]
}

func registerStyle(s styles.Descriptor) styles.ID {
	if s == (styles.Descriptor{}) {
		return ""
	}
	id := stableStyleID(s)
	styles.DefaultRegistry().RegisterDescriptor(id, s)
	return id
}

func stableStyleID(s styles.Descriptor) styles.ID {
	h := fnv.New64a()
	// Hash write never fails on fnv hasher.
	if _, err := fmt.Fprintf(h, "%v|%v|%f|%f|%f|%v|%v|%v|%f|%v|%v|%s|%f|%d|%d|%s",
		s.Background, s.Foreground, s.Opacity, s.Width, s.Height,
		s.Padding, s.Margin, s.Border, s.Radius,
		s.Gradient, s.Shadow, s.FontFamily, s.FontSize,
		s.FontWeight, s.FontStyle, s.Parent); err != nil {
		_ = err // unreachable: hash.Write never fails
	}
	return styles.ID(fmt.Sprintf("ui-%x", h.Sum64()))
}
