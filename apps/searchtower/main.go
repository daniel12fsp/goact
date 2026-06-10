package main

import (
	"fmt"
	"os"

	searchtower "toolkit/apps/searchtower/app"
	"toolkit/framework"
)

func main() {
	tower := searchtower.NewSearchTower(
		searchtower.NewDrunMode(),
		searchtower.NewRunMode(),
	)

	if err := framework.Launch(tower, framework.LaunchOpts{
		Diagnostics: hasFlag("--diagnostics"),
		Width:       "600px",
		Height:      "600px",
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
