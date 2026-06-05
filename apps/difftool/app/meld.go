package app

import (
	"strings"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/signal"
	"toolkit/ui"
)

// Key constants for keyboard navigation.
const (
	keyArrowUp   = "ArrowUp"
	keyArrowDown = "ArrowDown"
)

// MeldView represents the current screen view.
type MeldView string

const (
	// MeldViewPicker shows the file picker tree.
	MeldViewPicker MeldView = "picker"
	// MeldViewDiff shows the side-by-side diff.
	MeldViewDiff MeldView = "diff"
)

// Meld is the top-level AppDefinition for the difftool.
type Meld struct {
	view       *signal.Signal[MeldView]
	leftPath   *signal.Signal[string]
	rightPath  *signal.Signal[string]
	diffOffset *signal.Signal[int]
	filePicker *FilePicker
	diffView   *DiffView
	engine     DiffEngine
	viewport   flex.Rect
	dirty      *signal.Signal[int]
}

// NewMeld creates a new Meld screen.
func NewMeld(rootPath string, vpHeight int) *Meld {
	view := signal.New(MeldViewPicker)
	left := signal.New("")
	right := signal.New("")
	diffOff := signal.New(0)
	engine := NewDiffEngine()
	dirty := signal.New(0)

	fp := NewFilePicker(rootPath, vpHeight)

	m := &Meld{
		view:       view,
		leftPath:   left,
		rightPath:  right,
		diffOffset: diffOff,
		filePicker: fp,
		engine:     engine,
		dirty:      dirty,
	}

	// Wire tree dirty callback: when tree data changes (lazy load),
	// or selection changes, increment the dirty counter to trigger re-render.
	fp.Tree().SetDirtyCallback(func() {
		dirty.Set(dirty.Get() + 1)
	})

	return m
}

// DefaultSize returns the default window size.
func (m *Meld) DefaultSize() (string, string) { return "960px", "640px" }

// NodeIdentity implements core.Target.
func (m *Meld) NodeIdentity() string { return "meld" }

// Render returns the current UI tree.
func (m *Meld) Render(vp flex.Rect) *ui.Node {
	m.viewport = vp
	vpHeight := int(vp.Height)
	m.filePicker.SetViewportHeight(vpHeight)

	// Read dirty signal to establish signal dependency for re-renders
	// when tree data changes via lazy loading.
	_ = m.dirty.Get()

	switch m.view.Get() {
	case MeldViewPicker:
		return m.renderPicker(vpHeight)
	case MeldViewDiff:
		return m.renderDiff(vpHeight)
	default:
		return ui.Col(ui.Text("Unknown view"))
	}
}

func (m *Meld) renderPicker(vpHeight int) *ui.Node {
	left := m.leftPath.Get()
	right := m.rightPath.Get()
	statusText := "Select left file (Enter on file)"
	if left != "" {
		statusText = "Left: " + left
		if right == "" {
			statusText += "  |  Select right file (Enter on file)"
		}
	}
	if right != "" {
		statusText = "Left: " + left + "  |  Right: " + right
	}

	statusBar := ui.Row(
		ui.WithStyle(ui.NewStyle(
			ui.Background(ui.RGB(15, 23, 42)),
			ui.Padding(4),
		)),
		ui.ItemHeight(24),
		ui.Text(statusText,
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(148, 163, 184)),
				ui.FontSize(12),
			)),
		),
		ui.Spacer(ui.FlexItem(1)),
		ui.Text("j/k: nav  Enter: select/expand  Esc/q: quit",
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(100, 116, 139)),
				ui.FontSize(11),
			)),
		),
	)

	return ui.Col(
		ui.WithStyle(ui.NewStyle(
			ui.Background(ui.RGB(2, 6, 23)),
		)),
		ui.ItemWidth(float64(960)),
		ui.ItemHeight(float64(vpHeight)),
		statusBar,
		m.filePicker.Tree(),
	)
}

func (m *Meld) renderDiff(vpHeight int) *ui.Node {
	if m.diffView == nil {
		m.diffView = NewDiffView(m.engine, m.leftPath, m.rightPath, m.diffOffset, vpHeight)
	} else {
		m.diffView.viewportH = vpHeight
		if m.diffView.leftPane != nil {
			m.diffView.leftPane.viewport = vpHeight
		}
		if m.diffView.rightPane != nil {
			m.diffView.rightPane.viewport = vpHeight
		}
	}

	header := ui.Row(
		ui.WithStyle(ui.NewStyle(
			ui.Background(ui.RGB(15, 23, 42)),
			ui.Padding(4),
		)),
		ui.ItemHeight(28),
		ui.Text(m.leftPath.Get(),
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(148, 163, 184)),
				ui.FontSize(12),
			)),
		),
		ui.Spacer(ui.ItemWidth(16)),
		ui.Text("vs",
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(100, 116, 139)),
				ui.FontSize(12),
			)),
		),
		ui.Spacer(ui.ItemWidth(16)),
		ui.Text(m.rightPath.Get(),
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(148, 163, 184)),
				ui.FontSize(12),
			)),
		),
		ui.Spacer(ui.FlexItem(1)),
		ui.Text("Esc: back  j/k: scroll  n/p: next/prev hunk  q: quit",
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(100, 116, 139)),
				ui.FontSize(11),
			)),
		),
	)

	return ui.Col(
		ui.WithStyle(ui.NewStyle(
			ui.Background(ui.RGB(2, 6, 23)),
		)),
		header,
		m.diffView,
	)
}

// HandleEvent implements core.Target (central keyboard handler).
func (m *Meld) HandleEvent(evt core.Event) {
	switch evt.Type {
	case core.EventKeyDown:
		m.handleKey(evt)
	case core.EventClick:
		m.handleClick(evt)
	case core.EventScroll:
		if m.view.Get() == MeldViewPicker {
			m.filePicker.HandleEvent(evt)
		} else if m.diffView != nil {
			m.diffView.HandleEvent(evt)
		}
	default:
	}
}

// handleClick resolves ui-handler-* callbacks and dispatches to sub-components.
func (m *Meld) handleClick(evt core.Event) {
	// Resolve ui.OnClick closures registered by sub-components (e.g. file picker rows).
	// The pipeline dispatches click actions as string action IDs.
	if action, ok := evt.Data.(string); ok && strings.HasPrefix(action, "ui-handler-") {
		if fn := ui.LookupHandler(action); fn != nil {
			fn()
			m.dirty.Set(m.dirty.Get() + 1)
			return
		}
	}

	// Delegate to sub-components.
	if m.view.Get() == MeldViewPicker {
		m.filePicker.HandleEvent(evt)
	}
}

func (m *Meld) handleKey(evt core.Event) {
	data, ok := evt.Data.(core.KeyEventData)
	if !ok {
		return
	}

	switch m.view.Get() {
	case MeldViewPicker:
		m.handlePickerKeys(data)
	case MeldViewDiff:
		m.handleDiffKeys(data)
	}
}

func (m *Meld) handlePickerKeys(data core.KeyEventData) {
	switch data.Key {
	case keyArrowUp, "k":
		m.filePicker.ScrollBy(-1)
		m.dirty.Set(m.dirty.Get() + 1)
	case keyArrowDown, "j":
		m.filePicker.ScrollBy(1)
		m.dirty.Set(m.dirty.Get() + 1)
	case "Enter":
		id := m.filePicker.SelectedID()
		if id == "" {
			return
		}
		path := m.filePicker.SelectedPath()
		if path == "" {
			return
		}
		node := findNodeByID(m.filePicker.Tree().Data(), id)
		if node != nil && node.Data.IsDir {
			m.filePicker.Tree().HandleEvent(core.Event{
				Type: core.EventClick,
				Data: "expand:" + id,
			})
			m.dirty.Set(m.dirty.Get() + 1)
			return
		}
		switch {
		case m.leftPath.Get() == "":
			m.leftPath.Set(path)
		case m.rightPath.Get() == "":
			m.rightPath.Set(path)
			m.switchToDiff()
		default:
			m.leftPath.Set(path)
			m.rightPath.Set("")
		}
		m.dirty.Set(m.dirty.Get() + 1)
	case "Escape", "q":
		// quit
	}
}

func (m *Meld) handleDiffKeys(data core.KeyEventData) {
	switch data.Key {
	case "j", keyArrowDown:
		if m.diffView != nil {
			m.diffView.ScrollBy(1)
		}
	case "k", keyArrowUp:
		if m.diffView != nil {
			m.diffView.ScrollBy(-1)
		}
	case "n":
		if m.diffView != nil {
			m.diffView.jumpNextHunk()
		}
	case "p":
		if m.diffView != nil {
			m.diffView.jumpPrevHunk()
		}
	case "Escape":
		m.view.Set(MeldViewPicker)
	case "q":
		// quit
	}
}

func (m *Meld) switchToDiff() {
	m.view.Set(MeldViewDiff)
}

// Close implements AppDefinition.
func (m *Meld) Close() error {
	return nil
}

// TargetForRegion maps hit regions back to the component that owns their state.
func (m *Meld) TargetForRegion(r layout.HitRegion) core.Target {
	return m
}

// View returns the current view signal for testing.
func (m *Meld) View() *signal.Signal[MeldView] {
	return m.view
}

// LeftPath returns the left path signal for testing.
func (m *Meld) LeftPath() *signal.Signal[string] {
	return m.leftPath
}

// RightPath returns the right path signal for testing.
func (m *Meld) RightPath() *signal.Signal[string] {
	return m.rightPath
}

// FilePicker returns the file picker for testing.
func (m *Meld) Picker() *FilePicker {
	return m.filePicker
}

// Diff returns the diff view for testing.
func (m *Meld) Diff() *DiffView {
	return m.diffView
}

// Dirty returns the dirty counter signal for testing.
func (m *Meld) Dirty() *signal.Signal[int] {
	return m.dirty
}
