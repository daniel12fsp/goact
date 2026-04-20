package ui

import (
	"context"
	"image"
	"testing"
	"time"

	module "my_bar/internal/bar/components"
	"my_bar/internal/config"
	dsl "my_bar/internal/ui_toolkit/dsl"
	renderpkg "my_bar/internal/ui_toolkit/render"
)

func TestRuntimeStyleFromRoot_AppliesWindowStyle(t *testing.T) {
	root := dsl.Window(map[string]any{
		"height": 30,
		"style": map[string]any{
			"position":    "bottom",
			"font":        "FiraCode Nerd Font",
			"maxUpdateHz": 30,
		},
	})

	style := runtimeStyleFromRoot(root)
	if style.Position != "bottom" {
		t.Fatalf("position = %q, want %q", style.Position, "bottom")
	}
	if style.Font != "FiraCode Nerd Font" {
		t.Fatalf("font = %q, want %q", style.Font, "FiraCode Nerd Font")
	}
	if style.MaxUpdateHz != 30 {
		t.Fatalf("maxUpdateHz = %d, want %d", style.MaxUpdateHz, 30)
	}
}

func TestFrameworkRuntimeClick_DispatchesModuleEvent(t *testing.T) {
	provider := &stubRuntimeProvider{dispatchHandled: true}
	rt := &FrameworkRuntime{provider: provider}
	rt.regions = []renderpkg.ClickRegion{{
		Bounds:       image.Rect(0, 0, 20, 20),
		EventPayload: "2",
		Interactive:  true,
		ModuleName:   "workspace",
	}}

	if err := rt.click(5, 5); err != nil {
		t.Fatalf("click returned error: %v", err)
	}

	if provider.dispatchCalls != 1 {
		t.Fatalf("dispatchCalls = %d, want 1", provider.dispatchCalls)
	}
	if provider.lastModule != "workspace" {
		t.Fatalf("module = %q, want %q", provider.lastModule, "workspace")
	}
	if provider.lastPayload != "2" {
		t.Fatalf("payload = %q, want %q", provider.lastPayload, "2")
	}
}

func TestFrameworkRuntimeClick_FallsBackToGlobalHandler(t *testing.T) {
	ResetClickHandlers()
	defer ResetClickHandlers()

	provider := &stubRuntimeProvider{dispatchHandled: false}
	rt := &FrameworkRuntime{provider: provider}
	rt.regions = []renderpkg.ClickRegion{{
		Bounds:       image.Rect(0, 0, 20, 20),
		EventPayload: "global-payload",
		Interactive:  true,
		ModuleName:   "workspace",
	}}

	called := make(chan struct{}, 1)
	RegisterClickHandler("global-payload", func() {
		called <- struct{}{}
	})

	if err := rt.click(10, 10); err != nil {
		t.Fatalf("click returned error: %v", err)
	}

	select {
	case <-called:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("expected global click handler to be called")
	}
}

func TestModuleLeftBound(t *testing.T) {
	regions := []renderpkg.ClickRegion{
		{Bounds: image.Rect(120, 0, 140, 30), ModuleName: "traybar"},
		{Bounds: image.Rect(90, 0, 110, 30), ModuleName: "traybar"},
		{Bounds: image.Rect(10, 0, 20, 30), ModuleName: "workspace"},
	}

	x, ok := moduleLeftBound(regions, "traybar")
	if !ok {
		t.Fatal("expected traybar bound")
	}
	if x != 90 {
		t.Fatalf("left bound = %d, want 90", x)
	}
}

func TestModuleLeftBound_NotFound(t *testing.T) {
	regions := []renderpkg.ClickRegion{
		{Bounds: image.Rect(10, 0, 20, 30), ModuleName: "workspace"},
	}

	_, ok := moduleLeftBound(regions, "traybar")
	if ok {
		t.Fatal("expected no traybar bound")
	}
}

type stubRuntimeProvider struct {
	dispatchHandled bool
	dispatchCalls   int
	lastModule      string
	lastPayload     string
}

func (s *stubRuntimeProvider) Render(context.Context) (*module.RenderTree, error) {
	return &module.RenderTree{Root: &module.Node{Type: module.NodeContainer}}, nil
}

func (s *stubRuntimeProvider) RuntimeRoot() dsl.Element {
	return dsl.Window(map[string]any{"height": 30})
}

func (s *stubRuntimeProvider) ThemeConfig() config.ThemeConfig {
	return config.DefaultThemeConfig()
}

func (s *stubRuntimeProvider) DispatchModuleEvent(ctx context.Context, moduleName, payload string) bool {
	_ = ctx
	s.dispatchCalls++
	s.lastModule = moduleName
	s.lastPayload = payload
	return s.dispatchHandled
}
