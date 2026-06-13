package main

import (
	"fmt"
	"os"

	app "toolkit/apps/sample/app"
	"toolkit/framework"
)

func main() {
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: sample")
		os.Exit(2)
	}
	framework.Main(app.New(app.DefaultConfig()))
}
