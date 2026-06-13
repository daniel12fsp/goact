package core

import (
	"testing"

	"toolkit/flex"
	"toolkit/ui"
)

// compile-time check: ensure AppDefinition interface compiles.
type testApp struct {
	defaultWidth  string
	defaultHeight string
}

func (a *testApp) DefaultSize() (string, string)      { return a.defaultWidth, a.defaultHeight }
func (a *testApp) NodeIdentity() string               { return "test" }
func (a *testApp) HandleEvent(Event)                  {}
func (a *testApp) Render(viewport flex.Rect) *ui.Node { return &ui.Node{} }
func (a *testApp) Close() error                       { return nil }

func TestAppDefinitionCompiles(t *testing.T) {
	t.Parallel()
	var _ AppDefinition = &testApp{defaultWidth: "640px", defaultHeight: "480px"}
}

func TestAppDefinitionDefaultSize(t *testing.T) {
	t.Parallel()
	app := &testApp{defaultWidth: "100%", defaultHeight: "32px"}
	w, h := app.DefaultSize()
	if w != "100%" || h != "32px" {
		t.Errorf("DefaultSize = (%q, %q), want (%q, %q)", w, h, "100%", "32px")
	}
}

func TestLaunchConfigValidateMissingWidth(t *testing.T) {
	t.Parallel()
	cfg := LaunchConfig{
		Height: ParseSizeExpr("100", AxisHeight),
	}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for missing width")
	}
}

func TestLaunchConfigValidateMissingHeight(t *testing.T) {
	t.Parallel()
	cfg := LaunchConfig{
		Width: ParseSizeExpr("100", AxisWidth),
	}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for missing height")
	}
}

func TestLaunchConfigValidateValid(t *testing.T) {
	t.Parallel()
	cfg := LaunchConfig{
		Width:  ParseSizeExpr("100", AxisWidth),
		Height: ParseSizeExpr("200", AxisHeight),
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
}

func TestLaunchConfigResolveLaunchSizes(t *testing.T) {
	t.Parallel()
	cfg := LaunchConfig{
		Width:  ParseSizeExpr("50%", AxisWidth),
		Height: ParseSizeExpr("25%", AxisHeight),
	}
	w, h, err := cfg.ResolveLaunchSizes(800, 600)
	if err != nil {
		t.Fatalf("ResolveLaunchSizes: %v", err)
	}
	if w != 400 || h != 150 {
		t.Fatalf("sizes = %dx%d, want 400x150", w, h)
	}
}
