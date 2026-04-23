package display

import "os"

func DetectDisplay() (string, error) {
	if os.Getenv("DISPLAY") != "" {
		return DisplayX11, nil
	}
	return "", ErrNoDisplay
}

func NewDisplayBackend(displayType string) (DisplayBackend, error) {
	switch displayType {
	case DisplayAuto, DisplayX11:
		return NewX11Backend(), nil
	default:
		return NewX11Backend(), nil
	}
}
