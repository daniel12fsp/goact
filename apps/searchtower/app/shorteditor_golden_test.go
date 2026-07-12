package app

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"

	automation "toolkit/automation/v2"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/font"
	toolkitimage "toolkit/image"
	"toolkit/layout"
	"toolkit/testkit"
	"toolkit/ui"
)

func shortEditorGoldenPath(name string) string {
	_, f, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(f), "testdata", "golden", name+".png")
}

func newShortEditorGoldenApp(t *testing.T) *App {
	t.Helper()
	actions := []shortAction{{
		Name:        "timestamp",
		Description: "Print a timestamp",
		Options: []shortOption{
			{Name: "format", Flag: "--format", Type: "string", Default: "%Y%m%d_%H%M%S"},
			{Name: "utc", Flag: "--utc", Type: "bool", Default: "false"},
			{Name: "when", Flag: "--when", Type: "string", Default: "now"},
			{Name: "dry-run", Flag: "--dry-run", Type: "bool"},
		},
	}}
	app, _ := newShortTower(t, actions)
	app.openShortEditor(Entry{ID: "timestamp", Kind: kindShort})
	return app
}

func TestShortEditorTwoColumnGolden(t *testing.T) {
	s := newShortEditorAutomationSession(t, automation.BackendHeadless)
	defer finishShortEditorAutomationV2(t, s)

	assertShortEditorGoldenV2(t, s, "searchtower_short_editor_two_column")
}

func TestShortEditorSemanticObservation(t *testing.T) {
	s := newShortEditorAutomationSession(t, automation.BackendHeadless)
	defer finishShortEditorAutomationV2(t, s)

	obs, err := s.Observe(automation.ObserveRequest{})
	if err != nil {
		t.Fatalf("Observe: %v", err)
	}
	for _, want := range []string{"format", "utc", "when", "dry-run", "--format", "--utc", "--when", "--dry-run"} {
		if !shortEditorObservationContains(obs.Root, want) {
			t.Fatalf("semantic observation missing %q", want)
		}
	}
}

func shortEditorObservationContains(n automation.CompactNode, want string) bool {
	if n.Name == want || n.Text == want || n.Value == want {
		return true
	}
	for _, child := range n.Children {
		if shortEditorObservationContains(child, want) {
			return true
		}
	}
	return false
}

func TestShortEditorParametersUseTwoRenderedColumns(t *testing.T) {
	app := newShortEditorGoldenApp(t)
	ops := shortEditorDrawOps(t, app, flex.Rect{Width: 640, Height: 480})

	cases := []struct {
		name string
		flag string
	}{
		{name: "format", flag: "--format"},
		{name: "utc", flag: "--utc"},
		{name: "when", flag: "--when"},
		{name: "dry-run", flag: "--dry-run"},
	}

	var expectedInputX float64
	for i, tc := range cases {
		label, ok := findShortTextOp(ops, tc.name)
		if !ok {
			t.Fatalf("missing rendered parameter name %q", tc.name)
		}
		input, ok := findShortInputOp(ops, tc.flag)
		if !ok {
			t.Fatalf("missing rendered input with placeholder %q", tc.flag)
		}
		minInputX := label.Rect.X + shortFieldLabelWidth + shortFieldColumnGap
		if input.Rect.X < minInputX {
			t.Fatalf("input %q x=%.0f, want >= %.0f after name column; label rect=%+v input rect=%+v",
				tc.flag, input.Rect.X, minInputX, label.Rect, input.Rect)
		}
		if i == 0 {
			expectedInputX = input.Rect.X
			continue
		}
		if input.Rect.X != expectedInputX {
			t.Fatalf("input %q x=%.0f, want aligned x=%.0f", tc.flag, input.Rect.X, expectedInputX)
		}
	}
}

func shortEditorDrawOps(t *testing.T, app *App, vp flex.Rect) []layout.DrawOp {
	t.Helper()
	fontProvider := font.BitmapProvider()
	measurer := layout.NewFontMeasurer(fontProvider)
	tree, _ := ui.Convert(
		app.Render(vp),
		context.Background(),
		toolkitimage.NewLoader(toolkitimage.DefaultProvider()),
		measurer,
	)
	positioned, _ := layout.LayoutNode(&tree.Root, vp)
	return layout.BuildDrawOps(positioned)
}

func findShortTextOp(ops []layout.DrawOp, text string) (layout.DrawOp, bool) {
	for _, op := range ops {
		if op.Kind != layout.DrawOpText {
			continue
		}
		if got, ok := op.Data.(string); ok && got == text {
			return op, true
		}
	}
	return layout.DrawOp{}, false
}

func findShortInputOp(ops []layout.DrawOp, placeholder string) (layout.DrawOp, bool) {
	for _, op := range ops {
		if op.Kind != layout.DrawOpText {
			continue
		}
		data, ok := op.Data.(layout.InputFieldData)
		if !ok {
			continue
		}
		if data.Placeholder == placeholder {
			return op, true
		}
	}
	return layout.DrawOp{}, false
}

func newShortEditorAutomationSession(t *testing.T, mode automation.BackendMode) *automation.Session {
	t.Helper()

	s, err := automation.Start(automation.StartConfig{
		Mode:    mode,
		Width:   640,
		Height:  480,
		Fixture: "short-editor",
		AppFactory: func(string) (core.AppDefinition, error) {
			return newShortEditorGoldenApp(t), nil
		},
	})
	if err != nil {
		t.Fatalf("automation/v2 Start: %v", err)
	}
	return s
}

func assertShortEditorGoldenV2(t *testing.T, s *automation.Session, golden string) {
	t.Helper()

	snap := s.Snapshot()
	if err := testkit.AssertPNGGolden(snap.Pixels, snap.Width, snap.Height, shortEditorGoldenPath(golden)); err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func finishShortEditorAutomationV2(t *testing.T, s *automation.Session) {
	t.Helper()
	if result := s.Finish(); !result.Passed {
		t.Fatalf("automation/v2 Finish: %s", result.Error)
	}
}
