package components

import "testing"

func TestComponentInterface_SatisfiesAllMethods(t *testing.T) {
	var c Component = &mockComponent{}
	if c == nil {
		t.Fatal("expected non-nil component")
	}
}

func TestNodeTree_ImmutableBoundingBox(t *testing.T) {
	n := NewNode("n1", "div", nil)
	if n.Box() != (Box{}) {
		t.Fatalf("expected zero-value box, got %+v", n.Box())
	}

	b := Box{X: 1, Y: 2, W: 3, H: 4}
	n.setBox(b)

	got := n.Box()
	if got != b {
		t.Fatalf("expected box %+v, got %+v", b, got)
	}

	got.X = 99
	if n.Box().X != 1 {
		t.Fatalf("expected node box to remain unchanged, got %+v", n.Box())
	}
}
