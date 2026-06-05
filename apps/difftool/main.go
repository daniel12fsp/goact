package main

import (
	"fmt"
	"os"

	difftoolapp "toolkit/apps/difftool/app"
	"toolkit/framework"
)

func main() {
	rootPath := "/"
	if len(os.Args) > 1 {
		rootPath = os.Args[1]
	}

	app := difftoolapp.NewMeld(rootPath, 600)

	if err := framework.Launch(app, framework.LaunchOpts{
		Diagnostics: hasFlag("--diagnostics"),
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
