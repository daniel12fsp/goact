package components

import "context"

// Dispatcher routes events to components using window-indexed node trees.
type Dispatcher struct {
	byWin map[WindowID]*Node
}

// NewDispatcher returns a new event Dispatcher.
func NewDispatcher() *Dispatcher {
	return &Dispatcher{byWin: make(map[WindowID]*Node)}
}

// IndexTree indexes the given node tree by window for fast event dispatch.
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

// Dispatch routes an event to the appropriate component within the indexed tree.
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
