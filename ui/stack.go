package ui

// Stack creates a stacking container where children occupy the same
// layout rect and are drawn back-to-front in order (last child on top).
// Unlike Row/Col, Stack does not flex-layout its children — each child
// receives the full container rect. This is the primitive for overlays,
// modals, and freeform positioning.
//
// Arguments follow the same convention as Row/Col: options first, then
// children (*Node, Component, or Func).
func Stack(args ...any) *Node {
	var opts []Option
	var children []any

	for _, a := range args {
		switch v := a.(type) {
		case Option:
			opts = append(opts, v)
		case *Node:
			children = append(children, v)
		case Component:
			children = append(children, v)
		case Func:
			children = append(children, v)
		}
	}

	cfg := applyOpts(opts)

	n := &Node{
		Kind:        KindStack,
		Props:       &stackProps{},
		Children:    children,
		InstanceKey: cfg.instanceKey,
	}
	if hasItemOpts(cfg) {
		n.Item = buildFlexItem(cfg)
	}
	return n
}

type stackProps struct{}
