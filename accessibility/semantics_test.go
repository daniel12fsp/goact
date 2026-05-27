package accessibility

import "testing"

func TestNodeZeroValueRole(t *testing.T) {
	t.Parallel()
	var n Node
	if n.Role != RoleUnknown {
		t.Fatalf("expected zero Node.Role to be RoleUnknown (0), got %v", n.Role)
	}
}

func TestNodeZeroValueEnabled(t *testing.T) {
	t.Parallel()
	var n Node
	if n.Enabled {
		t.Fatal("expected zero Node.Enabled to be false")
	}
}

func TestNodeZeroValueFocused(t *testing.T) {
	t.Parallel()
	var n Node
	if n.Focused {
		t.Fatal("expected zero Node.Focused to be false")
	}
}

func TestNodeZeroValueHidden(t *testing.T) {
	t.Parallel()
	var n Node
	if n.Hidden {
		t.Fatal("expected zero Node.Hidden to be false")
	}
}

func TestNodeZeroValueEmptyStrings(t *testing.T) {
	t.Parallel()
	var n Node
	if n.Label != "" {
		t.Fatalf("expected zero Node.Label to be empty, got %q", n.Label)
	}
	if n.Value != "" {
		t.Fatalf("expected zero Node.Value to be empty, got %q", n.Value)
	}
	if n.Description != "" {
		t.Fatalf("expected zero Node.Description to be empty, got %q", n.Description)
	}
}

func TestNewNodeSetsRoleAndLabel(t *testing.T) {
	t.Parallel()
	n := NewNode(RoleButton, "Submit")
	if n.Role != RoleButton {
		t.Fatalf("expected RoleButton, got %v", n.Role)
	}
	if n.Label != "Submit" {
		t.Fatalf("expected label 'Submit', got %q", n.Label)
	}
	if !n.Enabled {
		t.Fatal("NewNode should set Enabled to true by default")
	}
}

func TestIsLeaf(t *testing.T) {
	t.Parallel()
	leaf := NewNode(RoleLabel, "Name")
	if !leaf.IsLeaf() {
		t.Fatal("expected empty children to be leaf")
	}
	parent := NewNode(RoleList, "List")
	parent.Children = append(parent.Children, NewNode(RoleListItem, "Item 1"))
	if parent.IsLeaf() {
		t.Fatal("expected node with children not to be leaf")
	}
}

func TestHasRole(t *testing.T) {
	t.Parallel()
	n := NewNode(RoleHeading, "Title")
	if !n.HasRole(RoleHeading) {
		t.Fatal("expected HasRole(RoleHeading) to be true")
	}
	if n.HasRole(RoleUnknown) {
		t.Fatal("expected HasRole(RoleUnknown) to be false")
	}
}

func TestRoleConstantsDistinct(t *testing.T) {
	t.Parallel()
	roles := []Role{RoleUnknown, RoleButton, RoleLabel, RoleImage, RoleHeading, RoleLink, RoleList, RoleListItem, RoleTextField}
	seen := make(map[Role]bool)
	for _, r := range roles {
		if seen[r] {
			t.Fatalf("duplicate role constant: %v", r)
		}
		seen[r] = true
	}
}

func TestNodeChildrenEmpty(t *testing.T) {
	t.Parallel()
	n := Node{Role: RoleList}
	if n.Children == nil {
		// nil slice is fine — IsLeaf should handle it
	}
	if !n.IsLeaf() {
		t.Fatal("expected nil children to count as leaf")
	}
}
