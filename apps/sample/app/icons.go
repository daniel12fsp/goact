package app

import (
	"path/filepath"
	"runtime"
)

// IconMicActiveSource resolves to the microphone-active.svg asset path.
var IconMicActiveSource = iconPath("microphone-active.svg")

func iconPath(name string) string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return filepath.Join("assets", "icons", name)
	}
	return filepath.Join(filepath.Dir(file), "..", "assets", "icons", name)
}
