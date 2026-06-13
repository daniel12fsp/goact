package framework

import (
	"fmt"
	"os"

	"toolkit/core"
	"toolkit/ferror"
)

// Main is the standard command-package entry point. It handles constructor
// errors, validates the app, launches it, prints failures to stderr, and exits.
func Main(app core.AppDefinition, err error) {
	if err != nil {
		fatal(err)
	}
	if app == nil {
		fatal(ferror.Sentinel("framework", "main", "nil app"))
	}
	if err := Launch(app); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "error: %v\n", err)
	os.Exit(1)
}
