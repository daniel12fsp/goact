package components

type Reconciler struct {
	backend Backend
	prev    map[string]WindowID
}

func NewReconciler(backend Backend) *Reconciler {
	return &Reconciler{backend: backend, prev: make(map[string]WindowID)}
}

func (r *Reconciler) Reconcile(root *Node, layout *LayoutResult, reg *Registry, parent WindowID) error {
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
			if node.Component != nil && reg != nil {
				reg.Register(win, node.Component)
			}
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
