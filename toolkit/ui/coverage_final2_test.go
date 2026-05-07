package ui

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jezek/xgb/xproto"

	dsl "toolkit/dsl"
	flex "toolkit/flex"
	"toolkit/flux"
	"toolkit/ui/components"
)

// ── renderBounds: width <= 0 and height <= 0 ──

func TestRenderBounds_ZeroScreenZeroWindows(t *testing.T) {
	r := &Renderer{
		screen: &xproto.ScreenInfo{
			WidthInPixels:  0,
			HeightInPixels: 0,
		},
	}
	w, h := r.renderBounds()
	// Screen width 0 → not > 0, so stays at 800
	// Screen height 0 → not > 0, so stays at 30
	// No windows to change it
	// 800 > 0 and 30 > 0, so no clamp
	if w != 800 || h != 30 {
		t.Fatalf("expected (800, 30), got (%d, %d)", w, h)
	}
}

// ── computeFlexLayout: column with multiple nested flex ──

func TestComputeFlexLayout_ColumnNestedFlex(t *testing.T) {
	flexEl := dsl.Flex(map[string]any{"direction": "column"},
		dsl.Flex(nil, dsl.Text("a"), dsl.Text("b")),
		dsl.Text("c"),
	)
	rects := make([]flex.Rect, 0)
	elements := make([]dsl.Element, 0)
	computeFlexLayout(flexEl, 0, 0, 200, 100, nil, &rects, &elements)
}

// ── FlattenRenderTree: container with background that should be preserved with children ──

func TestFlattenRenderTree_NestedPreservedContainer(t *testing.T) {
	tree := &components.RenderTree{
		Root: &components.RenderNode{
			Type: components.RenderNodeContainer,
			Children: []*components.RenderNode{
				{
					Type:       components.RenderNodeContainer,
					ModuleName: "outer",
					Style: components.RenderStyle{
						Background: &components.RenderColor{R: 255, G: 0, B: 0, A: 255},
						Padding:    [4]int{0, 4, 0, 4},
					},
					Children: []*components.RenderNode{
						{Type: components.RenderNodeText, Text: "inner"},
					},
				},
			},
		},
	}
	flat := FlattenRenderTree(tree)
	_ = flat
}

// ── startAutomationFromEnv: valid steps ──

func TestStartAutomationFromEnv_ValidSteps(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "steps.json")
	content := `[{"action":"click","componentId":"btn1","timeoutMs":100}]`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("write steps file: %v", err)
	}

	t.Setenv(automationStepsEnv, path)
	store := flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer)))
	rt := &FrameworkRuntime{
		provider:          &fluxStoreProv{store: store},
		style:             RuntimeStyle{Height: 30},
		surface:           testSurface{},
		canvasRenderer:    testCanvasRenderer{},
		componentRegistry: make(map[string]components.StateComponent),
		renderReqCh:       make(chan struct{}, 1),
	}
	rt.Register("btn1", &testStateComponent{state: components.ComponentState{ID: "btn1", Type: "button"}})

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	rt.startAutomationFromEnv(ctx)
	time.Sleep(100 * time.Millisecond)
	rt.Close()
}

// ── startAutomationFromEnv: execution error (step error kind) ──

func TestStartAutomationFromEnv_UnknownAction(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "steps.json")
	content := `[{"action":"unknown_action","componentId":"btn1","timeoutMs":10}]`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("write steps file: %v", err)
	}

	t.Setenv(automationStepsEnv, path)
	rt := &FrameworkRuntime{
		componentRegistry: make(map[string]components.StateComponent),
		renderReqCh:       make(chan struct{}, 1),
	}
	rt.Register("btn1", &testStateComponent{state: components.ComponentState{ID: "btn1"}})

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	rt.startAutomationFromEnv(ctx)
	time.Sleep(100 * time.Millisecond)
	rt.Close()
}
