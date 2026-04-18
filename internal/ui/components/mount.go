package components

func MountTree(backend Backend, root *Node, parent WindowID, reg *Registry) error {
	if root == nil {
		return nil
	}
	win, err := backend.CreateWindow(parent, root.Box())
	if err != nil {
		return err
	}
	root.Window = win
	if root.Component != nil && reg != nil {
		reg.Register(win, root.Component)
	}
	for _, child := range root.Children {
		if child == nil {
			continue
		}
		child.Parent = root
		if err := MountTree(backend, child, win, reg); err != nil {
			return err
		}
	}
	return nil
}

func UnmountTree(backend Backend, root *Node, reg *Registry) error {
	if root == nil {
		return nil
	}
	for _, child := range root.Children {
		if child == nil {
			continue
		}
		if err := UnmountTree(backend, child, reg); err != nil {
			return err
		}
	}
	if reg != nil && root.Window != 0 {
		reg.Unregister(root.Window)
	}
	if root.Window != 0 {
		if err := backend.DestroyWindow(root.Window); err != nil {
			return err
		}
		root.Window = 0
	}
	return nil
}
