# Diff Tool Demo — Implementation Plan

## Goal

Two-pane side-by-side diff viewer with file picker. Stresses text rendering at scale, virtual scrolling, async diff computation, TreeView with lazy loading, keyboard navigation, and Mount/Unmount transitions.

## Framework Gaps Required (dependencies for this demo)

All dashboard gaps, plus:

| Gap | Implementation |
|-----|---------------|
| Tab/Shift+Tab focus cycling in `EventPipeline` | Wire Tab key to next/prev focusable target via tabIndex or tree order |
| `SelectionModel` in `components/` | Multi-select wrapper: `*signal.Signal[[]string]` for selected IDs, click/ctrl-click/shift-click handling |
| `TreeView[T]` in `components/` | Generic tree component: expand signal, lazy `LoadChildren`, virtual scrolling, SelectionModel integration |

## New Packages

```
components/tree_view.go
components/tree_view_test.go
components/selection_model.go
components/selection_model_test.go
```

Plus all `components/` from dashboard plan (ScrollView, ScrollBar).

## Dependencies

- `github.com/pmezard/go-difflib` — line-level unified diff

## App Structure

```
apps/difftool/
apps/difftool/main.go
apps/difftool/app/
apps/difftool/app/meld.go                  — Meld screen (AppDefinition), owns view signal, centralized keyboard handler
apps/difftool/app/meld_test.go
apps/difftool/app/meld_integration_test.go
apps/difftool/app/file_picker.go           — File picker component (TreeView + SelectionModel)
apps/difftool/app/file_picker_test.go
apps/difftool/app/diff_view.go             — Diff view component (two ScrollViews + shared offset, async compute)
apps/difftool/app/diff_view_test.go
apps/difftool/app/diff_pane.go             — Single diff pane (renders diff hunks as Row-per-line)
apps/difftool/app/diff_pane_test.go
apps/difftool/app/diff_engine.go           — Wraps go-difflib, produces aligned DiffHunk sequence
apps/difftool/app/diff_engine_test.go
apps/difftool/app/doc.go
```

## Interfaces

### DiffEngine output

```go
type DiffOp int
const (
    DiffContext DiffOp = iota
    DiffAdded
    DiffRemoved
    DiffHeader
)

type DiffLine struct {
    Op         DiffOp
    LeftLineNo int    // 0 if no left-side line (added lines)
    RightLineNo int   // 0 if no right-side line (removed lines)
    LeftText   string
    RightText  string
}

type DiffResult struct {
    LeftFile  string
    RightFile string
    Lines     []DiffLine
}

type DiffEngine interface {
    Diff(leftPath, rightPath string) (*DiffResult, error)
}
```

`goDifflibEngine` reads files, runs `difflib.UnifiedDiff`, parses output into `[]DiffLine`.

### Meld screen state

```go
type MeldView string
const (
    MeldViewPicker MeldView = "picker"
    MeldViewDiff   MeldView = "diff"
)
```

Meld screen owns:
- `*signal.Signal[MeldView]` — current view
- `*signal.Signal[string]` — left file path
- `*signal.Signal[string]` — right file path

### TreeView

```go
type TreeNode[T any] struct {
    ID       string
    Data     T
    Children []*TreeNode[T]
}

type TreeView[T any] struct {
    data          *signal.Signal[[]*TreeNode[T]]
    expanded      *signal.Signal[map[string]bool]
    selected     *signal.Signal[[]string]
    scrollOffset  *signal.Signal[int]
    viewportH     int
    renderFn      func(node TreeNode[T], depth int, expanded bool) *ui.Node
    loadFn        func(nodeID string, data T) ([]*TreeNode[T], error)  // nil = no lazy loading
    ctx           context.Context
    cancel        context.CancelFunc
}

func NewTreeView[T any](
    data *signal.Signal[[]*TreeNode[T]],
    expanded *signal.Signal[map[string]bool],
    selected *signal.Signal[[]string],
    scrollOffset *signal.Signal[int],
    viewportHeight int,
    renderFn func(TreeNode[T], int, bool) *ui.Node,
    loadFn func(string, T) ([]*TreeNode[T], error),
) *TreeView[T]

func (tv *TreeView[T]) RenderNode() *ui.Node  // implements ui.Renderer
```

TreeView internally:
1. Reads `expanded` signal to flatten visible tree (depth-first, skipping collapsed branches)
2. Reads `offset` signal, computes visible item range
3. Calls `renderFn` only for visible items
4. If loading children (`loadFn != nil`, children nil, node expanded): spawns goroutine, shows placeholder, updates `data` signal on completion
5. Scrolls entire content; SelectionModel handles clicks on individual items

### SelectionModel

```go
type SelectionModel struct {
    selected *signal.Signal[[]string]
    multi    bool // allow multi-select
}

func NewSelectionModel(selected *signal.Signal[[]string], multi bool) *SelectionModel

// OnClick processes a click on an item ID. Returns true if selection changed.
func (sm *SelectionModel) OnClick(id string, ctrlHeld, shiftHeld bool) bool
```

## Code Direction

### Meld screen (central keyboard handler)

```go
func (m *Meld) HandleEvent(evt core.Event) {
    switch m.view.Get() {
    case MeldViewPicker:
        m.filePicker.HandleEvent(evt)
    case MeldViewDiff:
        m.handleDiffKeys(evt)
    }
}

func (m *Meld) handleDiffKeys(evt core.Event) {
    if evt.Type != core.EventKey { return }
    switch evt.Key {
    case "j", "ArrowDown":    m.diffOffset.Set(m.diffOffset.Get() + 1)
    case "k", "ArrowUp":      m.diffOffset.Set(max(0, m.diffOffset.Get() - 1))
    case "n":                 m.jumpNextHunk()
    case "p":                 m.jumpPrevHunk()
    case "Escape":            m.view.Set(MeldViewPicker)
    case "q":                 // quit via RequestClose
    }
}
```

### DiffView (async compute via Lifecycle)

```go
func (dv *DiffView) Mount(ctx context.Context) error {
    dv.ctx, dv.cancel = context.WithCancel(ctx)
    go dv.computeDiff()
    return nil
}

func (dv *DiffView) computeDiff() {
    select {
    case <-dv.ctx.Done():
        return
    default:
    }
    result, err := dv.engine.Diff(dv.leftPath, dv.rightPath)
    if err != nil {
        dv.diffResult.Set(nil) // error state
        return
    }
    dv.diffResult.Set(result)
}

func (dv *DiffView) Unmount() {
    if dv.cancel != nil { dv.cancel() }
}
```

### DiffPane (renders one side)

```go
func (dp *DiffPane) Render() *ui.Node {
    result := dp.result.Get()
    if result == nil {
        return ui.Text("Computing diff...")
    }
    offset := dp.offset.Get()
    visibleLines := computeVisibleRange(offset, dp.viewportHeight, result.Lines)
    children := make([]any, 0, len(visibleLines))
    for _, line := range visibleLines {
        children = append(children, dp.renderLine(line))
    }
    return ui.Col(children...)
}

func (dp *DiffPane) renderLine(line DiffLine) *ui.Node {
    var bg ui.StyleOption
    switch line.Op {
    case DiffAdded:   bg = ui.Background(greenBg)
    case DiffRemoved: bg = ui.Background(redBg)
    case DiffHeader:  bg = ui.Background(blueBg)
    default:          bg = ui.Background(neutralBg)
    }
    // Gutter (line number) + content text
    lineNo := line.RightLineNo // or LeftLineNo for left pane
    gutterText := fmt.Sprintf("%5d", lineNo)
    contentText := line.RightText // or LeftText for left pane

    return ui.Row(
        ui.WithStyle(bg),
        ui.Text(gutterText, ui.WithStyle(gutterStyle), ui.ItemWidth(40)),
        ui.Text(contentText, ui.WithStyle(textStyle)),
    )
}
```

### FilePicker (TreeView integration)

```go
func NewFilePicker() *FilePicker {
    fp := &FilePicker{
        expanded:  signal.New("picker-expanded", map[string]bool{}),
        selected:  signal.New("picker-selected", []string{}),
        treeData:  signal.New[[]*components.TreeNode[FileInfo]](...),
        scrollOff: signal.New("picker-scroll", 0),
    }
    fp.tree = components.NewTreeView[FileInfo](
        fp.treeData, fp.expanded, fp.selected, fp.scrollOff,
        600, // viewport height
        fp.renderFileNode,
        fp.loadDirectory, // lazy LoadChildren
    )
    return fp
}

func (fp *FilePicker) loadDirectory(nodeID string, info FileInfo) ([]*components.TreeNode[FileInfo], error) {
    entries, err := os.ReadDir(info.Path)
    if err != nil { return nil, err }
    nodes := make([]*components.TreeNode[FileInfo], 0)
    for _, e := range entries {
        nodes = append(nodes, &components.TreeNode[FileInfo]{
            ID:   filepath.Join(info.Path, e.Name()),
            Data: FileInfo{Name: e.Name(), Path: filepath.Join(info.Path, e.Name()), IsDir: e.IsDir()},
        })
    }
    return nodes, nil
}
```

Root node starts with `FileInfo{Name: "/", Path: "/", IsDir: true}`, `Children: nil` (lazy).

### Keyboard handling in file picker

- Up/Down: move selection
- Enter on a file: set as left file (first Enter), then right file (second Enter)
- Enter on a directory: toggle expand
- Tab: toggle between left/right file selection slots
- "Compare" button or Enter with both files selected → `view.Set(MeldViewDiff)`

## Edge Cases

| Area | Edge case | Direction |
|------|-----------|-----------|
| Diff computation | Files don't exist | Engine returns error; DiffView renders error Text |
| Diff computation | Binary files | Engine detects non-UTF8, returns error |
| Diff computation | Empty files | 0 lines — "Files are identical" or empty diff |
| Scroll sync | Added/removed blocks | Gaps show empty lines (placeholder) on the other pane |
| Scroll sync | Scroll past end | Offset clamped to max(0, totalLines - visibleLines) |
| Large diff | 50k+ lines, async compute | DiffView shows placeholder; result signal fires when done; virtual scrolling renders ~40 visible lines |
| File picker | Directory with 10k entries | TreeView virtualizes; only ~30 visible; lazy load on expand |
| File picker | Permission denied on directory | loadDirectory returns error; TreeView shows error indicator |
| Keyboard | j/k while diff computing | Offset changes don't re-render visible content (placeholder stays) |
| Mount/Unmount | Switch picker→diff→picker | FilePicker unmounts, cleans goroutines; DiffView mounts, starts compute; switch back unmounts DiffView (cancel + cleanup) |
| Re-diff | Select new files, trigger diff again | Unmount old DiffView, mount new (fresh ctx, fresh compute) |

## Non-blocking Assumptions

| Assumption | Safe because | Verify |
|-----------|-------------|--------|
| go-difflib handles UTF-8 | Library operates on `[]string` lines; Go reads as UTF-8 | Test with non-ASCII files |
| 8000 Text nodes fits frame budget | Profiling shows layout is O(n) for flex nodes; verify with `--diagnostics` | Run 2000-line diff, check frame time |
| TreeView lazy load races with Unmount | ctx.Done() checked after load completes, before writing signal | Test: expand directory, immediately switch views |
| ScrollView clip rect intersected with parent clips | Layout propagates clip rects top-down; ScrollView bounds computed during layout | Test nested ScrollView (should never happen in this demo) |

## Test Strategy

### Unit Tests

- `DiffEngine`: valid diff, identical files, binary file, missing file
- `DiffPane`: line rendering for each DiffOp, gutter formatting, empty state
- `Meld.HandleEvent`: key routing for each key in each view
- `FilePicker.loadDirectory`: valid dir, empty dir, permission error
- `TreeView`: expand/collapse toggles visibility, lazy load triggers on expand, scroll offset clips visible items

### Integration Tests

- Full flow: open two test fixture files via fake FilePicker → render diff view → verify colored lines
- Scroll sync: scroll diff → verify both panes move together
- View switching: picker → diff → back → verify Mount/Unmount called
- Keyboard nav: j/k/n/p/Esc transitions
- Large diff: 10k-line file diff → verify async compute + virtualization (frame time < 16ms)

## Order / Dependencies

| Step | Depends on | Why |
|------|-----------|-----|
| 1–6. All framework gaps from dashboard plan | — | Shared components + interfaces |
| 7. Tab/Shift+Tab focus cycling | EventPipeline | Keyboard nav |
| 8. `SelectionModel` component | signals | Used by TreeView and FilePicker |
| 9. `TreeView[T]` component | 5, 6, 8, Lifecycle | Virtualized tree with lazy loading |
| 10. `DiffEngine` + go-difflib wrapper | — | Independent |
| 11. `DiffPane` component | 5, 10 | Renders diff content |
| 12. `DiffView` component | 5, 11, Lifecycle | Async compute + panes |
| 13. `FilePicker` component | 9, 8 | Tree-based file navigation |
| 14. `Meld` screen (AppDefinition) | 12, 13, Lifecycle | Composes picker + diff, keyboard handler |
| 15. Integration tests | 14 | End-to-end validation |
| 16. `main.go` | 14 | Binary entry point |

## Validation

- `source`: `AGENTS.md`
- `./verify.sh` — runs all tests, lint, build

## Next Steps

1. Implement all framework gaps from dashboard plan (steps 1–6)
2. Implement Tab/Shift+Tab focus cycling
3. Implement `SelectionModel` in `components/`
4. Implement `TreeView[T]` in `components/`
5. Implement `DiffEngine` with go-difflib
6. Implement `DiffPane` (line rendering, gutter, per-hunk background)
7. Implement `DiffView` (async compute, two-pane layout, shared offset)
8. Implement `FilePicker` (TreeView + SelectionModel + directory loading)
9. Implement `Meld` screen (view signal, centralized keyboard handler)
10. Implement `main.go`
11. Write tests, run `./verify.sh`
