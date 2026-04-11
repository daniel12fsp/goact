package display

func DetectDisplay() (string, error) {
	return DisplayFyne, nil
}

func NewDisplayBackend(displayType string) (DisplayBackend, error) {
	switch displayType {
	case DisplayAuto, DisplayFyne:
		return NewFyneBackend(), nil
	default:
		return NewFyneBackend(), nil
	}
}
