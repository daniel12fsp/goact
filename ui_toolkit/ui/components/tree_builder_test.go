package components

import "testing"

func TestElementToComponent_ContainerTypes(t *testing.T) {
	window := ElementToComponent(ElementSpec{Type: "window"}, nil, nil)
	if window == nil {
		t.Fatal("expected window component")
	}

	flex := ElementToComponent(ElementSpec{Type: "flex"}, nil, nil)
	if flex == nil {
		t.Fatal("expected flex component")
	}
}

func TestBuildComponentTree_AssignsComponents(t *testing.T) {
	root := BuildComponentTree(ElementSpec{
		Type: "window",
		Children: []ElementSpec{{
			Type:     "flex",
			Children: []ElementSpec{{Type: "text", Text: "ok"}},
		}},
	}, nil, nil)

	if root == nil || root.Component == nil {
		t.Fatal("expected root with component")
	}
	if len(root.Children) != 1 || root.Children[0].Component == nil {
		t.Fatal("expected child with component")
	}
}

func TestElementToComponent_Input(t *testing.T) {
	c := ElementToComponent(ElementSpec{Type: "input", Props: map[string]any{"value": "x"}}, nil, nil)
	if c == nil {
		t.Fatal("expected input component")
	}
}

func TestElementToComponent_Dropdown(t *testing.T) {
	c := ElementToComponent(ElementSpec{Type: "dropdown", Props: map[string]any{"items": []string{"a"}}}, nil, nil)
	if c == nil {
		t.Fatal("expected dropdown component")
	}
}

func TestElementToComponent_SearchTower(t *testing.T) {
	c := ElementToComponent(ElementSpec{Type: "searchtower"}, nil, nil)
	if c == nil {
		t.Fatal("expected searchtower component")
	}
}

func TestToStateComponent_PreservesFocusedKeyBehavior(t *testing.T) {
	c := ElementToComponent(ElementSpec{Type: "input", Props: map[string]any{"name": "demo-input"}}, nil, nil)
	stateComp, ok := toStateComponent(c)
	if !ok {
		t.Fatal("expected state component")
	}
	if _, ok := stateComp.(FocusedKeyComponent); !ok {
		t.Fatal("expected focused key behavior to be preserved")
	}
}
