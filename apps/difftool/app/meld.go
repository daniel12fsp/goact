package app

import (
	"strconv"
	"strings"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/signal"
	"toolkit/ui"
	"toolkit/widgets"
)

// Key constants for keyboard navigation.
const (
	keyArrowUp    = "ArrowUp"
	keyArrowDown  = "ArrowDown"
	keyArrowLeft  = "ArrowLeft"
	keyArrowRight = "ArrowRight"
)

// diffHeaderHeight is the pixel height of the diff view's top header bar.
const diffHeaderHeight = 28

// MeldView represents the current screen view.
type MeldView string

const (
	MeldViewPicker MeldView = "picker"
	MeldViewDiff   MeldView = "diff"
)

// Meld is the top-level AppDefinition for the difftool.
type Meld struct {
	view        *signal.Signal[MeldView]
	leftPath    *signal.Signal[string]
	rightPath   *signal.Signal[string]
	diffOffset  *signal.Signal[int]
	leftPicker  *FilePicker
	rightPicker *FilePicker
	diffView    *DiffView
	engine      DiffEngine
	viewport    flex.Rect
	dirty       *signal.Signal[int]
	errorSig    *signal.Signal[string]
	mergeMsg    *signal.Signal[string] // message shown after merge action

	confirmVisible     *signal.Signal[bool]
	errorVisible       *signal.Signal[bool]
	saveConfirmVisible *signal.Signal[bool]
	confirmModal       *widgets.Modal
	errorModal         *widgets.Modal
	saveConfirmModal   *widgets.Modal

	// pendingSave tracks which side is being saved during confirmation.
	pendingSave string // "left", "right", or ""
}

// NewMeld creates a new Meld screen with dual-pane file pickers.
func NewMeld(rootPath string, vpHeight int) *Meld {
	view := signal.New(MeldViewPicker)
	left := signal.New("")
	right := signal.New("")
	diffOff := signal.New(0)
	engine := NewDiffEngine()
	dirty := signal.New(0)
	errSig := signal.New("")
	mergeMsg := signal.New("")

	leftPicker := NewFilePicker(rootPath, vpHeight, left, "L")
	rightPicker := NewFilePicker(rootPath, vpHeight, right, "R")

	confirmVisible := signal.New(false)
	errorVisible := signal.New(false)
	saveConfirmVisible := signal.New(false)

	m := &Meld{
		view:               view,
		leftPath:           left,
		rightPath:          right,
		diffOffset:         diffOff,
		leftPicker:         leftPicker,
		rightPicker:        rightPicker,
		engine:             engine,
		dirty:              dirty,
		errorSig:           errSig,
		mergeMsg:           mergeMsg,
		confirmVisible:     confirmVisible,
		errorVisible:       errorVisible,
		saveConfirmVisible: saveConfirmVisible,
	}

	leftPicker.SetDirtyCallback(func() { m.markDirty() })
	rightPicker.SetDirtyCallback(func() { m.markDirty() })
	leftPicker.SetOnKey(m.interceptPickerKey)
	rightPicker.SetOnKey(m.interceptPickerKey)
	leftPicker.SetOnCommit(func(string) { m.handlePickerCommit() })
	rightPicker.SetOnCommit(func(string) { m.handlePickerCommit() })

	buildConfirmBody := func() *ui.Node {
		return confirmBodyNode(m.leftPath.Get(), m.rightPath.Get())
	}

	m.confirmModal = widgets.NewModal(
		confirmVisible,
		"Compare?",
		buildConfirmBody(),
		[]widgets.ModalButton{
			{Label: "Compare", OnClick: func() { m.onConfirm() }, Primary: true},
			{Label: "Cancel", OnClick: func() { m.onConfirmCancel() }},
		},
		func() { m.onConfirmCancel() },
		func() { m.markDirty() },
	)

	buildErrorBody := func() *ui.Node {
		return ui.Text(m.errorSig.Get(),
			ui.ItemHeight(24),
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(239, 68, 68)),
				ui.FontSize(13),
			)),
		)
	}

	m.errorModal = widgets.NewModal(
		errorVisible,
		"Error",
		buildErrorBody(),
		[]widgets.ModalButton{
			{Label: "OK", OnClick: func() { m.clearError() }, Primary: true},
		},
		func() { m.clearError() },
		func() { m.markDirty() },
	)

	buildSaveConfirmBody := func() *ui.Node {
		side := m.pendingSave
		path := m.leftPath.Get()
		if side == "right" {
			path = m.rightPath.Get()
		}
		return ui.Col(
			ui.FlexItem(1),
			ui.Text("Overwrite "+path+"?",
				ui.ItemHeight(24),
				ui.WithStyle(ui.NewStyle(
					ui.Foreground(ui.RGB(226, 232, 240)),
					ui.FontSize(13),
				)),
			),
		)
	}

	m.saveConfirmModal = widgets.NewModal(
		saveConfirmVisible,
		"Save Changes",
		buildSaveConfirmBody(),
		[]widgets.ModalButton{
			{Label: "Save", OnClick: func() { m.onSaveConfirm() }, Primary: true},
			{Label: "Cancel", OnClick: func() { m.saveConfirmVisible.Set(false); m.markDirty() }},
		},
		func() { m.saveConfirmVisible.Set(false); m.markDirty() },
		func() { m.markDirty() },
	)

	return m
}

// NewMeldWithFiles creates a Meld pre-configured to diff two files directly.
func NewMeldWithFiles(leftFile, rightFile string, vpHeight int) *Meld {
	m := NewMeld(leftFile, vpHeight)
	m.leftPath.Set(leftFile)
	m.rightPath.Set(rightFile)
	m.view.Set(MeldViewDiff)
	return m
}

func confirmBodyNode(left, right string) *ui.Node {
	return ui.Col(
		ui.FlexItem(1),
		ui.Text("Compare the following paths?",
			ui.ItemHeight(24),
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(226, 232, 240)),
				ui.FontSize(13),
			)),
		),
		ui.Spacer(ui.ItemHeight(8)),
		ui.Text("Left:  "+left,
			ui.ItemHeight(22),
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(203, 213, 225)),
				ui.FontSize(12),
			)),
		),
		ui.Text("Right: "+right,
			ui.ItemHeight(22),
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(203, 213, 225)),
				ui.FontSize(12),
			)),
		),
	)
}

func (m *Meld) DefaultSize() (string, string) { return "960px", "640px" }

func (m *Meld) NodeIdentity() string { return "meld" }

func (m *Meld) Render(vp flex.Rect) *ui.Node {
	m.viewport = vp
	vpHeight := int(vp.Height)
	m.leftPicker.SetViewportHeight(vpHeight)
	m.rightPicker.SetViewportHeight(vpHeight)
	m.confirmModal.SetViewport(vp)
	m.errorModal.SetViewport(vp)
	m.saveConfirmModal.SetViewport(vp)

	_ = m.dirty.Get()
	_ = m.leftPath.Get()
	_ = m.rightPath.Get()
	_ = m.confirmVisible.Get()
	_ = m.errorVisible.Get()
	_ = m.saveConfirmVisible.Get()

	if m.errorSig.Get() != "" {
		m.errorVisible.Set(true)
		m.errorModal.SetBody(ui.Text(m.errorSig.Get(),
			ui.ItemHeight(24),
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(239, 68, 68)),
				ui.FontSize(13),
			)),
		))
		content := m.renderCurrent(vpHeight)
		return ui.Stack(content, m.errorModal.Render())
	}

	if m.saveConfirmVisible.Get() {
		side := m.pendingSave
		path := m.leftPath.Get()
		if side == "right" {
			path = m.rightPath.Get()
		}
		m.saveConfirmModal.SetBody(ui.Col(
			ui.FlexItem(1),
			ui.Text("Overwrite "+path+"?",
				ui.ItemHeight(24),
				ui.WithStyle(ui.NewStyle(
					ui.Foreground(ui.RGB(226, 232, 240)),
					ui.FontSize(13),
				)),
			),
		))
		content := m.renderCurrent(vpHeight)
		return ui.Stack(content, m.saveConfirmModal.Render())
	}

	if m.confirmVisible.Get() {
		left := m.leftPath.Get()
		right := m.rightPath.Get()
		m.confirmModal.SetBody(confirmBodyNode(left, right))
		content := m.renderCurrent(vpHeight)
		return ui.Stack(content, m.confirmModal.Render())
	}

	return m.renderCurrent(vpHeight)
}

func (m *Meld) renderCurrent(vpHeight int) *ui.Node {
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

	statusText := "Select files or directories to compare"
	switch {
	case left != "" && right != "":
		statusText = "Left: " + left + "  |  Right: " + right
		statusText += "  —  Enter to compare"
	case left != "":
		statusText = "Left: " + left + "  |  Select right file (Enter)"
	case right != "":
		statusText = "Select left file (Enter)  |  Right: " + right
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
		ui.Text("Tab: switch pane  ←→: expand/collapse  ↑↓: nav  Enter: select  Esc: quit",
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(100, 116, 139)),
				ui.FontSize(11),
			)),
		),
	)

	paneStyle := ui.NewStyle(
		ui.Border(ui.RGBA(0, 0, 0, 0), 2),
		ui.Background(ui.RGBA(2, 6, 23, 255)),
	)
	paneFocusedStyle := ui.Extend(paneStyle,
		ui.Border(ui.RGBA(37, 99, 235, 160), 2),
		ui.Background(ui.RGB(25, 40, 65)),
	)

	leftPane := ui.Col(
		ui.WithInstanceKey(ui.InstanceKey(m.leftPicker.NodeIdentity())),
		ui.WithTabIndex(0),
		ui.WithAutoFocus(),
		ui.WithStyle(paneStyle),
		ui.WithFocused(paneFocusedStyle),
		ui.FlexItem(1),
		m.leftPicker,
	)

	rightPane := ui.Col(
		ui.WithInstanceKey(ui.InstanceKey(m.rightPicker.NodeIdentity())),
		ui.WithTabIndex(1),
		ui.WithStyle(paneStyle),
		ui.WithFocused(paneFocusedStyle),
		ui.FlexItem(1),
		m.rightPicker,
	)

	pickerRow := ui.Row(
		ui.FlexItem(1),
		ui.ItemHeight(float64(vpHeight-24)),
		leftPane,
		rightPane,
	)

	return ui.Col(
		ui.WithStyle(ui.NewStyle(
			ui.Background(ui.RGB(2, 6, 23)),
		)),
		ui.ItemWidth(float64(960)),
		ui.ItemHeight(float64(vpHeight)),
		statusBar,
		pickerRow,
	)
}

func (m *Meld) renderDiff(vpHeight int) *ui.Node {
	bodyHeight := vpHeight - diffHeaderHeight
	if bodyHeight < 1 {
		bodyHeight = 1
	}

	if m.diffView == nil {
		m.diffView = NewDiffView(m.engine, m.leftPath, m.rightPath, m.diffOffset, bodyHeight)
		m.diffView.SetDirtyCallback(func() { m.markDirty() })
		// Set merge chunk callback.
		m.diffView.State().SetMergeCallback(func(chunkIdx int, direction string) {
			m.mergeMsg.Set("Merged chunk " + itoa(chunkIdx+1) + " " + direction)
		})
	} else {
		m.diffView.SetViewportHeight(bodyHeight)
	}

	mergeStatus := m.mergeMsg.Get()

	// Build header with file paths, dirty indicators, and save buttons.
	headerChildren := []any{
		ui.WithStyle(ui.NewStyle(
			ui.Background(ui.RGB(15, 23, 42)),
			ui.Padding(4),
		)),
		ui.ItemHeight(diffHeaderHeight),
	}

	// Left file path with dirty indicator.
	leftDirty := ""
	if m.diffView != nil && m.diffView.State().IsDirtyLeft() {
		_ = m.diffView.State().DirtyLeftSig().Get() // reactive
		leftDirty = "* "
	}
	leftLabel := leftDirty + m.leftPath.Get()
	headerChildren = append(headerChildren,
		ui.Text(leftLabel,
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(148, 163, 184)),
				ui.FontSize(12),
			)),
		),
		// Left save button.
		ui.Button("[Save]",
			ui.WithStyle(ui.NewStyle(
				ui.Background(ui.RGB(22, 101, 52)),
				ui.Foreground(ui.RGB(187, 247, 208)),
				ui.FontSize(10),
			)),
			ui.OnClick(func() { m.onSave("left") }),
			ui.ItemWidth(40),
		),
		ui.Spacer(ui.ItemWidth(8)),
		ui.Text("vs",
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(100, 116, 139)),
				ui.FontSize(12),
			)),
		),
		ui.Spacer(ui.ItemWidth(8)),
	)

	// Right file path with dirty indicator.
	rightDirty := ""
	if m.diffView != nil && m.diffView.State().IsDirtyRight() {
		_ = m.diffView.State().DirtyRightSig().Get() // reactive
		rightDirty = "* "
	}
	rightLabel := rightDirty + m.rightPath.Get()
	// Identical badge between vs and right file path.
	if m.diffView != nil {
		if res := m.diffView.Result().Get(); res != nil && res.Status == DiffStatusIdentical {
			headerChildren = append(headerChildren,
				ui.Text("(identical)",
					ui.WithStyle(ui.NewStyle(
						ui.Foreground(ui.RGB(147, 197, 253)),
						ui.FontSize(11),
					)),
				),
				ui.Spacer(ui.ItemWidth(8)),
			)
		}
	}

	headerChildren = append(headerChildren,
		ui.Text(rightLabel,
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(148, 163, 184)),
				ui.FontSize(12),
			)),
		),
		ui.Button("[Save]",
			ui.WithStyle(ui.NewStyle(
				ui.Background(ui.RGB(22, 101, 52)),
				ui.Foreground(ui.RGB(187, 247, 208)),
				ui.FontSize(10),
			)),
			ui.OnClick(func() { m.onSave("right") }),
			ui.ItemWidth(40),
		),
		ui.Spacer(ui.FlexItem(1)),
	)

	// Merge status message.
	if mergeStatus != "" {
		headerChildren = append(headerChildren,
			ui.Text(mergeStatus,
				ui.WithStyle(ui.NewStyle(
					ui.Foreground(ui.RGB(147, 197, 253)),
					ui.FontSize(11),
				)),
			),
			ui.Spacer(ui.ItemWidth(12)),
		)
	}

	headerChildren = append(headerChildren,
		ui.Text("Esc: back  ↑↓: chunks  j/k: scroll  Alt+←→: merge  Home/End: jump",
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(100, 116, 139)),
				ui.FontSize(11),
			)),
		),
	)

	header := ui.Row(headerChildren...)

	return ui.Col(
		ui.WithStyle(ui.NewStyle(
			ui.Background(ui.RGB(2, 6, 23)),
		)),
		ui.WithFocused(ui.NewStyle(
			ui.Border(ui.RGBA(37, 99, 235, 160), 2),
		)),
		ui.WithAutoFocus(),
		ui.ItemWidth(m.viewport.Width),
		ui.ItemHeight(float64(vpHeight)),
		header,
		m.diffView,
	)
}

// HandleEvent implements core.Target.
func (m *Meld) HandleEvent(evt core.Event) {
	switch evt.Type {
	case core.EventKeyDown:
		m.handleKey(evt)
	case core.EventClick:
		m.handleClick(evt)
	case core.EventScroll:
		if m.confirmVisible.Get() || m.errorVisible.Get() || m.saveConfirmVisible.Get() {
			return
		}
		if m.view.Get() == MeldViewDiff && m.diffView != nil {
			m.diffView.HandleEvent(evt)
		}
	default:
	}
}

func (m *Meld) handleClick(evt core.Event) {
	if action, ok := evt.Data.(string); ok && strings.HasPrefix(action, "ui-handler-") {
		if fn := ui.LookupHandler(action); fn != nil {
			fn()
			m.markDirty()
			return
		}
	}
}

func (m *Meld) handleKey(evt core.Event) {
	data, ok := evt.Data.(core.KeyEventData)
	if !ok {
		return
	}

	if m.saveConfirmVisible.Get() {
		m.saveConfirmModal.HandleEvent(evt)
		return
	}
	if m.confirmVisible.Get() {
		m.confirmModal.HandleEvent(evt)
		return
	}
	if m.errorVisible.Get() {
		m.errorModal.HandleEvent(evt)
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
	case "Escape":
		m.leftPath.Set("")
		m.rightPath.Set("")
		m.leftPicker.MarkDirty()
		m.rightPicker.MarkDirty()
		m.markDirty()
	case "Enter":
		if m.leftPath.Get() != "" && m.rightPath.Get() != "" {
			m.confirmVisible.Set(true)
			m.markDirty()
			return
		}
		m.leftPicker.HandleEvent(core.Event{
			Type: core.EventKeyDown,
			Data: data,
		})
	default:
		m.leftPicker.HandleEvent(core.Event{
			Type: core.EventKeyDown,
			Data: data,
		})
	}
}

func (m *Meld) interceptPickerKey(evt core.Event) bool {
	data, ok := evt.Data.(core.KeyEventData)
	if !ok || evt.Type != core.EventKeyDown {
		return false
	}
	if m.confirmVisible.Get() || m.errorVisible.Get() || m.view.Get() != MeldViewPicker {
		return false
	}
	if data.Key == "Escape" {
		m.handlePickerKeys(data)
		return true
	}
	if data.Key == "Enter" && m.leftPath.Get() != "" && m.rightPath.Get() != "" {
		m.handlePickerKeys(data)
		return true
	}
	return false
}

func (m *Meld) handlePickerCommit() {
	if m.view.Get() == MeldViewPicker && !m.confirmVisible.Get() && !m.errorVisible.Get() &&
		m.leftPath.Get() != "" && m.rightPath.Get() != "" {
		m.confirmVisible.Set(true)
	}
	m.markDirty()
}

func (m *Meld) handleDiffKeys(data core.KeyEventData) {
	switch data.Key {
	case "Escape":
		m.view.Set(MeldViewPicker)
		m.mergeMsg.Set("")
		m.diffView = nil // Force recreate on next entry (fresh read from disk).
		m.markDirty()
	case "q":
	default:
		if m.diffView != nil {
			m.diffView.HandleEvent(core.Event{
				Type: core.EventKeyDown,
				Data: data,
			})
		}
	}
}

func (m *Meld) onConfirm() {
	m.confirmVisible.Set(false)
	m.view.Set(MeldViewDiff)
	m.markDirty()
}

func (m *Meld) onConfirmCancel() {
	m.confirmVisible.Set(false)
	m.markDirty()
}

func (m *Meld) clearError() {
	m.errorVisible.Set(false)
	m.errorSig.Set("")
	m.markDirty()
}

func (m *Meld) onSave(side string) {
	m.pendingSave = side
	m.saveConfirmVisible.Set(true)
	m.markDirty()
}

func (m *Meld) onSaveConfirm() {
	m.saveConfirmVisible.Set(false)
	if m.diffView == nil {
		m.markDirty()
		return
	}
	state := m.diffView.State()
	var err error
	switch m.pendingSave {
	case "left":
		err = state.SaveLeft(m.leftPath.Get())
	case "right":
		err = state.SaveRight(m.rightPath.Get())
	}
	m.pendingSave = ""
	if err != nil {
		m.errorSig.Set(err.Error())
	}
	m.markDirty()
}

func (m *Meld) markDirty() {
	m.dirty.Set(m.dirty.Get() + 1)
}

func (m *Meld) Close() error {
	return nil
}

func (m *Meld) TargetForRegion(r layout.HitRegion) core.Target {
	if m.confirmVisible.Get() || m.errorVisible.Get() || m.saveConfirmVisible.Get() {
		return m
	}
	if m.view.Get() == MeldViewPicker {
		id := string(r.InstanceKey)
		switch id {
		case m.leftPicker.NodeIdentity():
			return m.leftPicker
		case m.rightPicker.NodeIdentity():
			return m.rightPicker
		}
		if m.viewport.Width > 0 {
			if r.Rect.X+r.Rect.Width <= m.viewport.Width/2 || r.Rect.X < m.viewport.Width/2 {
				return m.leftPicker
			}
			return m.rightPicker
		}
	}
	if m.view.Get() == MeldViewDiff && m.diffView != nil {
		// Header chrome (Save buttons, file paths) → Meld.
		// Only route regions fully inside the header bar (not the container itself).
		if r.Rect.Y+r.Rect.Height <= diffHeaderHeight {
			return m
		}
		return m.diffView
	}
	return m
}

func (m *Meld) View() *signal.Signal[MeldView] {
	return m.view
}

func (m *Meld) LeftPath() *signal.Signal[string] {
	return m.leftPath
}

func (m *Meld) RightPath() *signal.Signal[string] {
	return m.rightPath
}

func (m *Meld) LeftPicker() *FilePicker {
	return m.leftPicker
}

func (m *Meld) RightPicker() *FilePicker {
	return m.rightPicker
}

func (m *Meld) Diff() *DiffView {
	return m.diffView
}

func (m *Meld) Dirty() *signal.Signal[int] {
	return m.dirty
}

func (m *Meld) MergeMsg() *signal.Signal[string] {
	return m.mergeMsg
}

func itoa(i int) string { return strconv.Itoa(i) }
