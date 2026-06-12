package ui

import (
	"context"
	"errors"
	"testing"

	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
)

type sizedComponent struct{}

func (sizedComponent) IsNodeChild() {}
func (sizedComponent) Render(ComponentProps) *Node {
	return Col([]Option{ItemWidth(360), ItemHeight(178)})
}

type lifecycleTestComponent struct {
	mounts   int
	unmounts int
	fail     bool
}

func (c *lifecycleTestComponent) Mount(context.Context) error {
	c.mounts++
	if c.fail {
		return errors.New("mount failed")
	}
	return nil
}

func (c *lifecycleTestComponent) Unmount() error {
	c.unmounts++
	return nil
}

func (c *lifecycleTestComponent) Render(ComponentProps) *Node {
	return Rect(ItemWidth(10), ItemHeight(10))
}

func TestConvertWithMountScopeMountsOnceAcrossConversions(t *testing.T) {
	comp := &lifecycleTestComponent{}
	scope := NewMountScope()
	root := Col(nil, Child(comp))

	for range 2 {
		if _, _, err := ConvertWithMountScope(root, context.Background(), nil, nil, scope); err != nil {
			t.Fatalf("ConvertWithMountScope: %v", err)
		}
	}

	if comp.mounts != 1 {
		t.Fatalf("mounts = %d, want 1", comp.mounts)
	}
	if got := len(scope.Mounted()); got != 1 {
		t.Fatalf("mounted count = %d, want 1", got)
	}
	if err := scope.UnmountAll(); err != nil {
		t.Fatalf("UnmountAll: %v", err)
	}
	if comp.unmounts != 1 {
		t.Fatalf("unmounts = %d, want 1", comp.unmounts)
	}
}

func TestConvertWithMountScopeDoesNotRemountReappearingComponent(t *testing.T) {
	comp := &lifecycleTestComponent{}
	scope := NewMountScope()

	withComp := Col(nil, Child(comp))
	withoutComp := Col(nil)
	if _, _, err := ConvertWithMountScope(withComp, context.Background(), nil, nil, scope); err != nil {
		t.Fatalf("first convert: %v", err)
	}
	if _, _, err := ConvertWithMountScope(withoutComp, context.Background(), nil, nil, scope); err != nil {
		t.Fatalf("empty convert: %v", err)
	}
	if _, _, err := ConvertWithMountScope(withComp, context.Background(), nil, nil, scope); err != nil {
		t.Fatalf("second convert: %v", err)
	}

	if comp.mounts != 1 {
		t.Fatalf("mounts = %d, want 1", comp.mounts)
	}
}

func TestConvertWithMountScopeDoesNotRecordFailedMount(t *testing.T) {
	comp := &lifecycleTestComponent{fail: true}
	scope := NewMountScope()
	root := Col(nil, Child(comp))

	if _, _, err := ConvertWithMountScope(root, context.Background(), nil, nil, scope); err == nil {
		t.Fatal("expected mount error")
	}
	if got := len(scope.Mounted()); got != 0 {
		t.Fatalf("mounted count after failure = %d, want 0", got)
	}

	comp.fail = false
	if _, _, err := ConvertWithMountScope(root, context.Background(), nil, nil, scope); err != nil {
		t.Fatalf("retry convert: %v", err)
	}
	if comp.mounts != 2 {
		t.Fatalf("mount attempts = %d, want 2", comp.mounts)
	}
	if got := len(scope.Mounted()); got != 1 {
		t.Fatalf("mounted count after retry = %d, want 1", got)
	}
}

func TestConvertFlexContainerFocusProps(t *testing.T) {
	t.Parallel()

	root := Col([]Option{
		WithInstanceKey("pane-left"),
		WithTabIndex(2),
		WithAutoFocus(),
		WithFocused(NewStyle(Background(RGB(1, 2, 3)))),
		WithFocusVisible(NewStyle(Border(RGB(4, 5, 6), 1))),
	})

	tree, _ := Convert(root, context.Background(), nil, nil)
	if tree.Root.InstanceKey != "pane-left" {
		t.Fatalf("InstanceKey = %q, want pane-left", tree.Root.InstanceKey)
	}
	if tree.Root.TabIndex != 2 {
		t.Fatalf("TabIndex = %d, want 2", tree.Root.TabIndex)
	}
	if !tree.Root.AutoFocus {
		t.Fatal("AutoFocus should propagate to flex container render node")
	}
	if tree.Root.NodeStatus&render.StatusFocused != 0 {
		t.Fatal("AutoFocus should not set focused status before pipeline focus state")
	}
	if tree.Root.FocusedStyle == "" {
		t.Fatal("FocusedStyle should be registered on flex container")
	}
	if tree.Root.FocusVisibleStyle == "" {
		t.Fatal("FocusVisibleStyle should be registered on flex container")
	}

	_, regions := layout.LayoutNode(&tree.Root, flex.Rect{Width: 100, Height: 40})
	if len(regions) != 1 {
		t.Fatalf("regions = %d, want 1", len(regions))
	}
	if !regions[0].Focusable || !regions[0].AutoFocus || regions[0].TabIndex != 2 {
		t.Fatalf("region focus metadata = focusable:%v auto:%v tab:%d", regions[0].Focusable, regions[0].AutoFocus, regions[0].TabIndex)
	}
}

func TestConvertTintsImagePixelsFromForeground(t *testing.T) {
	t.Parallel()

	root := Image("icon.svg",
		WithStyle(NewStyle(Foreground(RGBA(10, 20, 30, 128)))),
	)
	loader := func(string) ([]byte, int, int, error) {
		return []byte{
			255, 255, 255, 255,
			255, 255, 255, 128,
			0, 0, 0, 0,
		}, 3, 1, nil
	}

	tree, _ := Convert(root, context.Background(), loader, nil)
	got := tree.Root.ImagePixels
	want := []byte{
		10, 20, 30, 128,
		10, 20, 30, 64,
		0, 0, 0, 0,
	}
	if len(got) != len(want) {
		t.Fatalf("ImagePixels len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ImagePixels[%d] = %d, want %d; got=%v", i, got[i], want[i], got)
		}
	}
}

func TestConvertPreservesFlexItemMetadataAfterResolve(t *testing.T) {
	t.Parallel()

	root := Col([]Option{
		JustifyContent(flex.JustifyCenter),
		AlignItems(flex.AlignItemsCenter),
	}, sizedComponent{})

	tree, _ := Convert(root, context.Background(), nil, nil)
	if len(tree.Root.Children) != 1 {
		t.Fatalf("root children = %d, want 1", len(tree.Root.Children))
	}

	item := flex.ItemFor(&tree.Root.Children[0])
	if item.Width != 360 || item.Height != 178 {
		t.Fatalf("child flex item = %+v, want width=360 height=178", item)
	}

	positioned, _ := layout.LayoutNode(&tree.Root, flex.Rect{Width: 640, Height: 480})
	if len(positioned) < 2 {
		t.Fatalf("positioned nodes = %d, want >= 2", len(positioned))
	}
	got := positioned[1].Rect
	want := flex.Rect{X: 140, Y: 151, Width: 360, Height: 178}
	if got != want {
		t.Fatalf("child rect = %+v, want %+v", got, want)
	}
}

func TestConvertStylePaddingInsetsFlexContainerChildren(t *testing.T) {
	t.Parallel()

	root := Row([]Option{
		WithStyle(NewStyle(PaddingTRBL(4, 6, 8, 10))),
	}, Rect(ItemWidth(20), ItemHeight(10)))

	tree, _ := Convert(root, context.Background(), nil, nil)
	container := flex.ContainerFor(&tree.Root)
	if container.Padding != [4]float64{4, 6, 8, 10} {
		t.Fatalf("container padding = %+v, want [4 6 8 10]", container.Padding)
	}

	positioned, _ := layout.LayoutNode(&tree.Root, flex.Rect{Width: 100, Height: 50})
	if len(positioned) < 2 {
		t.Fatalf("positioned nodes = %d, want >= 2", len(positioned))
	}
	want := flex.Rect{X: 10, Y: 4, Width: 20, Height: 10}
	if positioned[1].Rect != want {
		t.Fatalf("child rect = %+v, want %+v", positioned[1].Rect, want)
	}
}

func TestConvertViewStylePaddingAndChildMarginReachLayoutAndDrawOps(t *testing.T) {
	t.Parallel()

	root := View([]NodeChild{
		Rect(WithStyle(NewStyle(Background(RGB(30, 41, 59)), Margin(3)))),
	}, WithStyle(NewStyle(Background(RGB(15, 23, 42)), PaddingTRBL(4, 6, 8, 10))))

	tree, _ := Convert(root, context.Background(), nil, nil)
	positioned, _ := layout.LayoutNode(&tree.Root, flex.Rect{Width: 100, Height: 50})
	if len(positioned) != 2 {
		t.Fatalf("positioned nodes = %d, want 2", len(positioned))
	}
	want := flex.Rect{X: 13, Y: 7, Width: 78, Height: 32}
	if got := positioned[1].Rect; got != want {
		t.Fatalf("view child rect = %+v, want %+v", got, want)
	}

	ops := layout.BuildDrawOps(positioned)
	var childRect flex.Rect
	for _, op := range ops {
		if op.Kind == layout.DrawOpRect && op.Rect == want {
			childRect = op.Rect
			break
		}
	}
	if childRect != want {
		t.Fatalf("no child draw rect at %+v; ops=%+v", want, ops)
	}
}

func TestConvertStyleMarginAffectsFlexItemLayout(t *testing.T) {
	t.Parallel()

	root := Row(nil,
		Rect(WithStyle(NewStyle(Margin(5))), ItemWidth(20), ItemHeight(10)),
		Rect(ItemWidth(20), ItemHeight(10)),
	)

	tree, _ := Convert(root, context.Background(), nil, nil)
	item := flex.ItemFor(&tree.Root.Children[0])
	if item.Margin != [4]float64{5, 5, 5, 5} {
		t.Fatalf("item margin = %+v, want all 5", item.Margin)
	}

	positioned, _ := layout.LayoutNode(&tree.Root, flex.Rect{Width: 100, Height: 30})
	if len(positioned) < 3 {
		t.Fatalf("positioned nodes = %d, want >= 3", len(positioned))
	}
	if positioned[1].Rect.X != 5 || positioned[2].Rect.X != 30 {
		t.Fatalf("child x positions = %v/%v, want 5/30", positioned[1].Rect.X, positioned[2].Rect.X)
	}
}

func TestConvertFlexContainerStyleMarginAffectsParentLayout(t *testing.T) {
	t.Parallel()

	root := Row(nil,
		Row([]Option{WithStyle(NewStyle(Margin(5))), ItemWidth(20), ItemHeight(10)}),
		Rect(ItemWidth(20), ItemHeight(10)),
	)

	tree, _ := Convert(root, context.Background(), nil, nil)
	item := flex.ItemFor(&tree.Root.Children[0])
	if item.Margin != [4]float64{5, 5, 5, 5} {
		t.Fatalf("row item margin = %+v, want all 5", item.Margin)
	}

	positioned, _ := layout.LayoutNode(&tree.Root, flex.Rect{Width: 100, Height: 30})
	if len(positioned) < 3 {
		t.Fatalf("positioned nodes = %d, want >= 3", len(positioned))
	}
	if positioned[1].Rect.X != 5 || positioned[2].Rect.X != 30 {
		t.Fatalf("row child x positions = %v/%v, want 5/30", positioned[1].Rect.X, positioned[2].Rect.X)
	}
}
