package flex

import (
	"sync"

	"toolkit/render"
)

// Flex container/item kind constants. These extend render.Kind with flex-specific
// node types so consumers can distinguish Row from Col without inspecting metadata.
const (
	KindRow render.Kind = 100 + iota
	KindCol
)

var (
	mu                  sync.RWMutex
	container           = make(map[*render.RenderNode]Container)
	containerByChildren = make(map[childrenKey]Container)
	itemStore           = make(map[*render.RenderNode]Item)
)

type childrenKey struct {
	first  *render.RenderNode
	length int
	kind   render.Kind
}

func keyForChildren(n *render.RenderNode) (childrenKey, bool) {
	if n == nil || len(n.Children) == 0 {
		return childrenKey{}, false
	}
	return childrenKey{first: &n.Children[0], length: len(n.Children), kind: n.Kind}, true
}

func recordContainer(n *render.RenderNode, c Container) {
	container[n] = c
	if key, ok := keyForChildren(n); ok {
		containerByChildren[key] = c
	}
}

// ContainerFor returns the flex Container metadata stored for n, or the zero value.
// Metadata is keyed both by node pointer and by the node's children backing array
// so value-returned RenderNode copies still keep their flex container contract.
func ContainerFor(n *render.RenderNode) Container {
	mu.RLock()
	defer mu.RUnlock()
	if c, ok := container[n]; ok {
		return c
	}
	if key, ok := keyForChildren(n); ok {
		return containerByChildren[key]
	}
	return Container{}
}

// ItemFor returns the flex Item metadata stored for n, or the zero value.
func ItemFor(n *render.RenderNode) Item {
	mu.RLock()
	defer mu.RUnlock()
	return itemStore[n]
}

// ClearFrame clears all per-frame flex metadata maps. Call once per frame
// before tree conversion so that stale render nodes from prior frames are
// released for garbage collection.
func ClearFrame() {
	mu.Lock()
	container = make(map[*render.RenderNode]Container)
	containerByChildren = make(map[childrenKey]Container)
	itemStore = make(map[*render.RenderNode]Item)
	mu.Unlock()
}

// WithContainer records a flex Container configuration on the given render node.
// opts are applied to a default Container (DirectionRow / stretch / flex-start).
func WithContainer(n *render.RenderNode, opts ...ContainerOption) {
	c := NewContainer(opts...)
	mu.Lock()
	recordContainer(n, c)
	mu.Unlock()
}

// WithItem records a flex Item configuration on the given render node.
func WithItem(n *render.RenderNode, opts ...ItemOption) {
	it := NewItem(opts...)
	mu.Lock()
	itemStore[n] = it
	mu.Unlock()
}

// Row creates a flex row container render node.
// Nil entries in children are silently filtered out.
//
// Deprecated: use NewRow() with Child wrappers for the canonical API.
func Row(children ...*render.RenderNode) *render.RenderNode {
	return newNode(KindRow, children...)
}

// Col creates a flex column container render node.
// Nil entries in children are silently filtered out.
//
// Deprecated: use NewCol() with Child wrappers for the canonical API.
func Col(children ...*render.RenderNode) *render.RenderNode {
	return newNode(KindCol, children...)
}

func newNode(kind render.Kind, children ...*render.RenderNode) *render.RenderNode {
	filtered := make([]render.RenderNode, 0, len(children))
	sources := make([]*render.RenderNode, 0, len(children))
	for _, c := range children {
		if c != nil {
			filtered = append(filtered, cloneNode(c))
			sources = append(sources, c)
		}
	}
	if len(filtered) == 0 {
		filtered = nil
	}
	for i, src := range sources {
		cloneFlexMetadataTree(src, &filtered[i])
	}
	return &render.RenderNode{
		Kind:     kind,
		Children: filtered,
	}
}

func cloneNode(src *render.RenderNode) render.RenderNode {
	cp := *src
	if len(src.Children) > 0 {
		cp.Children = make([]render.RenderNode, len(src.Children))
		for i := range src.Children {
			cp.Children[i] = cloneNode(&src.Children[i])
		}
	}
	return cp
}

func cloneFlexMetadataTree(src, dst *render.RenderNode) {
	mu.RLock()
	c, hasContainer := container[src]
	if !hasContainer {
		if key, ok := keyForChildren(src); ok {
			c, hasContainer = containerByChildren[key]
		}
	}
	it, hasItem := itemStore[src]
	mu.RUnlock()

	mu.Lock()
	if hasContainer {
		recordContainer(dst, c)
	}
	if hasItem {
		itemStore[dst] = it
	}
	mu.Unlock()

	for i := range src.Children {
		cloneFlexMetadataTree(&src.Children[i], &dst.Children[i])
	}
}

// Must panics with err if err != nil, otherwise returns n.
// Useful for static first-party layouts and tests where invalid config should fail fast.
func Must(n *render.RenderNode, err error) *render.RenderNode {
	if err != nil {
		panic(err)
	}
	return n
}

// --- ItemOption ---

// ItemOption is a functional option for configuring an Item.
type ItemOption func(*Item)

// NewItem creates an Item with the given options and HTML-matching defaults:
// flex-shrink defaults to 1 (HTML default), grow to 0, order to 0.
func NewItem(opts ...ItemOption) Item {
	it := Item{Shrink: 1}
	for _, o := range opts {
		o(&it)
	}
	return it
}

// WithItemWidth sets the preferred width of a flex item.
func WithItemWidth(w float64) ItemOption {
	return func(it *Item) { it.Width = w }
}

// WithItemHeight sets the preferred height of a flex item.
func WithItemHeight(h float64) ItemOption {
	return func(it *Item) { it.Height = h }
}

// WithItemMinWidth sets the minimum width of a flex item.
func WithItemMinWidth(w float64) ItemOption {
	return func(it *Item) { it.MinWidth = w }
}

// WithItemMaxWidth sets the maximum width of a flex item.
func WithItemMaxWidth(w float64) ItemOption {
	return func(it *Item) { it.MaxWidth = w }
}

// WithItemMinHeight sets the minimum height of a flex item.
func WithItemMinHeight(h float64) ItemOption {
	return func(it *Item) { it.MinHeight = h }
}

// WithItemMaxHeight sets the maximum height of a flex item.
func WithItemMaxHeight(h float64) ItemOption {
	return func(it *Item) { it.MaxHeight = h }
}

// WithItemGrow sets the flex grow factor of a flex item.
func WithItemGrow(g float64) ItemOption {
	return func(it *Item) { it.Grow = g }
}

// WithItemShrink sets the flex shrink factor of a flex item.
func WithItemShrink(s float64) ItemOption {
	return func(it *Item) { it.Shrink = s }
}

// WithItemAlignSelf sets the align-self override of a flex item.
func WithItemAlignSelf(a AlignSelf) ItemOption {
	return func(it *Item) { it.AlignSelf = &a }
}

// WithItemOrder sets the CSS order of a flex item.
func WithItemOrder(o int) ItemOption {
	return func(it *Item) { it.Order = o }
}
