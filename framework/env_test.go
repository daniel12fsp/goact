package framework

import (
	"strings"
	"testing"
)

func TestParseLaunchOptions(t *testing.T) {
	t.Parallel()
	opts, err := parseLaunchOptions([]string{"--diagnostic", "--headless", "--snapshot=tmp/out.png", "--fps=30"})
	if err != nil {
		t.Fatalf("parseLaunchOptions: %v", err)
	}
	if !opts.Diagnostics || opts.Mode != "headless" || opts.Snapshot != "tmp/out.png" || opts.FPS != 30 {
		t.Fatalf("opts = %+v", opts)
	}
}

func TestParseLaunchOptionsSnapshotDefault(t *testing.T) {
	t.Parallel()
	opts, err := parseLaunchOptions([]string{"--snapshot"})
	if err != nil {
		t.Fatalf("parseLaunchOptions: %v", err)
	}
	if opts.Snapshot != "snapshot.png" {
		t.Fatalf("snapshot = %q", opts.Snapshot)
	}
}

func TestParseLaunchOptionsRejectsWidth(t *testing.T) {
	t.Parallel()
	_, err := parseLaunchOptions([]string{"--width=800px"})
	if err == nil {
		t.Fatal("expected error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "invalid GOACT_OPTIONS token \"--width=800px\"") {
		t.Fatalf("error = %q", msg)
	}
	if !strings.Contains(msg, "--diagnostic, --headless, --snapshot[=path], --fps=N") {
		t.Fatalf("missing valid options in %q", msg)
	}
}

func TestSplitOptionStringQuotedSnapshot(t *testing.T) {
	t.Parallel()
	tokens, err := splitOptionString(`--diagnostic --snapshot="tmp/a b.png"`)
	if err != nil {
		t.Fatalf("splitOptionString: %v", err)
	}
	want := []string{"--diagnostic", "--snapshot=tmp/a b.png"}
	if len(tokens) != len(want) {
		t.Fatalf("tokens = %#v", tokens)
	}
	for i := range want {
		if tokens[i] != want[i] {
			t.Fatalf("tokens = %#v, want %#v", tokens, want)
		}
	}
}
