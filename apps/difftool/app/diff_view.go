package app

import (
	"context"
	"os"
	"sync"

	"toolkit/core"
	"toolkit/signal"
	"toolkit/ui"
)

// DiffView manages the side-by-side diff display with async computation.
type DiffView struct {
	engine      DiffEngine
	leftPath    *signal.Signal[string]
	rightPath   *signal.Signal[string]
	diffResult  *signal.Signal[*DiffResult]
	diffOffset  *signal.Signal[int]
	viewportH   int
	leftPane    *DiffPane
	rightPane   *DiffPane
	gutter      *DiffGutter
	minimap     *MinimapTrack
	mu          sync.Mutex
	ctx         context.Context
	cancel      context.CancelFunc
	activeLeft  string
	activeRight string
	errorSig    *signal.Signal[string]
	// Merge callbacks notify the parent Meld when a merge action occurs.
	onMergeLR func(rowIndex int)
	onMergeRL func(rowIndex int)
	onDirty   func()
}

// NewDiffView creates a new DiffView.
func NewDiffView(
	engine DiffEngine,
	leftPath *signal.Signal[string],
	rightPath *signal.Signal[string],
	diffOffset *signal.Signal[int],
	viewportHeight int,
) *DiffView {
	result := signal.New[*DiffResult](nil)
	errSig := signal.New("")

	dv := &DiffView{
		engine:     engine,
		leftPath:   leftPath,
		rightPath:  rightPath,
		diffResult: result,
		diffOffset: diffOffset,
		viewportH:  viewportHeight,
		errorSig:   errSig,
	}
	dv.leftPane = NewDiffPane(result, diffOffset, viewportHeight, paneLeft)
	dv.rightPane = NewDiffPane(result, diffOffset, viewportHeight, paneRight)
	dv.gutter = NewDiffGutter(result, diffOffset, viewportHeight,
		func(i int) { dv.mergeLR(i) },
		func(i int) { dv.mergeRL(i) },
	)
	dv.minimap = NewMinimapTrack(result, diffOffset, viewportHeight)
	return dv
}

// SetMergeCallbacks registers callbacks invoked when the user clicks merge buttons.
func (dv *DiffView) SetMergeCallbacks(onLR, onRL func(int)) {
	dv.onMergeLR = onLR
	dv.onMergeRL = onRL
}

// SetDirtyCallback registers a callback invoked when async diff state changes.
func (dv *DiffView) SetDirtyCallback(onDirty func()) {
	dv.onDirty = onDirty
}

// SetViewportHeight updates the viewport cached by all diff subcomponents.
func (dv *DiffView) SetViewportHeight(height int) {
	if height < 1 {
		height = 1
	}
	dv.viewportH = height
	if dv.leftPane != nil {
		dv.leftPane.viewport = height
	}
	if dv.rightPane != nil {
		dv.rightPane.viewport = height
	}
	if dv.gutter != nil {
		dv.gutter.viewport = height
	}
	if dv.minimap != nil {
		dv.minimap.viewport = height
	}
}

func (dv *DiffView) mergeLR(rowIndex int) {
	if dv.onMergeLR != nil {
		dv.onMergeLR(rowIndex)
	}
}

func (dv *DiffView) mergeRL(rowIndex int) {
	if dv.onMergeRL != nil {
		dv.onMergeRL(rowIndex)
	}
}

func (dv *DiffView) notifyDirty() {
	if dv.onDirty != nil {
		dv.onDirty()
	}
}

// NodeIdentity implements core.Target.
func (dv *DiffView) NodeIdentity() string {
	return "diff-view"
}

// HandleEvent implements core.Target.
func (dv *DiffView) HandleEvent(evt core.Event) {
	switch evt.Type {
	case core.EventKeyDown:
		data, ok := evt.Data.(core.KeyEventData)
		if !ok {
			return
		}
		switch data.Key {
		case "j", keyArrowDown:
			dv.ScrollBy(1)
		case "k", keyArrowUp:
			dv.ScrollBy(-1)
		case "n":
			dv.jumpNextHunk()
		case "p":
			dv.jumpPrevHunk()
		}
	case core.EventScroll:
		data, ok := evt.Data.(core.DragEventData)
		if !ok {
			return
		}
		lines := int(data.DY / diffLineHeight)
		if lines == 0 {
			if data.DY > 0 {
				lines = 1
			} else if data.DY < 0 {
				lines = -1
			}
		}
		dv.ScrollBy(lines)
	default:
	}
}

// Mount starts async diff computation. Implements ui.MountedComponent.
func (dv *DiffView) Mount(ctx context.Context) error {
	left := dv.leftPath.Get()
	right := dv.rightPath.Get()

	dv.mu.Lock()
	if dv.cancel != nil && dv.activeLeft == left && dv.activeRight == right {
		dv.mu.Unlock()
		return nil
	}
	if dv.cancel != nil {
		dv.cancel()
	}
	computeCtx, cancel := context.WithCancel(ctx)
	dv.ctx = computeCtx
	dv.cancel = cancel
	dv.activeLeft = left
	dv.activeRight = right
	dv.mu.Unlock()

	dv.diffResult.Set(nil)
	dv.errorSig.Set("")
	dv.diffOffset.Set(0)
	go dv.computeDiff(computeCtx, left, right)
	return nil
}

// Unmount cancels ongoing computation. Implements ui.MountedComponent.
func (dv *DiffView) Unmount() error {
	dv.mu.Lock()
	if dv.cancel != nil {
		dv.cancel()
		dv.cancel = nil
	}
	dv.activeLeft = ""
	dv.activeRight = ""
	dv.mu.Unlock()
	return nil
}

// Render returns the side-by-side diff view with gutter and minimap.
func (dv *DiffView) Render(props any) *ui.Node {
	err := dv.errorSig.Get()
	if err != "" {
		return ui.Col(
			ui.FlexItem(1),
			ui.ItemHeight(float64(dv.viewportH)),
			ui.WithStyle(ui.NewStyle(ui.Background(ui.RGB(2, 6, 23)))),
			ui.Text("Error: "+err,
				ui.ItemHeight(diffLineHeight),
				ui.WithStyle(ui.NewStyle(ui.Foreground(ui.RGB(239, 68, 68)), ui.FontSize(12))),
			),
		)
	}

	return ui.Row(
		ui.FlexItem(1),
		ui.ItemHeight(float64(dv.viewportH)),
		dv.leftPane,
		dv.gutter,
		dv.rightPane,
		dv.minimap,
	)
}

func (dv *DiffView) computeDiff(ctx context.Context, left, right string) {
	select {
	case <-ctx.Done():
		return
	default:
	}

	if left == "" || right == "" {
		dv.errorSig.Set("no files selected")
		dv.notifyDirty()
		return
	}

	leftIsDir, rightIsDir := isDir(left), isDir(right)
	var result *DiffResult
	var err error

	switch {
	case leftIsDir || rightIsDir:
		result, err = dv.engine.DiffDirs(left, right)
	default:
		result, err = dv.engine.Diff(left, right)
	}

	select {
	case <-ctx.Done():
		return
	default:
	}
	if err != nil {
		dv.errorSig.Set(err.Error())
		dv.notifyDirty()
		return
	}
	dv.diffResult.Set(result)
	dv.notifyDirty()
}

// ScrollBy adjusts the diff offset by delta lines.
func (dv *DiffView) ScrollBy(delta int) {
	off := dv.diffOffset.Get()
	res := dv.diffResult.Get()
	maxOff := 0
	if res != nil {
		visible := dv.viewportH / 20
		if visible < 1 {
			visible = 1
		}
		maxOff = len(res.Lines) - visible
		if maxOff < 0 {
			maxOff = 0
		}
	}

	newOff := off + delta
	if newOff < 0 {
		newOff = 0
	}
	if newOff > maxOff {
		newOff = maxOff
	}
	dv.diffOffset.Set(newOff)
}

func (dv *DiffView) jumpNextHunk() {
	res := dv.diffResult.Get()
	if res == nil {
		return
	}
	off := dv.diffOffset.Get()
	for i := off + 1; i < len(res.Lines); i++ {
		if res.Lines[i].Op == DiffHeader && i > off {
			dv.diffOffset.Set(i)
			return
		}
	}
}

func (dv *DiffView) jumpPrevHunk() {
	res := dv.diffResult.Get()
	if res == nil {
		return
	}
	off := dv.diffOffset.Get()
	for i := off - 1; i >= 0; i-- {
		if res.Lines[i].Op == DiffHeader {
			dv.diffOffset.Set(i)
			return
		}
	}
}

// Result returns the diff result signal for testing.
func (dv *DiffView) Result() *signal.Signal[*DiffResult] {
	return dv.diffResult
}

// Offset returns the offset signal for testing.
func (dv *DiffView) Offset() *signal.Signal[int] {
	return dv.diffOffset
}

// isDir reports whether path is a directory.
func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
