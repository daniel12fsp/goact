package app

import (
	"context"
	"os"

	"toolkit/core"
	"toolkit/signal"
	"toolkit/ui"
)

// DiffView manages the side-by-side diff display with async computation.
type DiffView struct {
	engine     DiffEngine
	leftPath   *signal.Signal[string]
	rightPath  *signal.Signal[string]
	diffResult *signal.Signal[*DiffResult]
	diffOffset *signal.Signal[int]
	viewportH  int
	leftPane   *DiffPane
	rightPane  *DiffPane
	ctx        context.Context
	cancel     context.CancelFunc
	errorSig   *signal.Signal[string]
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
	return dv
}

// NodeIdentity implements core.Target.
func (dv *DiffView) NodeIdentity() string {
	return "diff-view"
}

// HandleEvent implements core.Target.
func (dv *DiffView) HandleEvent(evt core.Event) {
	if evt.Type == core.EventKeyDown {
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
	}
}

// Mount starts async diff computation. Implements ui.MountedComponent.
func (dv *DiffView) Mount(ctx context.Context) error {
	dv.ctx, dv.cancel = context.WithCancel(ctx)
	go dv.computeDiff()
	return nil
}

// Unmount cancels ongoing computation. Implements ui.MountedComponent.
func (dv *DiffView) Unmount() error {
	if dv.cancel != nil {
		dv.cancel()
	}
	return nil
}

// Render returns the side-by-side diff view.
func (dv *DiffView) Render(props any) *ui.Node {
	err := dv.errorSig.Get()
	if err != "" {
		return ui.Col(
			ui.Text("Error: "+err,
				ui.WithStyle(ui.NewStyle(ui.Foreground(ui.RGB(239, 68, 68)))),
			),
		)
	}

	return ui.Row(
		ui.ItemWidth(float64(dv.viewportH)),
		ui.ItemHeight(float64(dv.viewportH)),
		dv.leftPane,
		dv.rightPane,
	)
}

func (dv *DiffView) computeDiff() {
	select {
	case <-dv.ctx.Done():
		return
	default:
	}

	left := dv.leftPath.Get()
	right := dv.rightPath.Get()

	if left == "" || right == "" {
		dv.errorSig.Set("no files selected")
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

	if err != nil {
		dv.errorSig.Set(err.Error())
		return
	}
	dv.diffResult.Set(result)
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
