package app

import (
	"context"
	"strings"
	"time"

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

	svc        WMService
	interval   time.Duration
	btnCache   map[string]*cachedButton
	workspaces []WorkspaceInfo

	ctx    context.Context
	cancel context.CancelFunc
}

type cachedButton struct {
	id   string
	name string
}

// DefaultWorkspacePollInterval is the default poll cadence (1s per spec).
const DefaultWorkspacePollInterval = 1 * time.Second

// NewWorkspace creates a Workspace component. Goroutine starts when Mount is called.
func NewWorkspace(svc WMService, pollInterval time.Duration) *Workspace {
	w := &Workspace{
		svc:      svc,
		interval: pollInterval,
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

// Mount starts the background workspace poll goroutine.
func (w *Workspace) Mount(ctx context.Context) error {
	w.ctx, w.cancel = context.WithCancel(ctx)
	if w.svc != nil {
		go w.poll()
	}
	return nil
}

// Unmount stops the poll goroutine.
func (w *Workspace) Unmount() error {
	if w.cancel != nil {
		w.cancel()
	}
	return nil
}

// Render returns the Workspace render tree per state machine.
func (w *Workspace) Render() *ui.Node {
	detected := w.WMDetected.Get()
	hasErr := w.Err.Get()
	transient := w.ErrTransient.Get()

	// NotDetected state.
	if !detected {
		return ui.Row([]ui.Option{
			ui.WithStyle(workspaceSegmentStyle),
			ui.AlignItems(flex.AlignItemsCenter),
			ui.ItemHeight(barSegmentHeight),
			ui.WithInstanceKey("bar:workspace"),
		},
			ui.Text("No WM", ui.WithStyle(workspaceNotDetectedStyle), ui.ItemHeight(16)),
		)
	}

	// WMError state (non-transient).
	if hasErr && !transient {
		return ui.Row([]ui.Option{
			ui.WithStyle(workspaceSegmentStyle),
			ui.AlignItems(flex.AlignItemsCenter),
			ui.ItemHeight(barSegmentHeight),
			ui.Gap(4),
			ui.WithInstanceKey("bar:workspace"),
		},
			ui.Image(IconErrorSource, ui.WithStyle(ui.NewStyle(ui.Foreground(dangerRed))), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
			ui.Text("workspace", ui.WithStyle(ui.NewStyle(ui.Foreground(dangerRed), ui.FontSize(12))), ui.ItemHeight(16)),
		)
	}

	// TransientError state: hide component (null_tree).
	if transient {
		return nil
	}

	// Active state: render workspace buttons.
	w.Dirty.Get() // track dependency
	ws := w.workspaces
	if len(ws) == 0 {
		return ui.Row([]ui.Option{
			ui.WithStyle(workspaceSegmentStyle),
			ui.AlignItems(flex.AlignItemsCenter),
			ui.ItemHeight(barSegmentHeight),
			ui.WithInstanceKey("bar:workspace"),
		})
	}

	// Find focused workspace output for active-button matching.
	focusedOutput := ""
	for _, wi := range ws {
		if wi.Focused {
			focusedOutput = normalizeOutput(wi.Output)
			break
		}
	}

	// Update button cache: delete stale, add new.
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

	// Build children in workspace list order.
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

		wsID := wi.ID // capture for closure
		children = append(children, ui.Button(btn.name,
			ui.WithStyle(style),
			ui.TextAlign(int(core.InputAlignCenter)),
			ui.ItemHeight(barSegmentHeight),
			ui.ItemMinWidth(workspaceButtonMinWidth),
			ui.WithInstanceKey(ui.InstanceKey("bar:ws-"+key)),
			ui.OnClick(func() {
				if w.svc != nil {
					switchErr := w.svc.SwitchWorkspace(wsID)
					_ = switchErr
					w.refresh()
				}
			}),
		))
	}

	return ui.Row([]ui.Option{
		ui.WithStyle(workspaceSegmentStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.Gap(segmentGap),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey("bar:workspace"),
	}, children...)
}

// refresh immediately re-reads workspace state from the service
// and updates signals so the visual responds without waiting for the next poll.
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

func (w *Workspace) poll() {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-w.ctx.Done():
			return
		case <-ticker.C:
			if w.svc == nil {
				continue
			}
			ws, err := w.svc.GetWorkspaces()
			if err != nil {
				transient := isTransientWMError(err)
				w.Err.Set(true)
				w.ErrTransient.Set(transient)
				continue
			}
			w.Err.Set(false)
			w.ErrTransient.Set(false)
			w.workspaces = ws
			w.Dirty.Set(w.Dirty.Get() + 1)
		}
	}
}

func workspaceKey(wi WorkspaceInfo) string {
	if wi.ID != "" {
		return wi.ID
	}
	return wi.Name
}

func workspaceLabel(wi WorkspaceInfo) string {
	if wi.Name != "" {
		return wi.Name
	}
	return wi.ID
}

func normalizeOutput(name string) string {
	lower := strings.ToLower(name)
	lower = strings.ReplaceAll(lower, "displayport", "dp")
	lower = strings.ReplaceAll(lower, "hdmi-a", "hdmi")
	// Strip non-alnum.
	var b strings.Builder
	for _, r := range lower {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// isTransientWMError returns true for known transient WM errors
// (socket not found, not running, broken pipe, connection failed).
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
