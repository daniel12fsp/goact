package layout

import (
	"math"
	"testing"

	"toolkit/cursor"
	"toolkit/flex"
	"toolkit/render"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func rectEqual(a, b flex.Rect) bool {
	return almostEqual(a.X, b.X) && almostEqual(a.Y, b.Y) &&
		almostEqual(a.Width, b.Width) && almostEqual(a.Height, b.Height)
}

// --- Layout tests: flex-backed rect positions ---

func TestLayout_EmptyTree(t *testing.T) {
	tree := render.RenderTree{Root: render.RenderNode{Kind: flex.KindRow}}
	nodes, regions := Layout(tree)
	if len(nodes) != 1 {
		t.Errorf("expected 1 node, got %d", len(nodes))
	}
	if len(regions) != 0 {
		t.Errorf("expected 0 regions, got %d", len(regions))
	}
}

func TestLayout_ChildrenPositionedByFlex(t *testing.T) {
	// A row container with two fixed-width children.
	c1 := render.RenderNode{Kind: render.KindView}
	c2 := render.RenderNode{Kind: render.KindView}
	root := flex.Row(&c1, &c2)

	flex.WithContainer(root, flex.WithSize(200, 100))
	flex.WithItem(&root.Children[0], flex.WithItemWidth(80))
	flex.WithItem(&root.Children[1], flex.WithItemWidth(80))

	nodes, _ := LayoutNode(root, flex.Rect{Width: 200, Height: 100})

	// 3 nodes: root + c1 + c2
	if len(nodes) != 3 {
		t.Fatalf("expected 3 nodes, got %d", len(nodes))
	}

	// Root occupies the full 200x100.
	if !rectEqual(nodes[0].Rect, flex.Rect{X: 0, Y: 0, Width: 200, Height: 100}) {
		t.Errorf("root rect = %+v, want %+v", nodes[0].Rect, flex.Rect{Width: 200, Height: 100})
	}

	// Flex row: each child is 80 wide, aligned to left (flex-start), cross = 100 (stretch).
	want0 := flex.Rect{X: 0, Y: 0, Width: 80, Height: 100}
	want1 := flex.Rect{X: 80, Y: 0, Width: 80, Height: 100}

	if !rectEqual(nodes[1].Rect, want0) {
		t.Errorf("child 0 rect = %+v, want %+v", nodes[1].Rect, want0)
	}
	if !rectEqual(nodes[2].Rect, want1) {
		t.Errorf("child 1 rect = %+v, want %+v", nodes[2].Rect, want1)
	}
}

func TestLayout_ColumnChildren(t *testing.T) {
	c1 := render.RenderNode{Kind: render.KindView}
	c2 := render.RenderNode{Kind: render.KindView}
	root := flex.Col(&c1, &c2)

	flex.WithContainer(root, flex.WithSize(100, 200), flex.WithDirection(flex.DirectionColumn))
	flex.WithItem(&root.Children[0], flex.WithItemHeight(80))
	flex.WithItem(&root.Children[1], flex.WithItemHeight(80))

	nodes, _ := LayoutNode(root, flex.Rect{Width: 100, Height: 200})

	if len(nodes) != 3 {
		t.Fatalf("expected 3 nodes, got %d", len(nodes))
	}

	// Column: items stack vertically.
	want0 := flex.Rect{X: 0, Y: 0, Width: 100, Height: 80}
	want1 := flex.Rect{X: 0, Y: 80, Width: 100, Height: 80}

	if !rectEqual(nodes[1].Rect, want0) {
		t.Errorf("child 0 rect = %+v, want %+v", nodes[1].Rect, want0)
	}
	if !rectEqual(nodes[2].Rect, want1) {
		t.Errorf("child 1 rect = %+v, want %+v", nodes[2].Rect, want1)
	}
}

func TestLayout_NestedFlex(t *testing.T) {
	// Row containing a column. Flex metadata must be registered
	// on the actual slice elements, not on separate variables that
	// get copied into slices (which changes their addresses, breaking
	// the pointer-based flex metadata maps).
	grandchild := render.RenderNode{Kind: render.KindView}
	root := flex.Row(flex.Col(&grandchild))
	flex.WithContainer(root, flex.WithSize(300, 100))
	// Register container on the actual slice element, not on a detached variable.
	flex.WithContainer(&root.Children[0],
		flex.WithDirection(flex.DirectionColumn),
		flex.WithSize(150, 100),
	)
	// Row item config for the column child: width 150.
	flex.WithItem(&root.Children[0], flex.WithItemWidth(150))
	// Column item config for the grandchild: height 50.
	flex.WithItem(&root.Children[0].Children[0], flex.WithItemHeight(50))

	nodes, _ := LayoutNode(root, flex.Rect{Width: 300, Height: 100})

	// 3 nodes: root, child col, grandchild
	if len(nodes) != 3 {
		t.Fatalf("expected 3 nodes, got %d", len(nodes))
	}

	// Child col is at root's allocated position.
	if !rectEqual(nodes[1].Rect, flex.Rect{X: 0, Y: 0, Width: 150, Height: 100}) {
		t.Errorf("child col rect = %+v", nodes[1].Rect)
	}
	// Grandchild is at col's internal position.
	if !rectEqual(nodes[2].Rect, flex.Rect{X: 0, Y: 0, Width: 150, Height: 50}) {
		t.Errorf("grandchild rect = %+v", nodes[2].Rect)
	}
}

// --- Hit region tests ---

func TestHitRegion_Collected(t *testing.T) {
	action := render.ActionID("nav:back")
	c1 := render.RenderNode{
		Kind:         render.KindView,
		EventActions: map[string]render.ActionID{"click": action},
	}
	c2 := render.RenderNode{Kind: render.KindView}
	root := flex.Row(&c1, &c2)

	flex.WithContainer(root, flex.WithSize(200, 100))
	flex.WithItem(&root.Children[0], flex.WithItemWidth(100))
	flex.WithItem(&root.Children[1], flex.WithItemWidth(100))

	_, regions := LayoutNode(root, flex.Rect{Width: 200, Height: 100})

	if len(regions) != 1 {
		t.Fatalf("expected 1 hit region, got %d", len(regions))
	}
	if regions[0].Action != action {
		t.Errorf("region action = %q, want %q", regions[0].Action, action)
	}
}

func TestHitRegion_MultipleNodes(t *testing.T) {
	action1 := render.ActionID("a:first")
	action2 := render.ActionID("b:second")
	c1 := render.RenderNode{
		Kind:         render.KindView,
		EventActions: map[string]render.ActionID{"click": action1},
	}
	c2 := render.RenderNode{
		Kind:         render.KindView,
		EventActions: map[string]render.ActionID{"click": action2},
	}
	root := flex.Row(&c1, &c2)

	flex.WithContainer(root, flex.WithSize(200, 100))
	flex.WithItem(&root.Children[0], flex.WithItemWidth(100))
	flex.WithItem(&root.Children[1], flex.WithItemWidth(100))

	_, regions := LayoutNode(root, flex.Rect{Width: 200, Height: 100})

	if len(regions) != 2 {
		t.Fatalf("expected 2 hit regions, got %d", len(regions))
	}

	// Regions should be in tree-walk order: child 0 then child 1.
	if regions[0].Action != action1 {
		t.Errorf("region[0].Action = %q, want %q", regions[0].Action, action1)
	}
	if regions[1].Action != action2 {
		t.Errorf("region[1].Action = %q, want %q", regions[1].Action, action2)
	}

	// Regions should have correct positions.
	if !rectEqual(regions[0].Rect, flex.Rect{X: 0, Y: 0, Width: 100, Height: 100}) {
		t.Errorf("region[0] rect = %+v", regions[0].Rect)
	}
	if !rectEqual(regions[1].Rect, flex.Rect{X: 100, Y: 0, Width: 100, Height: 100}) {
		t.Errorf("region[1] rect = %+v", regions[1].Rect)
	}
}

func TestHitRegion_ZOrder(t *testing.T) {
	action1 := render.ActionID("a:parent")
	c1 := render.RenderNode{
		Kind:         render.KindView,
		EventActions: map[string]render.ActionID{"click": action1},
	}
	root := flex.Row(&c1)
	flex.WithContainer(root, flex.WithSize(100, 100))
	flex.WithItem(&root.Children[0], flex.WithItemWidth(100))

	_, regions := LayoutNode(root, flex.Rect{Width: 100, Height: 100})

	if len(regions) < 1 {
		t.Fatalf("expected at least 1 hit region, got %d", len(regions))
	}
	// Z increases with depth. Root is z=0, row child c1 is z=1.
	for _, r := range regions {
		if r.Z == 0 {
			t.Errorf("hit region with action %q has Z=0, expected >0 for tree depth", r.Action)
		}
	}
}

func TestHitRegion_PropagatesInputMetadata(t *testing.T) {
	// Verify that TabIndex, ScrollAxis, and CursorShape propagate from RenderNode to HitRegion.
	node := render.RenderNode{
		Kind:         render.KindView,
		EventActions: map[string]render.ActionID{"click": "ui:test"},
		TabIndex:     5,
		ScrollAxis:   int(ScrollVertical),
		CursorShape:  cursor.Text,
	}
	root := flex.Row(&node)
	flex.WithContainer(root, flex.WithSize(100, 100))
	flex.WithItem(&root.Children[0], flex.WithItemWidth(100))

	_, regions := LayoutNode(root, flex.Rect{Width: 100, Height: 100})

	if len(regions) != 1 {
		t.Fatalf("expected 1 hit region, got %d", len(regions))
	}

	r := regions[0]
	if r.TabIndex != 5 {
		t.Errorf("HitRegion.TabIndex = %d, want 5", r.TabIndex)
	}
	if r.ScrollAxis != int(ScrollVertical) {
		t.Errorf("HitRegion.ScrollAxis = %d, want %d", r.ScrollAxis, ScrollVertical)
	}
	if r.CursorShape != cursor.Text {
		t.Errorf("HitRegion.CursorShape = %v, want %v", r.CursorShape, cursor.Text)
	}
}

// --- Table-driven layout tests for row, column, wrap, center ---

type layoutCase struct {
	name      string
	root      *render.RenderNode
	viewport  flex.Rect
	wantRects []flex.Rect
	wantCount int // expected number of PositionedNodes
}

func TestLayoutTable_Row(t *testing.T) {
	// Row with two children, container config via flex.WithContainer.
	c1 := render.RenderNode{Kind: render.KindView}
	c2 := render.RenderNode{Kind: render.KindView}
	root := flex.Row(&c1, &c2)
	flex.WithContainer(root, flex.WithSize(200, 100))
	flex.WithItem(&root.Children[0], flex.WithItemWidth(80))
	flex.WithItem(&root.Children[1], flex.WithItemWidth(80))

	tests := []layoutCase{
		{
			name:     "row two items flex-start",
			root:     root,
			viewport: flex.Rect{Width: 200, Height: 100},
			wantRects: []flex.Rect{
				{X: 0, Y: 0, Width: 200, Height: 100}, // root
				{X: 0, Y: 0, Width: 80, Height: 100},  // child 0
				{X: 80, Y: 0, Width: 80, Height: 100}, // child 1
			},
			wantCount: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodes, _ := LayoutNode(tt.root, tt.viewport)
			if len(nodes) != tt.wantCount {
				t.Fatalf("got %d nodes, want %d", len(nodes), tt.wantCount)
			}
			for i := range tt.wantRects {
				if !rectEqual(nodes[i].Rect, tt.wantRects[i]) {
					t.Errorf("node %d rect = %+v, want %+v", i, nodes[i].Rect, tt.wantRects[i])
				}
			}
		})
	}
}

func TestLayoutTable_Wrap(t *testing.T) {
	// Row with wrap: three items that need to wrap.
	c1 := render.RenderNode{Kind: render.KindView}
	c2 := render.RenderNode{Kind: render.KindView}
	c3 := render.RenderNode{Kind: render.KindView}
	root := flex.Row(&c1, &c2, &c3)
	flex.WithContainer(root, flex.WithSize(100, 100), flex.WithWrap(flex.WrapWrap))
	flex.WithItem(&root.Children[0], flex.WithItemWidth(60), flex.WithItemHeight(40))
	flex.WithItem(&root.Children[1], flex.WithItemWidth(60), flex.WithItemHeight(40))
	flex.WithItem(&root.Children[2], flex.WithItemWidth(60), flex.WithItemHeight(40))

	tests := []layoutCase{
		{
			name:     "wrap three items into three lines",
			root:     root,
			viewport: flex.Rect{Width: 100, Height: 100},
			wantRects: []flex.Rect{
				{X: 0, Y: 0, Width: 100, Height: 100}, // root
				{X: 0, Y: 0, Width: 60, Height: 40},   // child 0 (line 0)
				{X: 0, Y: 40, Width: 60, Height: 40},  // child 1 (line 1)
				{X: 0, Y: 80, Width: 60, Height: 40},  // child 2 (line 2)
			},
			wantCount: 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodes, _ := LayoutNode(tt.root, tt.viewport)
			if len(nodes) != tt.wantCount {
				t.Fatalf("got %d nodes, want %d", len(nodes), tt.wantCount)
			}
			for i := range tt.wantRects {
				if !rectEqual(nodes[i].Rect, tt.wantRects[i]) {
					t.Errorf("node %d rect = %+v, want %+v", i, nodes[i].Rect, tt.wantRects[i])
				}
			}
		})
	}
}

func TestLayoutTable_Center(t *testing.T) {
	// Row with center justification and center alignment.
	c1 := render.RenderNode{Kind: render.KindView}
	c2 := render.RenderNode{Kind: render.KindView}
	root := flex.Row(&c1, &c2)
	flex.WithContainer(root,
		flex.WithSize(300, 200),
		flex.WithJustifyContent(flex.JustifyCenter),
		flex.WithAlignItems(flex.AlignItemsCenter),
	)
	flex.WithItem(&root.Children[0], flex.WithItemWidth(80), flex.WithItemHeight(40))
	flex.WithItem(&root.Children[1], flex.WithItemWidth(60), flex.WithItemHeight(60))

	tests := []layoutCase{
		{
			name:     "row center justify and align",
			root:     root,
			viewport: flex.Rect{Width: 300, Height: 200},
			wantRects: []flex.Rect{
				{X: 0, Y: 0, Width: 300, Height: 200},  // root
				{X: 80, Y: 80, Width: 80, Height: 40},  // child 0
				{X: 160, Y: 70, Width: 60, Height: 60}, // child 1
			},
			wantCount: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodes, _ := LayoutNode(tt.root, tt.viewport)
			if len(nodes) != tt.wantCount {
				t.Fatalf("got %d nodes, want %d", len(nodes), tt.wantCount)
			}
			for i := range tt.wantRects {
				if !rectEqual(nodes[i].Rect, tt.wantRects[i]) {
					t.Errorf("node %d rect = %+v, want %+v", i, nodes[i].Rect, tt.wantRects[i])
				}
			}
		})
	}
}

func TestLayoutTable_Column(t *testing.T) {
	// Column container.
	c1 := render.RenderNode{Kind: render.KindView}
	c2 := render.RenderNode{Kind: render.KindView}
	root := flex.Col(&c1, &c2)
	flex.WithContainer(root,
		flex.WithSize(100, 200),
		flex.WithDirection(flex.DirectionColumn),
		flex.WithAlignItems(flex.AlignItemsStretch),
	)
	flex.WithItem(&root.Children[0], flex.WithItemHeight(80))
	flex.WithItem(&root.Children[1], flex.WithItemHeight(80))

	tests := []layoutCase{
		{
			name:     "column two items stretch",
			root:     root,
			viewport: flex.Rect{Width: 100, Height: 200},
			wantRects: []flex.Rect{
				{X: 0, Y: 0, Width: 100, Height: 200}, // root
				{X: 0, Y: 0, Width: 100, Height: 80},  // child 0
				{X: 0, Y: 80, Width: 100, Height: 80}, // child 1
			},
			wantCount: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodes, _ := LayoutNode(tt.root, tt.viewport)
			if len(nodes) != tt.wantCount {
				t.Fatalf("got %d nodes, want %d", len(nodes), tt.wantCount)
			}
			for i := range tt.wantRects {
				if !rectEqual(nodes[i].Rect, tt.wantRects[i]) {
					t.Errorf("node %d rect = %+v, want %+v", i, nodes[i].Rect, tt.wantRects[i])
				}
			}
		})
	}
}

// --- Measurement cache tests ---

func TestMeasureCache_GetSet(t *testing.T) {
	c := NewMeasureCache[int](10)
	c.Put("key1", 42)
	v, ok := c.Get("key1")
	if !ok {
		t.Fatal("expected key1 to be found")
	}
	if v != 42 {
		t.Errorf("got %v, want 42", v)
	}
}

func TestMeasureCache_Miss(t *testing.T) {
	c := NewMeasureCache[int](10)
	_, ok := c.Get("nonexistent")
	if ok {
		t.Error("expected miss for nonexistent key")
	}
}

func TestMeasureCache_Len(t *testing.T) {
	c := NewMeasureCache[int](5)
	if c.Len() != 0 {
		t.Errorf("initial Len = %d, want 0", c.Len())
	}
	c.Put("a", 1)
	c.Put("b", 2)
	if c.Len() != 2 {
		t.Errorf("Len = %d, want 2", c.Len())
	}
}

func TestMeasureCache_OverflowClears(t *testing.T) {
	max := 3
	c := NewMeasureCache[int](max)

	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("c", 3) // at capacity
	if c.Len() != 3 {
		t.Fatalf("before overflow: Len = %d, want 3", c.Len())
	}

	// Insert one more to trigger overflow
	c.Put("d", 4)

	// After overflow, all old entries should be gone, only "d" remains.
	if c.Len() != 1 {
		t.Errorf("after overflow: Len = %d, want 1", c.Len())
	}

	_, ok := c.Get("a")
	if ok {
		t.Error("expected 'a' to be cleared on overflow")
	}
	v, ok := c.Get("d")
	if !ok {
		t.Fatal("expected 'd' to survive overflow")
	}
	if v != 4 {
		t.Errorf("d value = %v, want 4", v)
	}
}

func TestMeasureCache_OverflowMultipleTimes(t *testing.T) {
	c := NewMeasureCache[int](2)

	c.Put("a", 1) // {a}
	c.Put("b", 2) // {a, b} — at capacity
	c.Put("c", 3) // overflow: clears, only c remains

	if c.Len() != 1 {
		t.Fatalf("after first overflow: Len = %d, want 1", c.Len())
	}
	_, ok := c.Get("a")
	if ok {
		t.Error("expected 'a' to be cleared on overflow")
	}

	// Adding "d" makes 2 entries (equals max) — no overflow.
	c.Put("d", 4)
	if c.Len() != 2 {
		t.Errorf("after second Put: Len = %d, want 2 (within capacity)", c.Len())
	}
	v, ok := c.Get("d")
	if !ok || v != 4 {
		t.Errorf("expected d=4, got ok=%v v=%v", ok, v)
	}
	v, ok = c.Get("c")
	if !ok || v != 3 {
		t.Errorf("expected c=3 to survive, got ok=%v v=%v", ok, v)
	}

	// Adding one more triggers overflow again.
	c.Put("e", 5)
	if c.Len() != 1 {
		t.Errorf("after overflow: Len = %d, want 1", c.Len())
	}
}

func TestMeasureCache_Clear(t *testing.T) {
	c := NewMeasureCache[string](10)
	c.Put("a", "x")
	c.Put("b", "y")
	c.Clear()
	if c.Len() != 0 {
		t.Errorf("after Clear: Len = %d, want 0", c.Len())
	}
	_, ok := c.Get("a")
	if ok {
		t.Error("expected miss after Clear")
	}
}

func TestMeasureCache_ZeroMax(t *testing.T) {
	c := NewMeasureCache[int](0) // should clamp to 1
	c.Put("a", 1)
	c.Put("b", 2) // overflow
	if c.Len() != 1 {
		t.Errorf("Len = %d, want 1", c.Len())
	}
}

// --- ClampAndFloorRect tests ---

func TestClampAndFloorRect_AllPositive(t *testing.T) {
	r := flex.Rect{X: 10.7, Y: 20.3, Width: 100.9, Height: 50.1}
	got := ClampAndFloorRect(r)
	want := flex.Rect{X: 10, Y: 20, Width: 100, Height: 50}
	if got != want {
		t.Errorf("ClampAndFloorRect(%+v) = %+v, want %+v", r, got, want)
	}
}

func TestClampAndFloorRect_AlreadyInteger(t *testing.T) {
	r := flex.Rect{X: 5, Y: 10, Width: 200, Height: 150}
	got := ClampAndFloorRect(r)
	want := flex.Rect{X: 5, Y: 10, Width: 200, Height: 150}
	if got != want {
		t.Errorf("ClampAndFloorRect(%+v) = %+v, want %+v", r, got, want)
	}
}

func TestClampAndFloorRect_NegativeClamped(t *testing.T) {
	r := flex.Rect{X: -5.3, Y: -10.8, Width: -1.0, Height: -0.5}
	got := ClampAndFloorRect(r)
	want := flex.Rect{X: 0, Y: 0, Width: 0, Height: 0}
	if got != want {
		t.Errorf("ClampAndFloorRect(%+v) = %+v, want %+v", r, got, want)
	}
}

func TestClampAndFloorRect_MixedValues(t *testing.T) {
	r := flex.Rect{X: -3.7, Y: 15.2, Width: 45.9, Height: -2.1}
	got := ClampAndFloorRect(r)
	// X: -3.7 -> clamp 0 -> floor 0
	// Y: 15.2 -> floor 15
	// Width: 45.9 -> floor 45
	// Height: -2.1 -> clamp 0 -> floor 0
	want := flex.Rect{X: 0, Y: 15, Width: 45, Height: 0}
	if got != want {
		t.Errorf("ClampAndFloorRect(%+v) = %+v, want %+v", r, got, want)
	}
}

func TestClampAndFloorRect_FractionalFloor(t *testing.T) {
	// Verify floor behavior (not round or ceil).
	r := flex.Rect{X: 5.999, Y: 5.001, Width: 99.999, Height: 0.001}
	got := ClampAndFloorRect(r)
	want := flex.Rect{X: 5, Y: 5, Width: 99, Height: 0}
	if got != want {
		t.Errorf("ClampAndFloorRect(%+v) = %+v, want %+v", r, got, want)
	}
}

func TestClampAndFloorRect_ZeroRect(t *testing.T) {
	r := flex.Rect{X: 0, Y: 0, Width: 0, Height: 0}
	got := ClampAndFloorRect(r)
	want := flex.Rect{X: 0, Y: 0, Width: 0, Height: 0}
	if got != want {
		t.Errorf("ClampAndFloorRect(%+v) = %+v, want %+v", r, got, want)
	}
}

func TestClampAndFloorRect_NegativeZero(t *testing.T) {
	r := flex.Rect{X: math.Copysign(0, -1), Y: math.Copysign(0, -1), Width: math.Copysign(0, -1), Height: math.Copysign(0, -1)}
	got := ClampAndFloorRect(r)
	// math.Floor(-0.0) = -0, but after clamping to 0 it stays 0
	// -0.0 < 0 is false in Go, so it stays -0.0, then math.Floor(-0.0) = -0
	// Let's just check it produces 0 fields.
	if got.X != 0 || got.Y != 0 || got.Width != 0 || got.Height != 0 {
		t.Errorf("ClampAndFloorRect(-0.0 rect) = %+v, want all zeros", got)
	}
}

func TestClampAndFloorRect_DoesNotMutateInput(t *testing.T) {
	original := flex.Rect{X: 1.5, Y: 2.5, Width: 3.5, Height: 4.5}
	copy := original
	_ = ClampAndFloorRect(original)
	if original != copy {
		t.Errorf("ClampAndFloorRect mutated input: was %+v, now %+v", copy, original)
	}
}

func TestClampAndFloorRect_Deterministic(t *testing.T) {
	r := flex.Rect{X: 7.3, Y: 11.8, Width: 42.1, Height: 33.6}
	a := ClampAndFloorRect(r)
	b := ClampAndFloorRect(r)
	if a != b {
		t.Errorf("ClampAndFloorRect not deterministic: %+v != %+v", a, b)
	}
}

// --- PaintOrder metadata tests ---

func TestPaintOrder_DefaultZero(t *testing.T) {
	// Flex items with no explicit order should all have PaintOrder = source index.
	c1 := render.RenderNode{Kind: render.KindView}
	c2 := render.RenderNode{Kind: render.KindView}
	c3 := render.RenderNode{Kind: render.KindView}
	root := flex.Row(&c1, &c2, &c3)
	flex.WithContainer(root, flex.WithSize(300, 100))
	flex.WithItem(&root.Children[0], flex.WithItemWidth(80))
	flex.WithItem(&root.Children[1], flex.WithItemWidth(80))
	flex.WithItem(&root.Children[2], flex.WithItemWidth(80))

	nodes, _ := LayoutNode(root, flex.Rect{Width: 300, Height: 100})

	// nodes[0] = root (PaintOrder=0 by default), nodes[1..3] = children.
	if len(nodes) < 4 {
		t.Fatalf("expected at least 4 nodes (root + 3 children), got %d", len(nodes))
	}
	for i := 1; i <= 3; i++ {
		if nodes[i].PaintOrder != i-1 {
			t.Errorf("child %d PaintOrder = %d, want %d", i-1, nodes[i].PaintOrder, i-1)
		}
	}
}

func TestPaintOrder_OrderedItems(t *testing.T) {
	// Items with CSS order: source[0]=order2, source[1]=order1, source[2]=order3
	// PaintOrder should be: source[0]=1, source[1]=0, source[2]=2
	c1 := render.RenderNode{Kind: render.KindView}
	c2 := render.RenderNode{Kind: render.KindView}
	c3 := render.RenderNode{Kind: render.KindView}
	root := flex.Row(&c1, &c2, &c3)
	flex.WithContainer(root, flex.WithSize(300, 100))
	flex.WithItem(&root.Children[0], flex.WithItemWidth(50), flex.WithItemOrder(2))
	flex.WithItem(&root.Children[1], flex.WithItemWidth(50), flex.WithItemOrder(1))
	flex.WithItem(&root.Children[2], flex.WithItemWidth(50), flex.WithItemOrder(3))

	nodes, _ := LayoutNode(root, flex.Rect{Width: 300, Height: 100})

	if len(nodes) < 4 {
		t.Fatalf("expected at least 4 nodes, got %d", len(nodes))
	}

	want := []int{1, 0, 2} // source[0]=1, source[1]=0, source[2]=2
	for i := 1; i <= 3; i++ {
		if nodes[i].PaintOrder != want[i-1] {
			t.Errorf("child %d PaintOrder = %d, want %d", i-1, nodes[i].PaintOrder, want[i-1])
		}
	}
}

func TestPaintOrder_NonFlexContainer(t *testing.T) {
	// Non-flex containers (stack) should have PaintOrder=0 on all nodes.
	c1 := render.RenderNode{Kind: render.KindView}
	c2 := render.RenderNode{Kind: render.KindView}
	root := &render.RenderNode{
		Kind:     render.KindStack,
		Children: []render.RenderNode{c1, c2},
	}

	nodes, _ := LayoutNode(root, flex.Rect{Width: 100, Height: 100})

	for i, pn := range nodes {
		if pn.PaintOrder != 0 {
			t.Errorf("node %d PaintOrder = %d, want 0 for non-flex container", i, pn.PaintOrder)
		}
	}
}

func TestStackLaterChildPaintPlaneAboveEarlierDescendants(t *testing.T) {
	deep := render.RenderNode{Kind: render.KindText, Text: "deep"}
	for range 5 {
		deep = render.RenderNode{Kind: render.KindView, Children: []render.RenderNode{deep}}
	}
	root := &render.RenderNode{
		Kind: render.KindStack,
		Children: []render.RenderNode{
			deep,
			{Kind: render.KindView, Style: "overlay"},
		},
	}

	nodes, _ := LayoutNode(root, flex.Rect{Width: 100, Height: 100})
	ops := BuildDrawOps(nodes)

	deepZ := -1
	overlayZ := -1
	for _, op := range ops {
		if op.Kind == DrawOpText && op.Data == "deep" {
			deepZ = op.Z
		}
		if op.Kind == DrawOpRect && op.Style == "overlay" {
			overlayZ = op.Z
		}
	}
	if deepZ < 0 || overlayZ < 0 {
		t.Fatalf("missing deep or overlay draw op: deepZ=%d overlayZ=%d", deepZ, overlayZ)
	}
	if overlayZ <= deepZ {
		t.Fatalf("later stack child must paint above earlier descendants: overlayZ=%d deepZ=%d", overlayZ, deepZ)
	}
}

// --- SynthesizeBaseline tests ---

func TestSynthesizeBaseline_ReturnsRealBaseline(t *testing.T) {
	m := IntrinsicMeasurement{FirstBaseline: 15, HasBaseline: true}
	got := SynthesizeBaseline(m, 100)
	if got != 15 {
		t.Errorf("SynthesizeBaseline with real baseline: got %f, want 15", got)
	}
}

func TestSynthesizeBaseline_SynthesizesFromCrossSize(t *testing.T) {
	m := IntrinsicMeasurement{FirstBaseline: 0, HasBaseline: false}
	got := SynthesizeBaseline(m, 80)
	if got != 80 {
		t.Errorf("SynthesizeBaseline without baseline: got %f, want 80 (cross size)", got)
	}
}

func TestSynthesizeBaseline_NegativeCrossSize(t *testing.T) {
	m := IntrinsicMeasurement{FirstBaseline: 0, HasBaseline: false}
	got := SynthesizeBaseline(m, -10)
	if got != 0 {
		t.Errorf("SynthesizeBaseline negative cross: got %f, want 0", got)
	}
}

func TestSynthesizeBaseline_ZeroCrossSize(t *testing.T) {
	m := IntrinsicMeasurement{FirstBaseline: 0, HasBaseline: false}
	got := SynthesizeBaseline(m, 0)
	if got != 0 {
		t.Errorf("SynthesizeBaseline zero cross: got %f, want 0", got)
	}
}

// ── naturalMainSize ──

func TestNaturalMainSize_NilNode(t *testing.T) {
	if got := naturalMainSize(nil, true); got != 0 {
		t.Errorf("naturalMainSize(nil, true) = %f, want 0", got)
	}
}

func TestNaturalMainSize_LeafWithMinWidth(t *testing.T) {
	n := &render.RenderNode{Kind: render.KindText}
	flex.WithItem(n, flex.WithItemMinWidth(80))
	if got := naturalMainSize(n, true); got != 80 {
		t.Errorf("leaf min-width: got %f, want 80", got)
	}
}

func TestNaturalMainSize_LeafNoContent(t *testing.T) {
	n := &render.RenderNode{Kind: render.KindText}
	if got := naturalMainSize(n, true); got != 0 {
		t.Errorf("leaf no content: got %f, want 0", got)
	}
}

func TestNaturalMainSize_TextLeafUsesContentWidth(t *testing.T) {
	n := &render.RenderNode{Kind: render.KindText, Text: "hello"}
	if got := naturalMainSize(n, true); got != 35 {
		t.Errorf("text leaf content width: got %f, want 35", got)
	}
}

func TestNaturalMainSize_TextGlyphAdvancesWin(t *testing.T) {
	n := &render.RenderNode{Kind: render.KindText, Text: "hello", GlyphAdvances: []int{3, 4, 5}}
	if got := naturalMainSize(n, true); got != 12 {
		t.Errorf("text leaf glyph advances: got %f, want 12", got)
	}
}

func TestNaturalMainSize_RowWithExplicitChildren(t *testing.T) {
	c1 := &render.RenderNode{Kind: render.KindView}
	c2 := &render.RenderNode{Kind: render.KindView}
	n := flex.Row(c1, c2)
	flex.WithItem(&n.Children[0], flex.WithItemWidth(50))
	flex.WithItem(&n.Children[1], flex.WithItemWidth(100))
	if got := naturalMainSize(n, true); got != 150 {
		t.Errorf("row with explicit children: got %f, want 150", got)
	}
}

func TestNaturalMainSize_RowWithGap(t *testing.T) {
	c1 := &render.RenderNode{Kind: render.KindView}
	c2 := &render.RenderNode{Kind: render.KindView}
	c3 := &render.RenderNode{Kind: render.KindView}
	n := flex.Row(c1, c2, c3)
	flex.WithContainer(n, flex.WithGap(4))
	flex.WithItem(&n.Children[0], flex.WithItemWidth(30))
	flex.WithItem(&n.Children[1], flex.WithItemWidth(40))
	flex.WithItem(&n.Children[2], flex.WithItemWidth(50))
	if got := naturalMainSize(n, true); got != 128 {
		t.Errorf("row with gap: got %f, want 128", got)
	}
}

func TestNaturalMainSize_RowCountsChildPaddingAndMargin(t *testing.T) {
	n := flex.Row(&render.RenderNode{Kind: render.KindText, Text: "0%"})
	flex.WithItem(&n.Children[0],
		flex.WithItemPaddingTRBL(0, 3, 0, 3),
		flex.WithItemMarginTRBL(0, 2, 0, 4),
	)
	// text content 14 + horizontal padding 6 + horizontal margin 6.
	if got := naturalMainSize(n, true); got != 26 {
		t.Errorf("row child padding/margin: got %f, want 26", got)
	}
}

func TestLayout_AutoSizedRowKeepsChildrenInsideContainerPadding(t *testing.T) {
	n := flex.Row(
		&render.RenderNode{Kind: render.KindImage},
		&render.RenderNode{Kind: render.KindText, Text: "0%"},
	)
	flex.WithContainer(n,
		flex.WithAlignItems(flex.AlignItemsCenter),
		flex.WithGap(8),
		flex.WithPaddingTRBL(0, 3, 0, 3),
	)
	flex.WithItem(&n.Children[0], flex.WithItemWidth(16), flex.WithItemHeight(16))
	flex.WithItem(&n.Children[1], flex.WithItemHeight(16), flex.WithItemPaddingTRBL(0, 3, 0, 3))

	w := naturalMainSize(n, true)
	if w != 50 {
		t.Fatalf("auto row natural width = %f, want 50", w)
	}
	nodes, _ := LayoutNode(n, flex.Rect{Width: w, Height: 28})
	if len(nodes) != 3 {
		t.Fatalf("positioned nodes = %d, want 3", len(nodes))
	}
	if got := nodes[1].Rect; !rectEqual(got, flex.Rect{X: 3, Y: 6, Width: 16, Height: 16}) {
		t.Fatalf("image rect = %+v, want left padding respected", got)
	}
	if got := nodes[2].Rect; !rectEqual(got, flex.Rect{X: 27, Y: 6, Width: 20, Height: 16}) {
		t.Fatalf("text rect = %+v, want padded text after gap", got)
	}
}

func TestNaturalMainSize_RowWithNestedAutoSize(t *testing.T) {
	inner1 := &render.RenderNode{Kind: render.KindView}
	inner2 := &render.RenderNode{Kind: render.KindView}
	innerRow := flex.Row(inner1, inner2)
	flex.WithItem(&innerRow.Children[0], flex.WithItemWidth(72))
	flex.WithItem(&innerRow.Children[1], flex.WithItemWidth(138))

	c2 := &render.RenderNode{Kind: render.KindView}
	outer := flex.Row(innerRow, c2)
	flex.WithItem(&outer.Children[1], flex.WithItemWidth(100))

	if got := naturalMainSize(outer, true); got != 310 {
		t.Errorf("row with nested auto-size: got %f, want 310", got)
	}
}

func TestNaturalMainSize_ColWithExplicitHeights(t *testing.T) {
	c1 := &render.RenderNode{Kind: render.KindView}
	c2 := &render.RenderNode{Kind: render.KindView}
	n := flex.Col(c1, c2)
	flex.WithItem(&n.Children[0], flex.WithItemHeight(60))
	flex.WithItem(&n.Children[1], flex.WithItemHeight(140))
	if got := naturalMainSize(n, false); got != 200 {
		t.Errorf("col with explicit heights: got %f, want 200", got)
	}
}

func TestNaturalMainSize_ColWithCrossGap(t *testing.T) {
	c1 := &render.RenderNode{Kind: render.KindView}
	c2 := &render.RenderNode{Kind: render.KindView}
	c3 := &render.RenderNode{Kind: render.KindView}
	n := flex.Col(c1, c2, c3)
	flex.WithContainer(n, flex.WithCrossGap(8))
	flex.WithItem(&n.Children[0], flex.WithItemHeight(20))
	flex.WithItem(&n.Children[1], flex.WithItemHeight(30))
	flex.WithItem(&n.Children[2], flex.WithItemHeight(10))
	// 20 + 30 + 10 + 2*crossGap(8) = 76
	if got := naturalMainSize(n, false); got != 76 {
		t.Errorf("col with cross gap: got %f, want 76", got)
	}
}

func TestNaturalMainSize_ColInsideRow_NaturalWidth(t *testing.T) {
	// A Col inside a Row: the Col's Width (cross axis for Col, main axis
	// for parent Row) is the max of its children's widths.
	c1 := &render.RenderNode{Kind: render.KindView}
	n := flex.Col(c1)
	flex.WithItem(&n.Children[0], flex.WithItemWidth(100), flex.WithItemHeight(50))
	// naturalMainSize with mainIsWidth=true: the Col's children have Width=100,
	// so max width = 100.
	if got := naturalMainSize(n, true); got != 100 {
		t.Errorf("col inside row width: got %f, want 100", got)
	}
}

func TestNaturalMainSize_EmptyContainer(t *testing.T) {
	n := flex.Row()
	if got := naturalMainSize(n, true); got != 0 {
		t.Errorf("empty row: got %f, want 0", got)
	}
}

func TestLayout_NonFlexViewPaddingAndChildMarginInsetChild(t *testing.T) {
	child := render.RenderNode{Kind: render.KindView}
	root := &render.RenderNode{
		Kind:     render.KindView,
		Children: []render.RenderNode{child},
	}
	flex.WithContainer(root, flex.WithPaddingTRBL(4, 6, 8, 10))
	flex.WithItem(&root.Children[0], flex.WithItemMarginTRBL(1, 2, 3, 4))

	nodes, _ := LayoutNode(root, flex.Rect{Width: 100, Height: 50})
	if len(nodes) != 2 {
		t.Fatalf("positioned nodes = %d, want 2", len(nodes))
	}
	want := flex.Rect{X: 14, Y: 5, Width: 78, Height: 34}
	if got := nodes[1].Rect; !rectEqual(got, want) {
		t.Fatalf("child rect = %+v, want %+v", got, want)
	}
}
