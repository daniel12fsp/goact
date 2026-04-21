package bar

import (
	"testing"

	"my_bar/internal/ui_toolkit/dsl"
)

const elementTypeWindow = "window"

func TestRenderRoot(t *testing.T) {
	theme := ThemeConfig{
		SeparatorWidth: 10,
		BorderRadius:   5,
	}

	root := RenderRoot(theme)
	if root.Type != elementTypeWindow {
		t.Errorf("expected window type, got %s", root.Type)
	}
}

func TestRenderRootDefaultTheme(t *testing.T) {
	theme := DefaultThemeConfig()
	root := RenderRoot(theme)

	if root.Type != elementTypeWindow {
		t.Errorf("expected window type, got %s", root.Type)
	}
}

func TestDefaultThemeConfigValues(t *testing.T) {
	theme := DefaultThemeConfig()

	if theme.Background == "" {
		t.Error("expected non-empty Background")
	}
	if theme.Foreground == "" {
		t.Error("expected non-empty Foreground")
	}
}

func TestToElementSpecWindow(t *testing.T) {
	el := dsl.Window(map[string]any{"title": "test"})
	spec := toElementSpec(el)

	if spec.Type != elementTypeWindow {
		t.Errorf("expected window type, got %s", spec.Type)
	}
	if spec.Props["title"] != "test" {
		t.Errorf("expected title 'test', got %v", spec.Props["title"])
	}
}

func TestToElementSpecWithChildren(t *testing.T) {
	el := dsl.Window(nil,
		dsl.Text("child1"),
		dsl.Text("child2"),
	)
	spec := toElementSpec(el)

	if len(spec.Children) != 2 {
		t.Errorf("expected 2 children, got %d", len(spec.Children))
	}
}

func TestToElementSpecFlex(t *testing.T) {
	el := dsl.Flex(map[string]any{"direction": "row"})
	spec := toElementSpec(el)

	if spec.Type != "flex" {
		t.Errorf("expected flex type, got %s", spec.Type)
	}
}

func TestToElementSpecText(t *testing.T) {
	el := dsl.Text("hello")
	spec := toElementSpec(el)

	if spec.Type != "text" {
		t.Errorf("expected text type, got %s", spec.Type)
	}
	if spec.Text != "hello" {
		t.Errorf("expected text 'hello', got '%s'", spec.Text)
	}
}

func TestToElementSpecButton(t *testing.T) {
	el := dsl.Button("click me", nil)
	spec := toElementSpec(el)

	if spec.Type != "button" {
		t.Errorf("expected button type, got %s", spec.Type)
	}
	if spec.Text != "click me" {
		t.Errorf("expected text 'click me', got '%s'", spec.Text)
	}
}

func TestToElementSpecNested(t *testing.T) {
	el := dsl.Window(nil,
		dsl.Flex(nil,
			dsl.Text("a"),
			dsl.Text("b"),
		),
	)
	spec := toElementSpec(el)

	if len(spec.Children) != 1 {
		t.Fatal("expected 1 flex child")
	}
	if len(spec.Children[0].Children) != 2 {
		t.Errorf("expected 2 nested text children")
	}
}
