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
