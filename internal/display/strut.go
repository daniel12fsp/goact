package display

type StrutManager interface {
	SetDockWindow(width, height int, position Position) error
	Clear() error
}
