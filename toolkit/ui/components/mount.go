package components

// MountTree recursively creates windows for the node tree through the backend.
func MountTree(backend Backend, root *Node, parent WindowID) error {
	if root == nil {
		return nil
	}
	win, err := backend.CreateWindow(parent, root.Box())
	if err != nil {
		return err
	}
	root.Window = win
	for _, child := range root.Children {
		if child == nil {
			continue
		}
		child.Parent = root
		if err := MountTree(backend, child, win); err != nil {
			return err
		}
	}
	return nil
}

// UnmountTree recursively destroys windows for the node tree through the backend.
func UnmountTree(backend Backend, root *Node) error {
	if root == nil {
		return nil
	}
	for _, child := range root.Children {
		if child == nil {
			continue
		}
		if err := UnmountTree(backend, child); err != nil {
			return err
		}
	}
	if root.Window != 0 {
		if err := backend.DestroyWindow(root.Window); err != nil {
			return err
		}
		root.Window = 0
	}
	return nil
}
