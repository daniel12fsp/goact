package display

import "os"

func DetectDisplay() (string, error) {
	if os.Getenv("DISPLAY") != "" {
		return DisplayX11, nil
	}
	return "", ErrNoDisplay
}
