package ui

import (
	"context"
	"fmt"
	"hash/fnv"
	"sync"

	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/styles"
)

// ImageLoader loads pixel data from a source path.
// Returns pixels, width, height, and error.
type ImageLoader func(src string) (pixels []byte, width, height int, err error)

// handlerState holds per-frame handler registration state.
type handlerState struct {
	counter int
	hm      render.HandlerMap
}

func newHandlerState() *handlerState {
	return &handlerState{
		hm: make(render.HandlerMap),
	}
}

// registerHandlerInto registers a typed handler into the per-frame map
// and returns its action ID.
func (hs *handlerState) registerHandlerInto(fn EventHandler) string {
	if fn == nil {
		return ""
	}
	hs.counter++
	id := fmt.Sprintf("ui-handler-%d", hs.counter)
	hs.hm[render.ActionID(id)] = render.HandlerFunc(fn)
	return id
}

// registerVoidHandler registers a func() handler and returns its action ID.
func (hs *handlerState) registerVoidHandler(fn func()) string {
	if fn == nil {
		return ""
	}
	hs.counter++
	id := fmt.Sprintf("ui-handler-%d", hs.counter)
	hs.hm[render.ActionID(id)] = render.HandlerFunc(func(event render.Event) { fn() })
	return id
}

// Convert resolves the tree (renders Components, calls Funcs), mounts
// MountedComponent instances discovered during resolution, and converts
// the result to a render.RenderTree. Mounted components are returned for
// later Unmount by the framework. The HandlerMap is populated during
// conversion and attached to the RenderTree.
//
// When measurer is non-nil, GlyphAdvances are computed for text nodes.
func Convert(root *Node, ctx context.Context, imgLoader ImageLoader, measurer layout.Measurer) (render.RenderTree, []MountedComponent) {
	tracker := &mountTracker{mounted: make(map[MountedComponent]bool)}
	resolved := resolveWithMount(root, ctx, tracker)
	hs := newHandlerState()
	rn := convertNode(resolved, imgLoader, hs, measurer)
	return render.RenderTree{Root: *rn, HandlerMap: hs.hm}, tracker.list()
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
		out.Children = make([]NodeChild, 0, len(n.Children))
		for _, child := range n.Children {
			resolved := resolveChildWithMount(child, ctx, tracker)
			if resolved != nil {
				out.Children = append(out.Children, resolved)
			}
		}
	}

	return out
}

func resolveChildWithMount(child NodeChild, ctx context.Context, tracker *mountTracker) *Node {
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
			return resolveWithMount(n, ctx, tracker)
		}
		return nil

	case componentChild:
		comp := v.comp
		if mc, ok := comp.(MountedComponent); ok {
			if err := tracker.mountOnce(mc, ctx); err != nil {
				return nil
			}
		}
		n := comp.Render(nil)
		if n != nil {
			return resolveWithMount(n, ctx, tracker)
		}
		return nil

	case Func:
		return resolveWithMount(v(), ctx, tracker)

	default:
		return nil
	}
}

func convertNode(n *Node, imgLoader ImageLoader, hs *handlerState, measurer layout.Measurer) *render.RenderNode {
	if n == nil {
		return nil
	}

	rn := &render.RenderNode{
		Kind:        convertKind(n.Kind),
		InstanceKey: render.InstanceKey(n.InstanceKey),
	}

	// Convert children
	if len(n.Children) > 0 {
		parentKey := string(n.InstanceKey)
		rn.Children = make([]render.RenderNode, 0, len(n.Children))
		for i, child := range n.Children {
			if cn, ok := child.(*Node); ok && cn != nil {
				if cn.InstanceKey == "" {
					if parentKey != "" {
						cn.InstanceKey = InstanceKey(fmt.Sprintf("%s:%d", parentKey, i))
					} else {
						cn.InstanceKey = InstanceKey(fmt.Sprintf(":%d", i))
					}
				}
				converted := convertNode(cn, imgLoader, hs, measurer)
				if converted != nil {
					rn.Children = append(rn.Children, *converted)
					if cn.Item != nil {
						convertFlexItem(&rn.Children[len(rn.Children)-1], cn.Item)
					}
				}
			}
		}
	}

	// Convert props-specific data
	convertProps(rn, n, imgLoader, hs, measurer)

	// Convert flex item props if present
	if n.Item != nil {
		convertFlexItem(rn, n.Item)
	}

	return rn
}

func convertProps(rn *render.RenderNode, n *Node, imgLoader ImageLoader, hs *handlerState, measurer layout.Measurer) {
	switch p := n.Props.(type) {
	case *TextProps:
		rn.Text = p.Content
		if measurer != nil {
			if gm, ok := measurer.(interface{ GlyphAdvances(string) []int }); ok {
				rn.GlyphAdvances = gm.GlyphAdvances(p.Content)
			}
		}
		rn.Actions = map[string]render.ActionID{
			"content": render.ActionID(p.Content),
		}
		rn.Style = registerStyle(p.Style)
		rn.HoverStyle = registerStyle(p.Hover)
		rn.PressedStyle = registerStyle(p.Pressed)
		rn.FocusedStyle = registerStyle(p.Focused)
		rn.FocusVisibleStyle = registerStyle(p.FocusVisible)
		rn.ErrorStyle = registerStyle(p.Error)
		rn.SuppressStyleBoxPaint = !stylesPaintBox(p.Style, p.Hover, p.Pressed, p.Focused, p.FocusVisible, p.Error)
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
		rn.SuppressStyleBoxPaint = !stylesPaintBox(p.Style, p.Hover, p.Pressed, p.Focused, p.FocusVisible, p.Error)
		rn.CursorShape = p.Cursor
		rn.TabIndex = p.TabIndex
		rn.AutoFocus = p.AutoFocus
		if p.OnClick != nil {
			id := hs.registerVoidHandler(p.OnClick)
			rn.EventActions = map[string]render.ActionID{
				"click": render.ActionID(id),
			}
		}

	case *ImageProps:
		rn.ImageSource = p.Source
		rn.Actions = map[string]render.ActionID{
			"source": render.ActionID(p.Source),
		}
		rn.Style = registerStyle(p.Style)
		rn.SuppressStyleBoxPaint = !stylesPaintBox(p.Style)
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
		convertInputProps(rn, p, hs)

	case *FlexProps:
		convertFlexContainer(rn, p, hs)

	case *rectProps:
		rn.Style = registerStyle(p.Style)
		rn.SuppressStyleBoxPaint = !stylesPaintBox(p.Style)
		rn.CursorShape = p.Cursor
		entries := []flexHandlerEntry{
			{wrapVoidHandler(p.OnClick), "click"},
			{wrapVoidHandler(p.OnScrollUp), "scroll-up"},
			{wrapVoidHandler(p.OnScrollDown), "scroll-down"},
			{p.OnDrag, "drag"},
			{p.OnDragEnd, "dragend"},
		}
		ea := make(map[string]render.ActionID)
		for _, e := range entries {
			if e.handler == nil {
				continue
			}
			id := hs.registerHandlerInto(e.handler)
			ea[e.key] = render.ActionID(id)
		}
		if len(ea) > 0 {
			rn.EventActions = ea
		}

	case *stackProps:
		// Stack nodes carry no own props; style comes from children.

	case *leafProps:
		rn.Style = registerStyle(p.Style)
		rn.SuppressStyleBoxPaint = !stylesPaintBox(p.Style)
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

func convertInputProps(rn *render.RenderNode, p *InputProps, hs *handlerState) {
	rn.Text = p.Text
	rn.Style = registerStyle(p.Style)
	rn.HoverStyle = registerStyle(p.Hover)
	rn.FocusedStyle = registerStyle(p.Focused)
	rn.FocusVisibleStyle = registerStyle(p.FocusVisible)
	rn.ErrorStyle = registerStyle(p.Error)
	rn.SuppressStyleBoxPaint = !stylesPaintBox(p.Style, p.Hover, p.Focused, p.FocusVisible, p.Error)
	rn.CursorShape = p.Cursor
	rn.TabIndex = p.TabIndex
	rn.AutoFocus = p.AutoFocus
	rn.InputProps = p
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
		id := hs.registerHandlerInto(p.OnChange)
		rn.EventActions = map[string]render.ActionID{
			"change": render.ActionID(id),
		}
	}
}

// flexHandlerEntry maps FlexProps handler fields to their EventActions keys.
type flexHandlerEntry struct {
	handler EventHandler
	key     string
}

func convertFlexContainer(rn *render.RenderNode, p *FlexProps, hs *handlerState) {
	rn.Style = registerStyle(p.Style)
	rn.FocusedStyle = registerStyle(p.Focused)
	rn.FocusVisibleStyle = registerStyle(p.FocusVisible)
	rn.SuppressStyleBoxPaint = !stylesPaintBox(p.Style, p.Focused, p.FocusVisible)
	rn.TabIndex = p.TabIndex
	rn.AutoFocus = p.AutoFocus
	flex.WithContainer(rn,
		flex.WithDirection(p.Direction),
		flex.WithJustifyContent(p.JustifyContent),
		flex.WithAlignItems(p.AlignItems),
		flex.WithAlignContent(p.AlignContent),
		flex.WithWrap(p.Wrap),
		flex.WithGap(p.Gap),
		flex.WithCrossGap(p.CrossGap),
	)

	// Collect all event handlers.
	entries := []flexHandlerEntry{
		{wrapVoidHandler(p.OnClick), "click"},
		{wrapVoidHandler(p.OnScrollUp), "scroll-up"},
		{wrapVoidHandler(p.OnScrollDown), "scroll-down"},
		{p.OnKeyDown, "keydown"},
		{p.OnKeyUp, "keyup"},
		{p.OnFocus, "focus"},
		{p.OnBlur, "blur"},
		{p.OnPointerEnter, "pointerenter"},
		{p.OnPointerLeave, "pointerleave"},
		{p.OnDrag, "drag"},
		{p.OnDragEnd, "dragend"},
		{p.OnClose, "close"},
		{p.OnResize, "resize"},
		{p.OnContextMenu, "contextmenu"},
		{p.OnCompositionStart, "compositionstart"},
		{p.OnCompositionUpdate, "compositionupdate"},
		{p.OnCompositionEnd, "compositionend"},
	}

	hasHandler := false
	ea := make(map[string]render.ActionID)
	for _, e := range entries {
		if e.handler == nil {
			continue
		}
		id := hs.registerHandlerInto(e.handler)
		ea[e.key] = render.ActionID(id)
		hasHandler = true
	}
	if hasHandler {
		rn.EventActions = ea
	}
}

// wrapVoidHandler wraps a func() as EventHandler.
func wrapVoidHandler(fn func()) EventHandler {
	if fn == nil {
		return nil
	}
	return func(event render.Event) { fn() }
}

func convertFlexItem(rn *render.RenderNode, item *flex.Item) {
	flex.WithItem(rn,
		flex.WithItemWidth(item.Width),
		flex.WithItemHeight(item.Height),
		flex.WithItemMinWidth(item.MinWidth),
		flex.WithItemMaxWidth(item.MaxWidth),
		flex.WithItemMinHeight(item.MinHeight),
		flex.WithItemMaxHeight(item.MaxHeight),
		flex.WithItemGrow(item.Grow),
		flex.WithItemShrink(item.Shrink),
		flex.WithItemOrder(item.Order),
	)
	if item.AlignSelf != nil {
		flex.WithItem(rn, flex.WithItemAlignSelf(*item.AlignSelf))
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

func registerStyle(s styles.Descriptor) styles.ID {
	if s.IsZero() {
		return ""
	}
	id := stableStyleID(s)
	styles.DefaultRegistry().RegisterDescriptor(id, s)
	return id
}

func stylesPaintBox(descs ...styles.Descriptor) bool {
	for _, d := range descs {
		if d.Parent != "" || visibleStyleColor(d.Background) || d.Gradient.Enabled || !d.Shadow.IsZero() || (d.Border.Width > 0 && visibleStyleColor(d.Border.Color)) {
			return true
		}
	}
	return false
}

func visibleStyleColor(c styles.Color) bool {
	_, _, _, a := c.RGBA()
	return a > 0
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
