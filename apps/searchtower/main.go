package main

import (
	"fmt"
	"os"

	app "toolkit/apps/searchtower/app"
	"toolkit/framework"
)

func main() {
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: searchtower")
		os.Exit(2)
	}
	framework.Main(app.New(app.DefaultConfig()))
}
