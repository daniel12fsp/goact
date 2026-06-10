package widgets

import (
	"context"
	"sync"

	"toolkit/core"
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

// TreeView is a generic virtualized tree widget with lazy loading.
// It implements ui.Component for rendering and core.Target for event handling.
// All access to data, expanded, selected, scrollOff is protected by mu.
type TreeView[T any] struct {
	mu        sync.RWMutex
	data      []*TreeNode[T]
	expanded  map[string]bool
	selected  []string
	scrollOff int
	viewportH int
	rowHeight float64

	renderFn func(node TreeNode[T], depth int, expanded bool, isSelected bool) *ui.Node
	loadFn   func(nodeID string, data T) ([]*TreeNode[T], error)

	ctx     context.Context
	cancel  context.CancelFunc
	loading map[string]bool
	onDirty func()
}

// NewTreeView creates a new TreeView.
// renderFn receives the node, depth, expanded state, and selection state.
// loadFn is called lazily when a collapsed node with nil Children is expanded.
// Pass nil for loadFn to disable lazy loading.
func NewTreeView[T any](
	viewportHeight int,
	renderFn func(TreeNode[T], int, bool, bool) *ui.Node,
	loadFn func(string, T) ([]*TreeNode[T], error),
) *TreeView[T] {
	return &TreeView[T]{
		expanded:  make(map[string]bool),
		viewportH: viewportHeight,
		rowHeight: 24,
		renderFn:  renderFn,
		loadFn:    loadFn,
		loading:   make(map[string]bool),
	}
}

// SetData replaces the tree data. Thread-safe.
func (tv *TreeView[T]) SetData(nodes []*TreeNode[T]) {
	tv.mu.Lock()
	tv.data = nodes
	tv.mu.Unlock()
}

// Data returns the current tree data. Thread-safe.
func (tv *TreeView[T]) Data() []*TreeNode[T] {
	tv.mu.RLock()
	defer tv.mu.RUnlock()
	return tv.data
}

// SetExpanded sets expanded state for a node. Thread-safe.
func (tv *TreeView[T]) SetExpanded(nodeID string, expanded bool) {
	tv.mu.Lock()
	tv.expanded[nodeID] = expanded
	tv.mu.Unlock()
}

// IsExpanded returns whether a node is expanded. Thread-safe.
func (tv *TreeView[T]) IsExpanded(nodeID string) bool {
	tv.mu.RLock()
	defer tv.mu.RUnlock()
	return tv.expanded[nodeID]
}

// SetSelected sets the selected IDs. Thread-safe.
func (tv *TreeView[T]) SetSelected(ids []string) {
	tv.mu.Lock()
	tv.selected = ids
	tv.mu.Unlock()
}

// Selected returns the current selection. Thread-safe.
func (tv *TreeView[T]) Selected() []string {
	tv.mu.RLock()
	defer tv.mu.RUnlock()
	out := make([]string, len(tv.selected))
	copy(out, tv.selected)
	return out
}

// SetScrollOffset sets the scroll position. Thread-safe.
func (tv *TreeView[T]) SetScrollOffset(offset int) {
	tv.mu.Lock()
	tv.scrollOff = offset
	tv.mu.Unlock()
}

// GetScrollOffset returns the current scroll position. Thread-safe.
func (tv *TreeView[T]) GetScrollOffset() int {
	tv.mu.RLock()
	defer tv.mu.RUnlock()
	return tv.scrollOff
}

// SetDirtyCallback sets a function called when the tree data changes (e.g. lazy load).
func (tv *TreeView[T]) SetDirtyCallback(fn func()) {
	tv.onDirty = fn
}

// SetViewportHeight updates the viewport height.
func (tv *TreeView[T]) SetViewportHeight(h int) {
	tv.viewportH = h
}

// Mount starts the TreeView context. Implements ui.MountedComponent.
func (tv *TreeView[T]) Mount(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx) //nolint:gosec // cancel stored in tv.cancel, called in Unmount
	tv.ctx = ctx
	tv.cancel = cancel
	return nil
}

// Unmount cancels the TreeView context. Implements ui.MountedComponent.
func (tv *TreeView[T]) Unmount() error {
	if tv.cancel != nil {
		tv.cancel()
	}
	return nil
}

// NodeIdentity returns the tree view identity. Implements core.Target.
func (tv *TreeView[T]) NodeIdentity() string {
	return "tree-view"
}

// HandleEvent handles expand/collapse and selection events from rendered children.
// Implements core.Target.
func (tv *TreeView[T]) HandleEvent(evt core.Event) {
	if evt.Type == core.EventClick {
		action, ok := evt.Data.(core.StringPayload)
		if !ok {
			return
		}
		if len(action) > 7 && action[:7] == "expand:" {
			nodeID := string(action[7:])
			tv.toggleExpand(nodeID)
			return
		}
		if len(action) > 7 && action[:7] == "select:" {
			nodeID := string(action[7:])
			tv.selectNode(nodeID)
			return
		}
	}
	if evt.Type == core.EventScroll {
		if dy, ok := scrollDeltaY(evt.Data); ok {
			if dy > 0 {
				tv.ScrollBy(-1)
			} else if dy < 0 {
				tv.ScrollBy(1)
			}
		}
	}
}

// Render returns the virtualized tree UI node. Implements ui.Component.
func (tv *TreeView[T]) Render(props ui.ComponentProps) *ui.Node {
	tv.mu.RLock()
	flat := tv.flattenLocked()
	offset := tv.scrollOff

	selMap := make(map[string]bool, len(tv.selected))
	for _, id := range tv.selected {
		selMap[id] = true
	}
	tv.mu.RUnlock()

	visibleCount := tv.viewportH / int(tv.rowHeight)
	if visibleCount < 1 {
		visibleCount = 1
	}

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

	content := ui.Col([]ui.Option{
		ui.ItemHeight(visibleHeight),
		ui.Grow(1),
		ui.OnScrollUp(func() { tv.ScrollBy(-1) }),
		ui.OnScrollDown(func() { tv.ScrollBy(1) }),
	}, children...)

	if len(flat) <= visibleCount {
		return content
	}

	return ui.Row([]ui.Option{ui.ItemHeight(visibleHeight)},
		content,
		tv.renderScrollbar(len(flat), visibleCount, offset, visibleHeight),
	)
}

// flattenLocked returns the depth-first flattened visible tree. Caller must hold tv.mu at least RLock.
func (tv *TreeView[T]) flattenLocked() []treeFlatItem[T] {
	var result []treeFlatItem[T]
	tv.flattenRecursiveLocked(tv.data, 0, &result)
	return result
}

func (tv *TreeView[T]) flattenRecursiveLocked(nodes []*TreeNode[T], depth int, result *[]treeFlatItem[T]) {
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

func (tv *TreeView[T]) toggleExpand(nodeID string) {
	tv.mu.Lock()
	tv.expanded[nodeID] = !tv.expanded[nodeID]
	wasExpanded := tv.expanded[nodeID]
	hasLoadFn := tv.loadFn != nil
	hasCtx := tv.ctx != nil
	tv.mu.Unlock()

	// Fire dirty so the tree re-renders with the new expanded state.
	if tv.onDirty != nil {
		tv.onDirty()
	}

	// Check for lazy loading: if now expanded, children are nil, and we have
	// a context (mounted), trigger async load.
	if wasExpanded && hasLoadFn && hasCtx {
		node := tv.findNode(nodeID)
		if node != nil && node.Children == nil {
			tv.loadChildren(nodeID, node.Data)
		}
	}
}

func (tv *TreeView[T]) selectNode(nodeID string) {
	tv.mu.Lock()
	tv.selected = []string{nodeID}
	tv.mu.Unlock()
	// Fire dirty so the tree re-renders with selection highlight.
	if tv.onDirty != nil {
		tv.onDirty()
	}
}

// findNode walks the tree to find a node by ID. Not mutex-protected internally —
// caller should hold appropriate lock if accessing mutable tree data.
func (tv *TreeView[T]) findNode(nodeID string) *TreeNode[T] {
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

func scrollDeltaY(data core.EventPayload) (float64, bool) {
	switch d := data.(type) {
	case core.DragEventData:
		return d.DY, true
	case core.PointerEventData:
		switch d.Button {
		case 4:
			return 1, true
		case 5:
			return -1, true
		default:
			return 0, false
		}
	default:
		return 0, false
	}
}

func (tv *TreeView[T]) renderScrollbar(total, visible, offset int, height float64) *ui.Node {
	thumbHeight := height * float64(visible) / float64(total)
	if thumbHeight < 12 {
		thumbHeight = 12
	}
	if thumbHeight > height {
		thumbHeight = height
	}

	maxOffset := total - visible
	thumbTop := 0.0
	if maxOffset > 0 {
		thumbTop = (height - thumbHeight) * float64(offset) / float64(maxOffset)
	}
	thumbBottom := height - thumbHeight - thumbTop
	if thumbBottom < 0 {
		thumbBottom = 0
	}

	args := []ui.Option{
		ui.ItemWidth(8),
		ui.ItemHeight(height),
		ui.WithStyle(ui.NewStyle(ui.Background(ui.RGBA(15, 23, 42, 120)))),
		ui.WithInstanceKey("tree-view:scrollbar"),
	}
	var children []ui.NodeChild
	if thumbTop > 0 {
		children = append(children, ui.Spacer(ui.ItemHeight(thumbTop)))
	}
	children = append(children, ui.Spacer(
		ui.ItemHeight(thumbHeight),
		ui.WithStyle(ui.NewStyle(ui.Background(ui.RGBA(148, 163, 184, 180)))),
		ui.WithInstanceKey("tree-view:scrollbar-thumb"),
	))
	if thumbBottom > 0 {
		children = append(children, ui.Spacer(ui.ItemHeight(thumbBottom)))
	}
	return ui.Col(args, children...)
}

func (tv *TreeView[T]) loadChildren(nodeID string, data T) {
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
func (tv *TreeView[T]) ScrollBy(delta int) {
	tv.mu.Lock()

	flat := tv.flattenLocked()
	visibleCount := tv.viewportH / int(tv.rowHeight)
	if visibleCount < 1 {
		visibleCount = 1
	}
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
func (tv *TreeView[T]) SelectedID() string {
	tv.mu.RLock()
	defer tv.mu.RUnlock()
	if len(tv.selected) > 0 {
		return tv.selected[0]
	}
	return ""
}

// MoveSelection moves the cursor by delta visible rows and keeps it in view.
func (tv *TreeView[T]) MoveSelection(delta int) {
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

	visibleCount := tv.viewportH / int(tv.rowHeight)
	if visibleCount < 1 {
		visibleCount = 1
	}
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
func (tv *TreeView[T]) Expand(nodeID string) {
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
func (tv *TreeView[T]) Collapse(nodeID string) {
	tv.mu.Lock()
	alreadyCollapsed := !tv.expanded[nodeID]
	tv.expanded[nodeID] = false
	tv.mu.Unlock()

	if !alreadyCollapsed && tv.onDirty != nil {
		tv.onDirty()
	}
}

// TotalLines returns the count of visible items in the flattened tree. Thread-safe.
func (tv *TreeView[T]) TotalLines() int {
	tv.mu.RLock()
	defer tv.mu.RUnlock()
	return len(tv.flattenLocked())
}
