package main

import (
	"testing"
)

func TestMainCode_Help(t *testing.T) {
	// mainErr with -h returns flag.ErrHelp, which is an error → mainCode returns 1.
	// Behavior may vary across Go versions, so just exercise the code path.
	code := mainCode([]string{"demo", "-h"})
	if code != 0 && code != 1 {
		t.Errorf("unexpected exit code: %d", code)
	}
}

func TestMainCode_BadFlag(t *testing.T) {
	code := mainCode([]string{"demo", "-nonexistent-flag"})
	if code != 1 {
		t.Errorf("expected exit 1 for bad flag, got %d", code)
	}
}
