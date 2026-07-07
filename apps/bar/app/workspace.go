package app

import (
	"fmt"
	"os"
	"strings"

	"toolkit/apps/bar/app/services"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/signal"
	"toolkit/ui"
)

// Workspace renders workspace buttons with WM integration.
// Buttons are reused by workspace ID across renders.
type Workspace struct {
	WMDetected   *signal.Signal[bool]
	Err          *signal.Signal[bool]
	ErrTransient *signal.Signal[bool]
	Dirty        *signal.Signal[int]

	svc        services.WMService
	btnCache   map[string]*cachedButton
	workspaces []services.WorkspaceInfo

	// monitorFilter, when non-empty, restricts rendered workspaces to
	// those whose Output matches this monitor ID.
	monitorFilter     string
	lastMonitorFilter string

	lastDetected, lastWSErr, lastTransient, lastDirty int
	cachedNoWM                                        *ui.Node
	cachedErr                                         *ui.Node
	cachedWS                                          *ui.Node
}

type cachedButton struct {
	id   string
	name string
}

// NewWorkspace creates a Workspace component.
func NewWorkspace(svc services.WMService) *Workspace {
	w := &Workspace{
		svc:      svc,
		btnCache: make(map[string]*cachedButton),
	}
	w.WMDetected = signal.New(false)
	w.Err = signal.New(false)
	w.ErrTransient = signal.New(false)
	w.Dirty = signal.New(0)
	if svc != nil {
		w.WMDetected.Set(svc.Detect())
	}
	return w
}

// SetMonitorFilter restricts rendered workspaces to those whose Output
// matches the given monitor ID. An empty filter shows all workspaces.
func (w *Workspace) SetMonitorFilter(monitorID string) {
	w.monitorFilter = monitorID
}

func (w *Workspace) sameGeneration() bool {
	return w.monitorFilter == w.lastMonitorFilter && w.WMDetected.Generation() == w.lastDetected && w.Err.Generation() == w.lastWSErr && w.ErrTransient.Generation() == w.lastTransient && w.Dirty.Generation() == w.lastDirty
}

func (w *Workspace) saveGeneration() {
	w.lastMonitorFilter = w.monitorFilter
	w.lastDetected = w.WMDetected.Generation()
	w.lastWSErr = w.Err.Generation()
	w.lastTransient = w.ErrTransient.Generation()
	w.lastDirty = w.Dirty.Generation()
}

// Render returns the Workspace render tree per state machine.
func (w *Workspace) Render(_ interface{}) *ui.Node {
	detected := w.WMDetected.Get()
	hasErr := w.Err.Get()
	transient := w.ErrTransient.Get()

	switch {
	case !detected:
		return w.renderNoWM()
	case hasErr && !transient:
		return w.renderErr()
	case transient:
		return nil
	default:
		return w.renderWS()
	}
}

func (w *Workspace) renderNoWM() *ui.Node {
	if w.sameGeneration() && w.cachedNoWM != nil {
		return w.cachedNoWM
	}
	w.saveGeneration()
	w.cachedNoWM = ui.Row([]ui.Option{
		ui.WithStyle(workspaceSegmentStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey("bar:workspace"),
	},
		ui.Text("No WM", ui.WithStyle(workspaceNotDetectedStyle), ui.ItemHeight(16)),
	)
	return w.cachedNoWM
}

func (w *Workspace) renderErr() *ui.Node {
	if w.sameGeneration() && w.cachedErr != nil {
		return w.cachedErr
	}
	w.saveGeneration()
	w.cachedErr = ui.Row([]ui.Option{
		ui.WithStyle(workspaceSegmentStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.ItemHeight(barSegmentHeight),
		ui.Gap(4),
		ui.WithInstanceKey("bar:workspace"),
	},
		ui.Image("error.svg", ui.WithStyle(ui.NewStyle(ui.Foreground(dangerRed))), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
		ui.Text("workspace", ui.WithStyle(ui.NewStyle(ui.Foreground(dangerRed), ui.FontSize(12))), ui.ItemHeight(16)),
	)
	return w.cachedErr
}

func (w *Workspace) renderWS() *ui.Node {
	if w.sameGeneration() && w.cachedWS != nil {
		return w.cachedWS
	}
	w.saveGeneration()

	w.Dirty.Get()
	ws := w.filterWorkspaces(w.workspaces)
	if len(ws) == 0 {
		w.cachedWS = ui.Row([]ui.Option{
			ui.WithStyle(workspaceSegmentStyle),
			ui.AlignItems(flex.AlignItemsCenter),
			ui.ItemHeight(barSegmentHeight),
			ui.WithInstanceKey("bar:workspace"),
		})
		return w.cachedWS
	}

	focusedOutput := ""
	for _, wi := range ws {
		if wi.Focused {
			focusedOutput = normalizeOutput(wi.Output)
			break
		}
	}

	activeKeys := make(map[string]bool)
	for _, wi := range ws {
		key := workspaceKey(wi)
		activeKeys[key] = true
		if _, ok := w.btnCache[key]; !ok {
			w.btnCache[key] = &cachedButton{id: wi.ID, name: workspaceLabel(wi)}
		}
	}
	for k := range w.btnCache {
		if !activeKeys[k] {
			delete(w.btnCache, k)
		}
	}

	children := make([]ui.NodeChild, 0, len(ws))
	for _, wi := range ws {
		key := workspaceKey(wi)
		btn, ok := w.btnCache[key]
		if !ok {
			continue
		}
		style := workspaceButtonInactive
		wsOutput := normalizeOutput(wi.Output)

		switch {
		case wi.Focused:
			style = workspaceButtonFocused
		case wi.Urgent:
			style = workspaceButtonUrgent
		case wsOutput == focusedOutput:
			style = workspaceButtonActive
		}

		wsID := wi.ID
		children = append(children, ui.Button(btn.name,
			ui.WithStyle(style),
			ui.TextAlign(int(core.InputAlignCenter)),
			ui.ItemHeight(barSegmentHeight),
			ui.ItemMinWidth(workspaceButtonMinWidth),
			ui.WithInstanceKey(ui.InstanceKey("bar:ws-"+key)),
			ui.OnClick(func() {
				if w.svc != nil {
					if err := w.svc.SwitchWorkspace(wsID); err != nil {
						fmt.Fprintf(os.Stderr, "bar: switch workspace %q: %v\n", wsID, err)
					}
					w.refresh()
				}
			}),
		))
	}

	w.cachedWS = ui.Row([]ui.Option{
		ui.WithStyle(workspaceSegmentStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.Gap(segmentGap),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey("bar:workspace"),
	}, children...)
	return w.cachedWS
}

func (w *Workspace) refresh() {
	if w.svc == nil {
		return
	}
	ws, err := w.svc.GetWorkspaces()
	if err != nil {
		w.Err.Set(true)
		w.ErrTransient.Set(isTransientWMError(err))
		return
	}
	w.Err.Set(false)
	w.ErrTransient.Set(false)
	w.workspaces = ws
	w.Dirty.Set(w.Dirty.Get() + 1)
}

func workspaceKey(wi services.WorkspaceInfo) string {
	if wi.ID != "" {
		return wi.ID
	}
	return wi.Name
}

func workspaceLabel(wi services.WorkspaceInfo) string {
	if wi.Name != "" {
		return wi.Name
	}
	return wi.ID
}

func normalizeOutput(name string) string {
	lower := strings.ToLower(name)
	lower = strings.ReplaceAll(lower, "displayport", "dp")
	lower = strings.ReplaceAll(lower, "hdmi-a", "hdmi")
	var b strings.Builder
	for _, r := range lower {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func isTransientWMError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	transient := []string{
		"socket not found",
		"not running",
		"broken pipe",
		"connection failed after",
		"not connected",
		"connection refused",
	}
	for _, t := range transient {
		if strings.Contains(msg, t) {
			return true
		}
	}
	return false
}

// filterWorkspaces returns workspaces matching the current monitor filter.
// An empty filter returns all workspaces unfiltered.
func (w *Workspace) filterWorkspaces(all []services.WorkspaceInfo) []services.WorkspaceInfo {
	if w.monitorFilter == "" {
		return all
	}
	filtered := make([]services.WorkspaceInfo, 0, len(all))
	for _, wi := range all {
		if wi.Output == w.monitorFilter {
			filtered = append(filtered, wi)
		}
	}
	return filtered
}
