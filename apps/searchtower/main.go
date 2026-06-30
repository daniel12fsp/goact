package main

import (
	"fmt"
	"os"

	app "toolkit/apps/searchtower/app"
	"toolkit/framework"
)

// shortDirEnv names the env var pointing at the short project root.
// When set, searchtower registers a ShortMode that runs ./short from that
// directory. When unset, searchtower stays drun-only (no behavior change).
const shortDirEnv = "SEARCHTOWER_SHORT_DIR"

// autoOpenShortEnv, when truthy ("1" or "true"), makes searchtower skip
// command mode on launch and open directly at the short action list. Used
// by the Short .desktop entry to trigger the flow in one step.
const autoOpenShortEnv = "SEARCHTOWER_AUTO_OPEN_SHORT"

func main() {
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: searchtower")
		os.Exit(2)
	}

	cfg := app.DefaultConfig()
	if dir := os.Getenv(shortDirEnv); dir != "" {
		cfg.Modes = append(cfg.Modes, app.NewShortMode(dir))
	}
	cfg.AutoOpenShort = isEnvTruthy(os.Getenv(autoOpenShortEnv))

	framework.Main(app.New(cfg))
}

// isEnvTruthy reports whether s is one of the accepted truthy values.
func isEnvTruthy(s string) bool {
	switch s {
	case "1", "true", "TRUE", "True":
		return true
	default:
		return false
	}
}
