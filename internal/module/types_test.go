package module

import (
	"testing"
)

func TestCapabilityConstants(t *testing.T) {
	caps := []Capability{CapFilesystem, CapNetwork, CapIPC, CapExec}
	expected := []string{"filesystem", "network", "ipc", "exec"}

	for i, cap := range caps {
		if string(cap) != expected[i] {
			t.Errorf("Capability[%d] = %s, want %s", i, cap, expected[i])
		}
	}
}

func TestEventTypeConstants(t *testing.T) {
	events := []EventType{
		EventTypeWorkspaceChange,
		EventTypeWindowFocus,
		EventTypeConfigReload,
		EventTypeDisplayChange,
	}
	expected := []string{
		"workspace_change",
		"window_focus",
		"config_reload",
		"display_change",
	}

	for i, event := range events {
		if string(event) != expected[i] {
			t.Errorf("EventType[%d] = %s, want %s", i, event, expected[i])
		}
	}
}

func TestNodeTypeConstants(t *testing.T) {
	types := []NodeType{NodeContainer, NodeText, NodeIcon, NodeProgress}
	for i, nt := range types {
		if int(nt) != i {
			t.Errorf("NodeType[%d] = %d, want %d", i, nt, i)
		}
	}
}

func TestActionTypeConstants(t *testing.T) {
	types := []ActionType{ActionClick, ActionToggle, ActionCustom}
	for i, at := range types {
		if int(at) != i {
			t.Errorf("ActionType[%d] = %d, want %d", i, at, i)
		}
	}
}

func TestColor(t *testing.T) {
	c := Color{R: 255, G: 128, B: 64, A: 255}
	if c.R != 255 || c.G != 128 || c.B != 64 || c.A != 255 {
		t.Errorf("Color values incorrect")
	}
}

func TestStyle(t *testing.T) {
	color := &Color{R: 255, G: 255, B: 255, A: 255}
	s := Style{
		Color:      color,
		Background: color,
		FontSize:   12,
		FontWeight: 400,
		Padding:    [4]int{1, 2, 3, 4},
		Margin:     [4]int{5, 6, 7, 8},
	}

	if s.FontSize != 12 {
		t.Errorf("FontSize = %d, want 12", s.FontSize)
	}
	if s.Padding[0] != 1 {
		t.Errorf("Padding[0] = %d, want 1", s.Padding[0])
	}
}

func TestNode(t *testing.T) {
	n := &Node{
		Type: NodeText,
		Text: "test",
		Style: Style{
			FontSize: 14,
		},
	}

	if n.Type != NodeText {
		t.Errorf("Node.Type = %d, want %d", n.Type, NodeText)
	}
	if n.Text != "test" {
		t.Errorf("Node.Text = %s, want test", n.Text)
	}
}

func TestRenderTree(t *testing.T) {
	tree := &RenderTree{
		Root: &Node{
			Type: NodeContainer,
			Children: []*Node{
				{Type: NodeText, Text: "child1"},
				{Type: NodeText, Text: "child2"},
			},
		},
	}

	if tree.Root == nil {
		t.Error("Root should not be nil")
	}
	if len(tree.Root.Children) != 2 {
		t.Errorf("Children count = %d, want 2", len(tree.Root.Children))
	}
}

func TestAction(t *testing.T) {
	action := &Action{
		Type:    ActionClick,
		Payload: "workspace:1",
	}

	if action.Type != ActionClick {
		t.Errorf("Action.Type = %d, want %d", action.Type, ActionClick)
	}
	if action.Payload != "workspace:1" {
		t.Errorf("Action.Payload = %s, want workspace:1", action.Payload)
	}
}

func TestEvent(t *testing.T) {
	e := Event{
		Type:    EventTypeWorkspaceChange,
		Payload: "workspace changed",
	}

	if e.Type != EventTypeWorkspaceChange {
		t.Errorf("Event.Type = %s, want workspace_change", e.Type)
	}
}

func TestNodeHasTooltipField(t *testing.T) {
	node := &Node{
		Type:    NodeText,
		Text:    "Test",
		Tooltip: "Test Module Tooltip",
	}

	if node.Tooltip != "Test Module Tooltip" {
		t.Errorf("expected tooltip 'Test Module Tooltip', got %q", node.Tooltip)
	}
}

func TestNodeEmptyTooltip(t *testing.T) {
	node := &Node{
		Type: NodeText,
		Text: "Test",
	}

	if node.Tooltip != "" {
		t.Errorf("expected empty tooltip, got %q", node.Tooltip)
	}
}

func TestRenderTreeWithTooltip(t *testing.T) {
	tree := &RenderTree{
		Root: &Node{
			Type:    NodeContainer,
			Tooltip: "Container Tooltip",
			Children: []*Node{
				{
					Type:    NodeText,
					Text:    "Child",
					Tooltip: "Child Tooltip",
				},
			},
		},
	}

	if tree.Root.Tooltip != "Container Tooltip" {
		t.Errorf("expected root tooltip 'Container Tooltip', got %q", tree.Root.Tooltip)
	}

	if tree.Root.Children[0].Tooltip != "Child Tooltip" {
		t.Errorf("expected child tooltip 'Child Tooltip', got %q", tree.Root.Children[0].Tooltip)
	}
}
