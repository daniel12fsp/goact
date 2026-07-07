package components

import (
	"context"
	"sync"

	"toolkit/flex"
	"toolkit/styles"
	"toolkit/ui"
)

// TreeNode is a single node in the tree data structure.
type TreeNode[T any] struct {
	ID       string
	Data     T
	Children []*TreeNode[T]
}

// treeFlatItem is an entry in the flattened visible tree.
type treeFlatItem[T any] struct {
	node        *TreeNode[T]
	depth       int
	expanded    bool
	hasChildren bool
}

// TreeViewStyles customizes tree view visual regions. Nil fields use defaults.
type TreeViewStyles struct {
	Container *Style
	Scrollbar *Style
}

// TreeViewConfig describes a reusable virtualized tree component.
type TreeViewConfig[T any] struct {
	InstanceKey ui.InstanceKey
	Viewport    flex.Rect
	RowHeight   float64
	RenderFn    func(TreeNode[T], int, bool, bool) *ui.Node
	LoadFn      func(string, T) ([]*TreeNode[T], error)
	Style       TreeViewStyles
	Options     []ui.Option

	// State holds the long-lived TreeView instance. When nil, a new one is created.
	// Pass the state returned by a previous TreeView call to reuse the same instance
	// across frames.
	State *TreeViewState[T]
}

// TreeViewState owns the mutable state and lifecycle of a virtualized tree.
// It implements ui.Component and ui.MountedComponent.
type TreeViewState[T any] struct {
	mu        sync.RWMutex
	data      []*TreeNode[T]
	expanded  map[string]bool
	selected  []string
	scrollOff int
	rowHeight float64
	viewportH float64

	renderFn func(TreeNode[T], int, bool, bool) *ui.Node
	loadFn   func(string, T) ([]*TreeNode[T], error)

	ctx     context.Context
	cancel  context.CancelFunc
	loading map[string]bool
	onDirty func()
}

// TreeView renders a virtualized tree component. On first call with cfg.State == nil,
// it creates a new TreeViewState. On subsequent calls, pass the returned state in cfg.State
// to reuse the same instance.
func TreeView[T any](cfg TreeViewConfig[T]) (*ui.Node, *TreeViewState[T]) {
	var st *TreeViewState[T]
	if cfg.State != nil {
		st = cfg.State
	} else {
		st = newTreeViewState[T](cfg.RenderFn, cfg.LoadFn)
	}
	st.rowHeight = cfg.RowHeight

	node := st.render(cfg.Viewport, cfg.Options, cfg.Style, cfg.InstanceKey)
	return node, st
}

func newTreeViewState[T any](renderFn func(TreeNode[T], int, bool, bool) *ui.Node, loadFn func(string, T) ([]*TreeNode[T], error)) *TreeViewState[T] {
	rowH := 24.0
	return &TreeViewState[T]{
		expanded:  make(map[string]bool),
		rowHeight: rowH,
		renderFn:  renderFn,
		loadFn:    loadFn,
		loading:   make(map[string]bool),
	}
}

// SetData replaces the tree data. Thread-safe.
func (tv *TreeViewState[T]) SetData(nodes []*TreeNode[T]) {
	tv.mu.Lock()
	tv.data = nodes
	tv.mu.Unlock()
}

// Data returns the current tree data. Thread-safe.
func (tv *TreeViewState[T]) Data() []*TreeNode[T] {
	tv.mu.RLock()
	defer tv.mu.RUnlock()
	return tv.data
}

// SetExpanded sets expanded state for a node. Thread-safe.
func (tv *TreeViewState[T]) SetExpanded(nodeID string, expanded bool) {
	tv.mu.Lock()
	tv.expanded[nodeID] = expanded
	tv.mu.Unlock()
}

// IsExpanded returns whether a node is expanded. Thread-safe.
func (tv *TreeViewState[T]) IsExpanded(nodeID string) bool {
	tv.mu.RLock()
	defer tv.mu.RUnlock()
	return tv.expanded[nodeID]
}

// SetSelected sets the selected IDs. Thread-safe.
func (tv *TreeViewState[T]) SetSelected(ids []string) {
	tv.mu.Lock()
	tv.selected = ids
	tv.mu.Unlock()
}

// Selected returns the current selection. Thread-safe.
func (tv *TreeViewState[T]) Selected() []string {
	tv.mu.RLock()
	defer tv.mu.RUnlock()
	out := make([]string, len(tv.selected))
	copy(out, tv.selected)
	return out
}

// ScrollOffset returns the current scroll position. Thread-safe.
func (tv *TreeViewState[T]) ScrollOffset() int {
	tv.mu.RLock()
	defer tv.mu.RUnlock()
	return tv.scrollOff
}

// SetScrollOffset sets the scroll position. Thread-safe.
func (tv *TreeViewState[T]) SetScrollOffset(offset int) {
	tv.mu.Lock()
	tv.scrollOff = offset
	tv.mu.Unlock()
}

// SetDirtyCallback sets a function called when the tree data changes.
func (tv *TreeViewState[T]) SetDirtyCallback(fn func()) {
	tv.onDirty = fn
}

// visibleRows returns the number of visible rows based on the stored viewport height.
func (tv *TreeViewState[T]) visibleRows() int {
	if tv.rowHeight <= 0 {
		return 1
	}
	vpH := int(tv.viewportH)
	if vpH <= 0 {
		return 1
	}
	n := vpH / int(tv.rowHeight)
	if n < 1 {
		return 1
	}
	return n
}

// Mount starts the TreeView context. Implements ui.MountedComponent.
func (tv *TreeViewState[T]) Mount(ctx context.Context) error {
	mountCtx, cancel := context.WithCancel(ctx)
	tv.ctx = mountCtx
	tv.cancel = cancel
	// Propagate parent cancellation so the tree context is canceled when the
	// mount scope ends, even if Unmount is never called. cancel is idempotent.
	context.AfterFunc(ctx, cancel)
	return nil
}

// Unmount cancels the TreeView context. Implements ui.MountedComponent.
func (tv *TreeViewState[T]) Unmount() error {
	if tv.cancel != nil {
		tv.cancel()
	}
	return nil
}

// render produces the UI node for the current state and viewport.
func (tv *TreeViewState[T]) render(viewport flex.Rect, options []ui.Option, treeStyles TreeViewStyles, instanceKey ui.InstanceKey) *ui.Node {
	tv.viewportH = viewport.Height

	tv.mu.RLock()
	flat := tv.flattenLocked()
	offset := tv.scrollOff

	selMap := make(map[string]bool, len(tv.selected))
	for _, id := range tv.selected {
		selMap[id] = true
	}
	tv.mu.RUnlock()

	visibleCount := tv.visibleRows()

	maxOffset := len(flat) - visibleCount
	if maxOffset < 0 {
		maxOffset = 0
	}
	if offset < 0 {
		offset = 0
	}
	if offset > maxOffset {
		offset = maxOffset
	}

	start := offset
	end := start + visibleCount
	if end > len(flat) {
		end = len(flat)
	}

	visibleHeight := float64(visibleCount) * tv.rowHeight

	children := make([]ui.NodeChild, 0, end-start)
	for i := start; i < end; i++ {
		item := flat[i]
		node := tv.renderFn(*item.node, item.depth, item.expanded, selMap[item.node.ID])
		children = append(children, node)
	}

	contentOpts := []ui.Option{
		ui.ItemHeight(visibleHeight),
		ui.Grow(1),
		ui.OnScrollUp(func() { tv.ScrollBy(-1) }),
		ui.OnScrollDown(func() { tv.ScrollBy(1) }),
	}
	content := ui.Col(contentOpts, children...)

	if len(flat) <= visibleCount {
		return content
	}

	resolvedScrollbarTrack, resolvedScrollbarThumb := resolveTreeViewStyles(treeStyles)
	scrollbar := VerticalScrollbar(VerticalScrollbarConfig{
		InstanceKey: joinInstanceKey(instanceKey, "tree-view:scrollbar"),
		Total:       len(flat),
		Visible:     visibleCount,
		Offset:      offset,
		Height:      visibleHeight,
		LineStep:    1,
		Style: VerticalScrollbarStyles{
			Track: &Style{
				Background: &resolvedScrollbarTrack.Background,
				Border:     &resolvedScrollbarTrack.Border,
				Radius:     &resolvedScrollbarTrack.Radius,
			},
			Thumb: &Style{
				Background: &resolvedScrollbarThumb.Background,
				Border:     &resolvedScrollbarThumb.Border,
				Radius:     &resolvedScrollbarThumb.Radius,
			},
		},
		OnOffsetChange: func(next int) {
			tv.mu.Lock()
			changed := tv.scrollOff != next
			tv.scrollOff = next
			tv.mu.Unlock()
			if changed && tv.onDirty != nil {
				tv.onDirty()
			}
		},
	})
	if scrollbar == nil {
		return content
	}

	rowOpts := append([]ui.Option{ui.ItemHeight(visibleHeight)}, options...)
	return ui.Row(rowOpts, content, scrollbar)
}

// flattenLocked returns the depth-first flattened visible tree. Caller must hold tv.mu at least RLock.
func (tv *TreeViewState[T]) flattenLocked() []treeFlatItem[T] {
	var result []treeFlatItem[T]
	tv.flattenRecursiveLocked(tv.data, 0, &result)
	return result
}

func (tv *TreeViewState[T]) flattenRecursiveLocked(nodes []*TreeNode[T], depth int, result *[]treeFlatItem[T]) {
	for _, n := range nodes {
		expanded := tv.expanded[n.ID]
		hasChildren := len(n.Children) > 0
		*result = append(*result, treeFlatItem[T]{
			node:        n,
			depth:       depth,
			expanded:    expanded,
			hasChildren: hasChildren,
		})
		if expanded && n.Children != nil {
			tv.flattenRecursiveLocked(n.Children, depth+1, result)
		}
	}
}

// findNode walks the tree to find a node by ID. Not mutex-protected internally —
// caller should hold appropriate lock if accessing mutable tree data.
func (tv *TreeViewState[T]) findNode(nodeID string) *TreeNode[T] {
	return findNodeInList(tv.data, nodeID)
}

func findNodeInList[T any](nodes []*TreeNode[T], nodeID string) *TreeNode[T] {
	for _, n := range nodes {
		if n.ID == nodeID {
			return n
		}
		if n.Children != nil {
			if found := findNodeInList(n.Children, nodeID); found != nil {
				return found
			}
		}
	}
	return nil
}

func (tv *TreeViewState[T]) loadChildren(nodeID string, data T) {
	tv.loading[nodeID] = true

	go func() {
		children, err := tv.loadFn(nodeID, data)

		if tv.ctx != nil {
			select {
			case <-tv.ctx.Done():
				return
			default:
			}
		}

		delete(tv.loading, nodeID)

		if err != nil {
			return
		}

		tv.mu.Lock()
		updateChildrenInList(tv.data, nodeID, children)
		tv.mu.Unlock()

		if tv.onDirty != nil {
			tv.onDirty()
		}
	}()
}

func updateChildrenInList[T any](nodes []*TreeNode[T], nodeID string, children []*TreeNode[T]) {
	for _, n := range nodes {
		if n.ID == nodeID {
			n.Children = children
			return
		}
		if n.Children != nil {
			updateChildrenInList(n.Children, nodeID, children)
		}
	}
}

// ScrollBy adjusts the scroll offset by delta lines (clamped to valid range).
func (tv *TreeViewState[T]) ScrollBy(delta int) {
	tv.mu.Lock()

	flat := tv.flattenLocked()
	visibleCount := tv.visibleRows()
	maxOff := len(flat) - visibleCount
	if maxOff < 0 {
		maxOff = 0
	}

	newOffset := tv.scrollOff + delta
	if newOffset < 0 {
		newOffset = 0
	}
	if newOffset > maxOff {
		newOffset = maxOff
	}
	changed := tv.scrollOff != newOffset
	tv.scrollOff = newOffset
	tv.mu.Unlock()

	if changed && tv.onDirty != nil {
		tv.onDirty()
	}
}

// SelectedID returns the first selected ID or empty string. Thread-safe.
func (tv *TreeViewState[T]) SelectedID() string {
	tv.mu.RLock()
	defer tv.mu.RUnlock()
	if len(tv.selected) > 0 {
		return tv.selected[0]
	}
	return ""
}

// MoveSelection moves the cursor by delta visible rows and keeps it in view.
func (tv *TreeViewState[T]) MoveSelection(delta int) {
	tv.mu.Lock()
	flat := tv.flattenLocked()
	if len(flat) == 0 {
		tv.mu.Unlock()
		return
	}

	currentID := ""
	if len(tv.selected) > 0 {
		currentID = tv.selected[0]
	}

	idx := 0
	if currentID != "" {
		for i, item := range flat {
			if item.node.ID == currentID {
				idx = i
				break
			}
		}
	}

	newIdx := idx + delta
	if newIdx < 0 {
		newIdx = 0
	}
	if newIdx >= len(flat) {
		newIdx = len(flat) - 1
	}

	newID := flat[newIdx].node.ID
	changed := currentID != newID
	tv.selected = []string{newID}

	visibleCount := tv.visibleRows()
	if newIdx < tv.scrollOff {
		tv.scrollOff = newIdx
	} else if newIdx >= tv.scrollOff+visibleCount {
		tv.scrollOff = newIdx - visibleCount + 1
	}

	tv.mu.Unlock()

	if changed && tv.onDirty != nil {
		tv.onDirty()
	}
}

// Expand marks a node as expanded, triggers lazy load if children are nil,
// and fires the dirty callback. Idempotent — no-op if already expanded.
func (tv *TreeViewState[T]) Expand(nodeID string) {
	tv.mu.Lock()
	alreadyExpanded := tv.expanded[nodeID]
	tv.expanded[nodeID] = true
	hasLoadFn := tv.loadFn != nil
	hasCtx := tv.ctx != nil
	tv.mu.Unlock()

	if tv.onDirty != nil {
		tv.onDirty()
	}

	if !alreadyExpanded && hasLoadFn && hasCtx {
		node := tv.findNode(nodeID)
		if node != nil && node.Children == nil {
			tv.loadChildren(nodeID, node.Data)
		}
	}
}

// Collapse marks a node as collapsed and fires the dirty callback.
// Idempotent — no-op if already collapsed.
func (tv *TreeViewState[T]) Collapse(nodeID string) {
	tv.mu.Lock()
	alreadyCollapsed := !tv.expanded[nodeID]
	tv.expanded[nodeID] = false
	tv.mu.Unlock()

	if !alreadyCollapsed && tv.onDirty != nil {
		tv.onDirty()
	}
}

// TotalLines returns the count of visible items in the flattened tree. Thread-safe.
func (tv *TreeViewState[T]) TotalLines() int {
	tv.mu.RLock()
	defer tv.mu.RUnlock()
	return len(tv.flattenLocked())
}

// resolvedTreeViewStyles contains the resolved scrollbar styles for the tree view.
type resolvedTreeViewStyles struct {
	ScrollbarTrack styles.Descriptor
	ScrollbarThumb styles.Descriptor
}

func resolveTreeViewStyles(custom TreeViewStyles) (track, thumb styles.Descriptor) {
	defaults := defaultTreeViewStyles()
	return resolveStyle(defaults.ScrollbarTrack, custom.Scrollbar), resolveStyle(defaults.ScrollbarThumb, nil)
}

func defaultTreeViewStyles() resolvedTreeViewStyles {
	return resolvedTreeViewStyles{
		ScrollbarTrack: ui.NewStyle(
			ui.Background(ui.RGBA(15, 18, 27, 210)),
			ui.Border(ui.RGBA(71, 85, 105, 90), 1),
			ui.Radius(5),
		),
		ScrollbarThumb: ui.NewStyle(
			ui.Background(ui.RGBA(100, 116, 139, 230)),
			ui.Border(ui.RGBA(148, 163, 184, 240), 1),
			ui.Radius(4),
		),
	}
}

func joinInstanceKey(a, b ui.InstanceKey) ui.InstanceKey {
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	return a + ":" + b
}
