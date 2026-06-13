package main

import (
	"fmt"
	"os"

	app "toolkit/apps/difftool/app"
	"toolkit/framework"
)

func main() {
	cfg := app.DefaultConfig()
	switch len(os.Args) {
	case 1:
	case 3:
		cfg.LeftPath = os.Args[1]
		cfg.RightPath = os.Args[2]
	default:
		fmt.Fprintln(os.Stderr, "usage: difftool [left_file right_file]")
		os.Exit(2)
	}
	framework.Main(app.New(cfg))
}
