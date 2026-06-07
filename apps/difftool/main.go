package main

import (
	"fmt"
	"os"
	"strings"

	difftoolapp "toolkit/apps/difftool/app"
	"toolkit/framework"
)

func main() {
	if len(os.Args) > 2 {
		leftPath := os.Args[1]
		rightPath := os.Args[2]

		app, err := difftoolapp.NewMeld(leftPath, rightPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}

		if err := framework.Launch(app, parseFlags(os.Args[3:])); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if len(os.Args) > 1 {
		fmt.Fprintf(os.Stderr, "usage: difftool [left_file right_file]\n")
		os.Exit(2)
	}

	app := difftoolapp.NewMeldPicker(".")
	if err := framework.Launch(app, parseFlags(os.Args)); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func parseFlags(args []string) framework.LaunchOpts {
	var opts framework.LaunchOpts
	for _, arg := range args {
		if !strings.HasPrefix(arg, "--") {
			continue
		}
		name, val, _ := strings.Cut(arg, "=")
		switch name {
		case "--diagnostics":
			opts.Diagnostics = true
		case "--headless":
			opts.Mode = "headless"
		case "--snapshot":
			opts.Snapshot = "snapshot.png"
		case "--width":
			opts.Width = val
		case "--height":
			opts.Height = val
		}
	}
	return opts
}
