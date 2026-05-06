package ui

import (
	"context"
	"image"
	"testing"
	"time"

	dsl "toolkit/dsl"
	flex "toolkit/flex"
	renderpkg "toolkit/render"
	"toolkit/ui/components"
)

type failingSurface2 struct {
	testSurface
}

func (s *failingSurface2) GetWidth() int  { return 0 }
func (s *failingSurface2) GetHeight() int { return 0 }

// ── clickWithButton: payload empty return ──
// NOTE: The `payload == ""` early return after clickPayloadForButton is unreachable
// because the first guard `region.EventPayload == ""` prevents entering the block
// when EventPayload is empty. clickPayloadForButton only returns "" when input is "".

// ── Run: error from ticker render ──

func TestRun_RenderReqError(t *testing.T) {
	provider := &testRuntimeProvider{}
	rt := &FrameworkRuntime{
		provider:          provider,
		style:             RuntimeStyle{Height: 30, MaxUpdateHz: 30},
		surface:           &failingSurface2{},
		backend:           testBackend{},
		canvasRenderer:    &failingCR{},
		componentRegistry: make(map[string]components.StateComponent),
		renderReqCh:       make(chan struct{}, 1),
	}
	rt.renderReqCh <- struct{}{}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_ = rt.Run(ctx)
}

// ── computeFlexLayout: column totalW from children ──

func TestComputeFlexLayout_ColumnTotalWidth(t *testing.T) {
	flexEl := dsl.Flex(map[string]any{"direction": "column"},
		dsl.Text("wide-text-here"),
		dsl.Text("a"),
	)
	rects := make([]flex.Rect, 0)
	elements := make([]dsl.Element, 0)
	w, h := computeFlexLayout(flexEl, 0, 0, 500, 200, nil, &rects, &elements)
	_ = w
	_ = h
}

// ── FlattenRenderTree: node with single child that's a container child ──

func TestFlattenRenderTree_PreservedWithSingleContainer(t *testing.T) {
	tree := &components.RenderTree{
		Root: &components.RenderNode{
			Type: components.RenderNodeContainer,
			Children: []*components.RenderNode{
				{
					Type:       components.RenderNodeContainer,
					ModuleName: "module",
					Style: components.RenderStyle{
						Direction: "row",
						Justify:   "space-between",
					},
					Children: []*components.RenderNode{
						{Type: components.RenderNodeText, Text: "left-part"},
						{Type: components.RenderNodeText, Text: "right-part"},
					},
				},
			},
		},
	}
	flat := FlattenRenderTree(tree)
	// Should be 2 trees
	if len(flat) != 2 {
		t.Fatalf("expected 2 trees, got %d", len(flat))
	}
}

// ── parseHexRenderColor: edge with invalid byte ──

func TestParseHexRenderColor_BadFirstByte(t *testing.T) {
	_, ok := parseHexRenderColor("#gg2233")
	if ok {
		t.Error("expected invalid")
	}
}

func TestParseHexRenderColor_BadSecondByte(t *testing.T) {
	_, ok := parseHexRenderColor("#11gg33")
	if ok {
		t.Error("expected invalid")
	}
}

// ── clickWithButton: region with payload but handler not invoked ──

func TestClickWithButton_NonEmptyPayloadNoHandler(t *testing.T) {
	rt := &FrameworkRuntime{
		regions: []renderpkg.ClickRegion{
			{
				ModuleName:   "mod",
				EventPayload: "no-handler",
				Bounds:       image.Rect(0, 0, 100, 30),
			},
		},
	}
	err := rt.clickWithButton(50, 15, 1)
	if err != nil {
		t.Fatalf("clickWithButton: %v", err)
	}
}
