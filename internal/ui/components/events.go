package components

import "context"

type Dispatcher struct {
	registry *Registry
	byWin    map[WindowID]*Node
}

func NewDispatcher(reg *Registry) *Dispatcher {
	return &Dispatcher{registry: reg, byWin: make(map[WindowID]*Node)}
}

func (d *Dispatcher) IndexTree(root *Node) {
	if root == nil {
		return
	}
	if root.Window != 0 {
		d.byWin[root.Window] = root
	}
	for _, child := range root.Children {
		d.IndexTree(child)
	}
}

func (d *Dispatcher) Dispatch(ctx context.Context, ev Event) bool {
	node := d.byWin[ev.Target]
	for node != nil {
		if node.Component != nil && node.Component.Handle(ctx, ev) {
			return true
		}
		node = node.Parent
	}
	if d.registry != nil {
		if c, ok := d.registry.Lookup(ev.Target); ok && c != nil {
			return c.Handle(ctx, ev)
		}
	}
	return false
}
