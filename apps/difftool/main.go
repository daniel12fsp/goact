package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	difftoolapp "toolkit/apps/difftool/app"
	"toolkit/core"
	"toolkit/ferror"
	"toolkit/framework"
)

type difftoolArgs struct {
	rootPath  string
	leftPath  string
	rightPath string
	opts      framework.LaunchOpts
}

func main() {
	cfg, err := parseDifftoolArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(2)
	}

	if cfg.leftPath != "" && cfg.rightPath != "" {
		app := difftoolapp.NewMeldWithFiles(cfg.leftPath, cfg.rightPath, 600)
		if err := framework.Launch(app, cfg.opts); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	app := difftoolapp.NewMeld(cfg.rootPath, 600)
	if err := framework.Launch(app, cfg.opts); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func parseDifftoolArgs(args []string) (difftoolArgs, error) {
	cfg := difftoolArgs{rootPath: "."}
	positionals := make([]string, 0, 2)

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(arg, "--") {
			positionals = append(positionals, arg)
			continue
		}
		if err := parseDifftoolFlag(&cfg, args, &i); err != nil {
			return cfg, err
		}
	}

	return applyDifftoolPositionals(cfg, positionals)
}

func parseDifftoolFlag(cfg *difftoolArgs, args []string, i *int) error {
	arg := args[*i]
	name, val, hasValue := strings.Cut(arg, "=")
	switch name {
	case "--diagnostics":
		return setBoolFlag(name, hasValue, func() { cfg.opts.Diagnostics = true })
	case "--headless":
		return setBoolFlag(name, hasValue, func() { cfg.opts.Mode = string(core.ModeHeadless) })
	case "--snapshot":
		return setBoolFlag(name, hasValue, func() { cfg.opts.Snapshot = "snapshot.png" })
	case "--width":
		v, err := flagValue(name, val, hasValue, args, i)
		if err != nil {
			return err
		}
		cfg.opts.Width = v
		return nil
	case "--height":
		v, err := flagValue(name, val, hasValue, args, i)
		if err != nil {
			return err
		}
		cfg.opts.Height = v
		return nil
	case "--fps":
		return setFPSFlag(cfg, name, val, hasValue, args, i)
	default:
		return ferror.ErrorfWith("difftool", "parseDifftoolArgs", nil, "flag=%q", name)
	}
}

func applyDifftoolPositionals(cfg difftoolArgs, positionals []string) (difftoolArgs, error) {
	switch len(positionals) {
	case 0:
		return cfg, nil
	case 1:
		cfg.rootPath = positionals[0]
		return cfg, nil
	case 2:
		cfg.leftPath = positionals[0]
		cfg.rightPath = positionals[1]
		return cfg, nil
	default:
		return cfg, ferror.ErrorfWith("difftool", "parseDifftoolArgs", nil, "extra_positionals=%q", positionals[2:])
	}
}

func setBoolFlag(name string, hasValue bool, set func()) error {
	if hasValue {
		return ferror.ErrorfWith("difftool", "parseDifftoolArgs", nil, "flag=%q hasValue", name)
	}
	set()
	return nil
}

func setFPSFlag(cfg *difftoolArgs, name, val string, hasValue bool, args []string, i *int) error {
	v, err := flagValue(name, val, hasValue, args, i)
	if err != nil {
		return err
	}
	fps, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || fps <= 0 {
		return ferror.ErrorfWith("difftool", "parseDifftoolArgs", err, "flag=%q value=%q", name, v)
	}
	cfg.opts.FPS = fps
	return nil
}

func flagValue(name, val string, hasValue bool, args []string, i *int) (string, error) {
	if !hasValue {
		next := *i + 1
		if next >= len(args) || strings.HasPrefix(args[next], "--") {
			return "", ferror.ErrorfWith("difftool", "parseDifftoolArgs", nil, "flag=%q missingValue", name)
		}
		*i = next
		val = args[next]
	}
	if strings.TrimSpace(val) == "" {
		return "", ferror.ErrorfWith("difftool", "parseDifftoolArgs", nil, "flag=%q emptyValue", name)
	}
	return val, nil
}
