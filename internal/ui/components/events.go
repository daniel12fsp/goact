package components

import "context"

type Dispatcher struct {
	byWin map[WindowID]*Node
}

func NewDispatcher() *Dispatcher {
	return &Dispatcher{byWin: make(map[WindowID]*Node)}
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
	return false
}
