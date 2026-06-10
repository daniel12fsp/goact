package ui

// Stack creates a stacking container where children occupy the same
// layout rect and are drawn back-to-front in order (last child on top).
// Unlike Row/Col, Stack does not flex-layout its children — each child
// receives the full container rect. This is the primitive for overlays,
// modals, and freeform positioning.
func Stack(opts []Option, children ...NodeChild) *Node {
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

func (*stackProps) IsNodeProps() {}
