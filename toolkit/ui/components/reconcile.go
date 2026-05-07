package components

// Reconciler applies a layout result to a backend by creating and configuring
// windows.
type Reconciler struct {
	backend Backend
	prev    map[string]WindowID
}

// NewReconciler creates a Reconciler for the given backend.
func NewReconciler(backend Backend) *Reconciler {
	return &Reconciler{backend: backend, prev: make(map[string]WindowID)}
}

// Reconcile applies the layout to the backend, creating or reconfiguring windows.
func (r *Reconciler) Reconcile(root *Node, layout *LayoutResult, parent WindowID) error {
	if root == nil || layout == nil {
		return nil
	}
	for i, node := range layout.Nodes {
		if node == nil {
			continue
		}
		box := layout.Boxes[i]
		if node.Window == 0 {
			win, err := r.backend.CreateWindow(parent, box)
			if err != nil {
				return err
			}
			node.Window = win
			r.prev[node.ID] = win
			continue
		}
		if err := r.backend.ConfigureWindow(node.Window, box); err != nil {
			return err
		}
	}
	_ = root
	return nil
}
