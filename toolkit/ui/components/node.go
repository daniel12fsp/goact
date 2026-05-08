package components

// Node is a single node in the component tree.
type Node struct {
	ID        string
	Type      string
	Component Component

	// Element is the original element spec, retained for event bubbling
	// so parent chains can be inspected for DSL-level callbacks like onKeyPress.
	Element ElementSpec

	Parent   *Node
	Children []*Node

	Window WindowID
	box    Box
}

// NewNode creates a new tree node with the given id, type, and component.
func NewNode(id, typ string, c Component) *Node {
	return &Node{ID: id, Type: typ, Component: c}
}

// AddChild appends a child node, setting its parent.
func (n *Node) AddChild(child *Node) {
	if child == nil {
		return
	}
	child.Parent = n
	n.Children = append(n.Children, child)
}

// ChildrenCopy returns a shallow copy of the children slice.
func (n *Node) ChildrenCopy() []*Node {
	out := make([]*Node, len(n.Children))
	copy(out, n.Children)
	return out
}

// Box returns the node's layout box.
func (n *Node) Box() Box {
	return n.box
}

func (n *Node) setBox(b Box) {
	n.box = b
}
