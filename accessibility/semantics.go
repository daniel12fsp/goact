// Package accessibility defines skeletal semantic tree contracts
// for building accessibility (a11y) trees.
package accessibility

// Role describes the semantic role of a UI element in the accessibility tree.
type Role uint8

const (
	RoleUnknown     Role = iota
	RoleButton           // interactive button
	RoleLabel            // text label
	RoleImage            // image/graphic
	RoleHeading          // heading text
	RoleLink             // hyperlink
	RoleList             // list container
	RoleListItem         // item within a list
	RoleTextField        // text input field
)

// Node is a single node in the semantic accessibility tree.
type Node struct {
	Role        Role
	Label       string
	Value       string
	Children    []Node
	Enabled     bool
	Focused     bool
	Hidden      bool
	Description string
}

// NewNode creates a semantic node with the given role and label.
func NewNode(role Role, label string) Node {
	return Node{
		Role:    role,
		Label:   label,
		Enabled: true,
	}
}

// IsLeaf returns true if the node has no children.
func (n Node) IsLeaf() bool { return len(n.Children) == 0 }

// HasRole reports whether the node has the given role.
func (n Node) HasRole(r Role) bool { return n.Role == r }
