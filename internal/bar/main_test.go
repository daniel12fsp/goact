package bar

import (
	"context"
	"testing"

	"my_bar/internal/config"
	uicomponent "my_bar/internal/ui_toolkit/ui/components"
)

func TestBarImplementsComponent(t *testing.T) {
	var _ uicomponent.Component = New(&config.Config{Theme: config.DefaultThemeConfig()}, false, false)
}

func TestBarRender(t *testing.T) {
	b := New(&config.Config{Theme: config.DefaultThemeConfig()}, false, false)
	if err := b.Start(context.Background()); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	defer b.Stop()

	tree, err := b.Render(context.Background())
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("Render returned nil tree")
	}
}
