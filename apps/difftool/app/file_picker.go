package app

import (
	"context"
	"os"
	"path/filepath"
	"sync"

	"toolkit/core"
	"toolkit/signal"
	"toolkit/styles"
	"toolkit/ui"
	"toolkit/widgets"
)

// FileInfo holds file metadata for the file picker tree.
type FileInfo struct {
	Name  string
	Path  string
	IsDir bool
}

// FilePicker provides a tree-based file browser for selecting one file or directory.
// It wraps a TreeView and writes the committed selection into a signal.
//
// Two instances with different pathSignal and side values form the left/right
// panes of the difftool.
type FilePicker struct {
	tree       *widgets.TreeView[FileInfo]
	pathSignal *signal.Signal[string]
	side       string
	viewportH  int

	// onKey is an optional callback invoked for every key event.
	// If it returns true, the FilePicker skips its own key handling.
	onKey func(evt core.Event) bool

	// onCommit is called after Enter or file-click changes the committed path.
	onCommit func(path string)

	// Render caching.
	cacheMu      sync.Mutex
	dirtyCount   int
	lastDirty    int
	lastRendered *ui.Node
}

// NewFilePicker creates a new file picker widget.
// side is "L" or "R" for badge rendering.
func NewFilePicker(rootPath string, viewportHeight int, pathSignal *signal.Signal[string], side string) *FilePicker {
	fp := &FilePicker{
		pathSignal: pathSignal,
		side:       side,
		viewportH:  viewportHeight,
	}

	fp.tree = widgets.NewTreeView[FileInfo](
		viewportHeight,
		fp.renderFileNode,
		fp.loadDirectory,
	)

	root := &widgets.TreeNode[FileInfo]{
		ID:   rootPath,
		Data: FileInfo{Name: rootPath, Path: rootPath, IsDir: true},
	}
	fp.tree.SetData([]*widgets.TreeNode[FileInfo]{root})
	fp.tree.SetSelected([]string{rootPath})

	return fp
}

// Mount starts the FilePicker's underlying TreeView. Implements ui.MountedComponent.
func (fp *FilePicker) Mount(ctx context.Context) error {
	return fp.tree.Mount(ctx)
}

// Unmount stops the FilePicker's underlying TreeView. Implements ui.MountedComponent.
func (fp *FilePicker) Unmount() error {
	return fp.tree.Unmount()
}

// SetDirtyCallback wires the TreeView dirty callback so that the parent (Meld)
// is notified when tree data or expansion state changes.
func (fp *FilePicker) SetDirtyCallback(fn func()) {
	fp.tree.SetDirtyCallback(func() {
		fp.MarkDirty()
		if fn != nil {
			fn()
		}
	})
}

// NodeIdentity implements core.Target.
func (fp *FilePicker) NodeIdentity() string {
	return "file-picker-" + fp.side
}

// HandleEvent implements core.Target.
func (fp *FilePicker) HandleEvent(evt core.Event) {
	// Give parent (Meld) a chance to intercept before local handling.
	if fp.onKey != nil && fp.onKey(evt) {
		return
	}

	switch evt.Type {
	case core.EventKeyDown:
		data, ok := evt.Data.(core.KeyEventData)
		if !ok {
			return
		}
		switch data.Key {
		case keyArrowUp:
			fp.MoveSelection(-1)
		case keyArrowDown:
			fp.MoveSelection(1)
		case "ArrowLeft":
			fp.Collapse()
		case "ArrowRight":
			fp.Expand()
		case "Enter":
			fp.handleEnter()
		default:
			fp.tree.HandleEvent(evt)
		}
	case core.EventClick:
		fp.tree.HandleEvent(evt)
	case core.EventScroll:
		fp.tree.HandleEvent(evt)
	default:
	}
}

// SetOnKey sets the key interception callback.
func (fp *FilePicker) SetOnKey(fn func(evt core.Event) bool) {
	fp.onKey = fn
}

// SetOnCommit sets the callback fired after the committed path changes.
func (fp *FilePicker) SetOnCommit(fn func(path string)) {
	fp.onCommit = fn
}

// Tree returns the underlying TreeView.
func (fp *FilePicker) Tree() *widgets.TreeView[FileInfo] {
	return fp.tree
}

// SelectedID returns the first selected (cursor) node ID.
func (fp *FilePicker) SelectedID() string {
	return fp.tree.SelectedID()
}

// SelectedPath resolves the selected (cursor) node to its filesystem path.
func (fp *FilePicker) SelectedPath() string {
	id := fp.tree.SelectedID()
	if id == "" {
		return ""
	}
	node := fp.findNode(id)
	if node == nil {
		return ""
	}
	return node.Data.Path
}

// SetViewportHeight updates the viewport height.
func (fp *FilePicker) SetViewportHeight(h int) {
	fp.viewportH = h
	fp.tree.SetViewportHeight(h)
}

// ScrollBy adjusts the tree scroll offset.
func (fp *FilePicker) ScrollBy(delta int) {
	fp.tree.ScrollBy(delta)
}

// MoveSelection moves the cursor through visible tree rows.
func (fp *FilePicker) MoveSelection(delta int) {
	fp.tree.MoveSelection(delta)
}

// Expand expands the currently selected (cursor) node if it is a directory.
func (fp *FilePicker) Expand() {
	id := fp.tree.SelectedID()
	if id == "" {
		return
	}
	node := fp.findNode(id)
	if node == nil || !node.Data.IsDir {
		return
	}
	fp.tree.Expand(id)
	fp.MarkDirty()
}

// Collapse collapses the currently selected (cursor) node if it is a directory.
func (fp *FilePicker) Collapse() {
	id := fp.tree.SelectedID()
	if id == "" {
		return
	}
	node := fp.findNode(id)
	if node == nil || !node.Data.IsDir {
		return
	}
	fp.tree.Collapse(id)
	fp.MarkDirty()
}

// MarkDirty increments the dirty counter so that render caching is invalidated.
// Call when external state changes that affect rendering (e.g. pathSignal changed).
func (fp *FilePicker) MarkDirty() {
	fp.cacheMu.Lock()
	fp.dirtyCount++
	fp.cacheMu.Unlock()
}

// Render returns the file picker UI tree with render caching.
// Implements ui.Component.
func (fp *FilePicker) Render(_ any) *ui.Node {
	fp.cacheMu.Lock()
	defer fp.cacheMu.Unlock()

	if fp.lastRendered != nil && fp.dirtyCount == fp.lastDirty {
		return fp.lastRendered
	}
	fp.lastDirty = fp.dirtyCount
	fp.lastRendered = fp.tree.Render(nil)
	return fp.lastRendered
}

// handleEnter toggles the committed selection for the current cursor row.
func (fp *FilePicker) handleEnter() {
	id := fp.tree.SelectedID()
	if id == "" {
		return
	}
	node := fp.findNode(id)
	if node == nil {
		return
	}
	fp.commitPath(node.Data.Path)
}

func (fp *FilePicker) commitPath(path string) {
	committed := fp.pathSignal.Get()
	newPath := path
	if path == committed {
		newPath = ""
	}
	fp.pathSignal.Set(newPath)
	fp.MarkDirty()
	if fp.onCommit != nil {
		fp.onCommit(newPath)
	}
}

// renderFileNode renders a single tree row.
// It shows:
//   - [selected] when the node matches the side's committed signal value
//   - [+] / [-] prefix for expandable directories
//   - Blue highlight when this is the cursor-selected row
//   - Dimmed highlight when this row is committed but cursor is elsewhere
func (fp *FilePicker) renderFileNode(node widgets.TreeNode[FileInfo], depth int, expanded, isSelected bool) *ui.Node {
	committedPath := fp.pathSignal.Get()
	isCommitted := node.Data.Path == committedPath

	indent := float64(depth * 16)

	selectedPrefix := ""
	if isCommitted {
		selectedPrefix = "[selected] "
	}

	// Expand/collapse prefix for directories.
	expandPrefix := ""
	if node.Data.IsDir {
		if expanded {
			expandPrefix = "[-] "
		} else {
			expandPrefix = "[+] "
		}
	} else {
		expandPrefix = "    "
	}

	name := node.Data.Name
	label := selectedPrefix + expandPrefix + name

	// Background colors.
	var bg styles.Color
	switch {
	case isSelected:
		bg = ui.RGBA(37, 99, 235, 80) // Cursor highlight.
	case isCommitted:
		bg = ui.RGBA(37, 99, 235, 40) // Dimmer committed highlight.
	default:
		bg = ui.RGBA(15, 23, 42, 60)
	}

	// Text color: dim for unfocused committed, normal otherwise.
	fg := ui.RGB(226, 232, 240)
	if isCommitted && !isSelected {
		fg = ui.RGB(148, 163, 184)
	}

	row := ui.Row(
		ui.WithStyle(ui.NewStyle(
			ui.Background(bg),
			ui.Padding(2),
		)),
		ui.ItemHeight(24),
		ui.Spacer(ui.ItemWidth(indent)),
		ui.Text(label,
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(fg),
				ui.FontSize(13),
			)),
		),
		ui.OnClick(func() {
			fp.tree.HandleEvent(core.Event{
				Type: core.EventClick,
				Data: "select:" + node.ID,
			})
			if node.Data.IsDir {
				if fp.tree.IsExpanded(node.ID) {
					fp.tree.Collapse(node.ID)
				} else {
					fp.tree.Expand(node.ID)
				}
				fp.MarkDirty()
				return
			}
			fp.commitPath(node.Data.Path)
		}),
	)

	return row
}

// loadDirectory reads directory contents for lazy tree loading.
// On partial read errors (e.g. permission denied on some entries),
// returns the entries successfully read. Only returns an error when
// the directory itself cannot be opened at all.
func (fp *FilePicker) loadDirectory(nodeID string, info FileInfo) ([]*widgets.TreeNode[FileInfo], error) {
	entries, err := os.ReadDir(info.Path)
	if err != nil && len(entries) == 0 {
		return nil, err
	}

	nodes := make([]*widgets.TreeNode[FileInfo], 0, len(entries))
	for _, e := range entries {
		fullPath := filepath.Join(info.Path, e.Name())
		isDir := e.IsDir()
		var childNodes []*widgets.TreeNode[FileInfo]
		if !isDir {
			childNodes = []*widgets.TreeNode[FileInfo]{} // empty slice = leaf, no lazy load
		}
		nodes = append(nodes, &widgets.TreeNode[FileInfo]{
			ID:       fullPath,
			Data:     FileInfo{Name: e.Name(), Path: fullPath, IsDir: isDir},
			Children: childNodes, // non-nil for leaves prevents lazy load attempts
		})
	}
	return nodes, nil
}

func (fp *FilePicker) findNode(nodeID string) *widgets.TreeNode[FileInfo] {
	return findNodeByID(fp.tree.Data(), nodeID)
}

func findNodeByID(nodes []*widgets.TreeNode[FileInfo], nodeID string) *widgets.TreeNode[FileInfo] {
	for _, n := range nodes {
		if n.ID == nodeID {
			return n
		}
		if n.Children != nil {
			if found := findNodeByID(n.Children, nodeID); found != nil {
				return found
			}
		}
	}
	return nil
}
