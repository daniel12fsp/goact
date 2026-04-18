package components

type Node struct {
	ID        string
	Type      string
	Component Component

	Parent   *Node
	Children []*Node

	Window WindowID
	box    Box
}

func NewNode(id, typ string, c Component) *Node {
	return &Node{ID: id, Type: typ, Component: c}
}

func (n *Node) AddChild(child *Node) {
	if child == nil {
		return
	}
	child.Parent = n
	n.Children = append(n.Children, child)
}

func (n *Node) ChildrenCopy() []*Node {
	out := make([]*Node, len(n.Children))
	copy(out, n.Children)
	return out
}

func (n *Node) Box() Box {
	return n.box
}

func (n *Node) setBox(b Box) {
	n.box = b
}
