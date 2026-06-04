package ui

// Resolve walks the node tree, rendering any Component or Func references
// into concrete *Node values. The returned tree contains only *Node.
// Components are rendered via their Render method; Funcs are called directly.
func Resolve(n *Node) *Node {
	if n == nil {
		return nil
	}
	return resolveNode(n)
}

func resolveNode(n *Node) *Node {
	if n == nil {
		return nil
	}

	// Deep copy the node structure except Children
	out := &Node{
		Kind:        n.Kind,
		Props:       n.Props,
		Item:        n.Item,
		InstanceKey: n.InstanceKey,
	}

	// Resolve children
	if len(n.Children) > 0 {
		out.Children = make([]any, 0, len(n.Children))
		for _, child := range n.Children {
			resolved := resolveChild(child)
			if resolved != nil {
				out.Children = append(out.Children, resolved)
			}
		}
	}

	return out
}

func resolveChild(child any) *Node {
	switch v := child.(type) {
	case *Node:
		return resolveNode(v)

	case Component:
		n := v.Render(nil)
		if n != nil {
			if ident, ok := v.(interface{ NodeIdentity() string }); ok {
				n.InstanceKey = InstanceKey(ident.NodeIdentity())
			}
			return resolveNode(n)
		}
		return nil

	case Func:
		return resolveNode(v())

	default:
		return nil
	}
}
