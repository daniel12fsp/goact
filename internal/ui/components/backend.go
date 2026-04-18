package components

type Backend interface {
	CreateWindow(parent WindowID, box Box) (WindowID, error)
	DestroyWindow(id WindowID) error
	ConfigureWindow(id WindowID, box Box) error
	SetParent(child, parent WindowID) error
}
