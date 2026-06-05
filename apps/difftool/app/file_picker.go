package app

import (
	"os"
	"path/filepath"

	"toolkit/core"
	"toolkit/ui"
	"toolkit/widgets"
)

// FileInfo holds file metadata for the file picker tree.
type FileInfo struct {
	Name  string
	Path  string
	IsDir bool
}

// FilePicker provides a tree-based file browser.
type FilePicker struct {
	tree      *widgets.TreeView[FileInfo]
	viewportH int
}

// NewFilePicker creates a new file picker widget.
func NewFilePicker(rootPath string, viewportHeight int) *FilePicker {
	fp := &FilePicker{
		viewportH: viewportHeight,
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

// NodeIdentity implements core.Target.
func (fp *FilePicker) NodeIdentity() string {
	return "file-picker"
}

// HandleEvent implements core.Target.
func (fp *FilePicker) HandleEvent(evt core.Event) {
	switch evt.Type {
	case core.EventKeyDown:
		data, ok := evt.Data.(core.KeyEventData)
		if !ok {
			return
		}
		switch data.Key {
		case keyArrowUp, "k":
			fp.tree.ScrollBy(-1)
		case keyArrowDown, "j":
			fp.tree.ScrollBy(1)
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

// Tree returns the underlying TreeView for rendering.
func (fp *FilePicker) Tree() *widgets.TreeView[FileInfo] {
	return fp.tree
}

// SelectedID returns the first selected node ID.
func (fp *FilePicker) SelectedID() string {
	return fp.tree.SelectedID()
}

// SelectedPath returns the first selected file path or empty string.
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

func (fp *FilePicker) handleEnter() {
	id := fp.tree.SelectedID()
	if id == "" {
		return
	}
	node := fp.findNode(id)
	if node == nil {
		return
	}
	if node.Data.IsDir {
		fp.tree.HandleEvent(core.Event{
			Type: core.EventClick,
			Data: "expand:" + id,
		})
	}
}

// renderFileNode renders a single tree node.
// Uses ASCII-friendly expand/collapse indicators compatible with bitmap fonts.
func (fp *FilePicker) renderFileNode(node widgets.TreeNode[FileInfo], depth int, expanded, isSelected bool) *ui.Node {
	indent := float64(depth * 16)
	prefix := ""
	if node.Data.IsDir {
		if expanded {
			prefix = "[-] "
		} else {
			prefix = "[+] "
		}
	} else {
		prefix = "    "
	}

	name := node.Data.Name
	if depth == 0 {
		prefix = ""
	}

	label := prefix + name

	bg := ui.RGBA(15, 23, 42, 60)
	if isSelected {
		bg = ui.RGBA(37, 99, 235, 80)
	}

	if node.Data.IsDir {
		return ui.Row(
			ui.WithStyle(ui.NewStyle(
				ui.Background(bg),
				ui.Padding(2),
			)),
			ui.ItemHeight(24),
			ui.Spacer(ui.ItemWidth(indent)),
			ui.Text(label,
				ui.WithStyle(ui.NewStyle(
					ui.Foreground(ui.RGB(226, 232, 240)),
					ui.FontSize(13),
				)),
			),
			ui.OnClick(func() {
				fp.tree.HandleEvent(core.Event{
					Type: core.EventClick,
					Data: "select:" + node.ID,
				})
				fp.tree.HandleEvent(core.Event{
					Type: core.EventClick,
					Data: "expand:" + node.ID,
				})
			}),
		)
	}

	return ui.Row(
		ui.WithStyle(ui.NewStyle(
			ui.Background(bg),
			ui.Padding(2),
		)),
		ui.ItemHeight(24),
		ui.Spacer(ui.ItemWidth(indent)),
		ui.Text(label,
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(226, 232, 240)),
				ui.FontSize(13),
			)),
		),
		ui.OnClick(func() {
			fp.tree.HandleEvent(core.Event{
				Type: core.EventClick,
				Data: "select:" + node.ID,
			})
		}),
	)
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

// ScrollBy delegates to tree view scroll.
func (fp *FilePicker) ScrollBy(delta int) {
	fp.tree.ScrollBy(delta)
}
