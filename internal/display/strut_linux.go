package display

type X11Strut struct {
	conn interface{}
}

func NewX11Strut() *X11Strut {
	return &X11Strut{}
}

func (s *X11Strut) SetDockWindow(width, height int, position Position) error {
	return nil
}

func (s *X11Strut) Clear() error {
	return nil
}
