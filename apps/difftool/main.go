package main

import (
	"fmt"
	"os"

	difftoolapp "toolkit/apps/difftool/app"
	"toolkit/framework"
)

func main() {
	// Two arguments → diff mode: compare file1 and file2 directly.
	if len(os.Args) == 3 {
		app := difftoolapp.NewMeldWithFiles(os.Args[1], os.Args[2], 600)
		if err := framework.Launch(app, framework.LaunchOpts{
			Diagnostics: hasFlag("--diagnostics"),
		}); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// One argument → file picker rooted at given path.
	// Zero arguments → file picker rooted at current working directory.
	rootPath := "."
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
