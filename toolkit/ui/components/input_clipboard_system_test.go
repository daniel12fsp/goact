package components

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestAvailableClipboardStrategies_FiltersByRunnerAvailability(t *testing.T) {
	runner := &fakeClipboardRunner{
		available: map[string]bool{
			"wl-copy":  true,
			"wl-paste": true,
		},
	}

	strategies := availableClipboardStrategies(runner)
	if len(strategies) != 1 {
		t.Fatalf("strategy count = %d, want 1", len(strategies))
	}
	if got := strategies[0].copy[0]; got != "wl-copy" {
		t.Fatalf("copy command = %q, want wl-copy", got)
	}
	if got := strategies[0].paste[0]; got != "wl-paste" {
		t.Fatalf("paste command = %q, want wl-paste", got)
	}
}

func TestRunClipboardSetCommand_UsesRunnerWithStdin(t *testing.T) {
	runner := &fakeClipboardRunner{}
	err := runClipboardSetCommand(runner, []string{"xclip", "-selection", "clipboard"}, "hello")
	if err != nil {
		t.Fatalf("runClipboardSetCommand error: %v", err)
	}

	if len(runner.calls) != 1 {
		t.Fatalf("call count = %d, want 1", len(runner.calls))
	}
	call := runner.calls[0]
	if call.name != "xclip" {
		t.Fatalf("name = %q, want xclip", call.name)
	}
	if strings.Join(call.args, " ") != "-selection clipboard" {
		t.Fatalf("args = %q, want -selection clipboard", strings.Join(call.args, " "))
	}
	if call.stdin != "hello" {
		t.Fatalf("stdin = %q, want hello", call.stdin)
	}
}

func TestCommandClipboardProvider_TriesNextStrategyOnError(t *testing.T) {
	runner := &fakeClipboardRunner{
		outputs: map[string]fakeClipboardOutput{
			"bad-copy":  {err: errors.New("boom")},
			"bad-paste": {err: errors.New("boom")},
			"ok-copy":   {},
			"ok-paste":  {out: []byte("value")},
		},
	}
	provider := &commandClipboardProvider{
		strategies: []clipboardStrategy{
			{copy: []string{"bad-copy"}, paste: []string{"bad-paste"}},
			{copy: []string{"ok-copy"}, paste: []string{"ok-paste"}},
		},
		runner: runner,
	}

	if err := provider.Set("data"); err != nil {
		t.Fatalf("Set error: %v", err)
	}

	text, err := provider.Get()
	if err != nil {
		t.Fatalf("Get error: %v", err)
	}
	if text != "value" {
		t.Fatalf("Get text = %q, want value", text)
	}
}

type fakeClipboardRunner struct {
	available map[string]bool
	outputs   map[string]fakeClipboardOutput
	calls     []fakeClipboardCall
}

type fakeClipboardOutput struct {
	out []byte
	err error
}

type fakeClipboardCall struct {
	name  string
	args  []string
	stdin string
}

func (f *fakeClipboardRunner) LookPath(name string) error {
	if f.available != nil && f.available[name] {
		return nil
	}
	return errors.New("not found")
}

func (f *fakeClipboardRunner) CombinedOutput(_ context.Context, name string, args []string, stdin io.Reader) ([]byte, error) {
	call := fakeClipboardCall{name: name, args: append([]string(nil), args...)}
	if stdin != nil {
		payload, _ := io.ReadAll(stdin)
		call.stdin = string(payload)
	}
	f.calls = append(f.calls, call)

	if f.outputs == nil {
		return nil, nil
	}
	output, ok := f.outputs[name]
	if !ok {
		return nil, nil
	}
	return output.out, output.err
}
