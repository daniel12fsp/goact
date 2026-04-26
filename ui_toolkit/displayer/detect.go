package display

import "os"

func DetectDisplay() (string, error) {
	if os.Getenv("UI_TOOLKIT_PNG_OUTPUT") != "" {
		return DisplayPNG, nil
	}
	if os.Getenv("DISPLAY") != "" {
		return DisplayX11, nil
	}
	return "", ErrNoDisplay
}
