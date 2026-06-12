package main

import (
	"fmt"
	"os"

	sampleapp "toolkit/apps/sample/app"
	"toolkit/framework"
)

func main() {
	screen := sampleapp.NewSampleScreen()

	if err := framework.Launch(screen, framework.LaunchOpts{
		Diagnostics: hasFlag("--diagnostics"),
		AssetDir:    "apps/sample/assets/icons",
	}); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func hasFlag(name string) bool {
	for _, a := range os.Args[1:] {
		if a == name {
			return true
		}
	}
	return false
}
