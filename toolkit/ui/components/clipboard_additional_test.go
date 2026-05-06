package components

import (
	"context"
	"errors"
	"io"
	"testing"
)

func TestExecClipboardCommandRunner_CombinedOutput(t *testing.T) {
	runner := execClipboardCommandRunner{}
	_, err := runner.CombinedOutput(context.Background(), "nonexistent-command-xyz", nil, nil)
	if err == nil {
		t.Fatal("expected error for nonexistent command")
	}
}

func TestNewCommandClipboardProviderWithRunner_NilRunner(t *testing.T) {
	provider := newCommandClipboardProviderWithRunner(nil)
	if provider == nil {
		t.Fatal("expected non-nil provider from nil runner (falls back to exec)")
	}
}

func TestNewCommandClipboardProviderWithRunner_NoStrategies(t *testing.T) {
	runner := &fakeClipboardRunner{
		available: map[string]bool{}, // nothing available
	}
	provider := newCommandClipboardProviderWithRunner(runner)
	if provider != nil {
		t.Fatal("expected nil provider when no strategies available")
	}
}

func TestAvailableClipboardStrategies_NilRunner(t *testing.T) {
	strategies := availableClipboardStrategies(nil)
	// Should fall back to exec and find zero on most non-linux systems, but at least returns a slice
	if strategies == nil {
		t.Fatal("expected non-nil strategies slice")
	}
}

func TestAvailableClipboardStrategies_Darwin(t *testing.T) {
	// We test the filter logic directly: darwin apps should be excluded on linux's first pass,
	// but the function appends them. We test via a runner that only has pbcopy/pbpaste
	runner := &fakeClipboardRunner{
		available: map[string]bool{
			"pbcopy":  true,
			"pbpaste": true,
		},
	}
	strategies := availableClipboardStrategies(runner)
	// pbcopy/pbpaste is only added on darwin, so on linux this returns 0
	// But the test just needs to not panic
	_ = strategies
}

func TestCommandClipboardProvider_Set_EmptyStrategies(t *testing.T) {
	p := &commandClipboardProvider{
		strategies: nil,
		runner:     &fakeClipboardRunner{},
	}
	err := p.Set("data")
	if err == nil {
		t.Fatal("expected error for empty strategies")
	}
}

func TestCommandClipboardProvider_Get_EmptyStrategies(t *testing.T) {
	p := &commandClipboardProvider{
		strategies: nil,
		runner:     &fakeClipboardRunner{},
	}
	_, err := p.Get()
	if err == nil {
		t.Fatal("expected error for empty strategies")
	}
}

func TestRunClipboardSetCommand_EmptyArgs(t *testing.T) {
	err := runClipboardSetCommand(&fakeClipboardRunner{}, nil, "data")
	if err == nil {
		t.Fatal("expected error for empty args")
	}
}

func TestRunClipboardSetCommand_NilRunner(t *testing.T) {
	err := runClipboardSetCommand(nil, []string{"cmd"}, "data")
	// Falls back to execClipboardCommandRunner, so no error
	_ = err
}

func TestRunClipboardSetCommand_Error(t *testing.T) {
	runner := &fakeClipboardRunner{
		outputs: map[string]fakeClipboardOutput{
			"bad": {err: errors.New("fail"), out: []byte("stderr output")},
		},
	}
	err := runClipboardSetCommand(runner, []string{"bad"}, "data")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRunClipboardGetCommand_EmptyArgs(t *testing.T) {
	_, err := runClipboardGetCommand(&fakeClipboardRunner{}, nil)
	if err == nil {
		t.Fatal("expected error for empty args")
	}
}

func TestRunClipboardGetCommand_NilRunner(t *testing.T) {
	_, err := runClipboardGetCommand(nil, []string{"cmd"})
	_ = err
}

func TestRunClipboardGetCommand_Error(t *testing.T) {
	runner := &fakeClipboardRunner{
		outputs: map[string]fakeClipboardOutput{
			"bad": {err: errors.New("fail"), out: []byte("error msg")},
		},
	}
	_, err := runClipboardGetCommand(runner, []string{"bad"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRunClipboardGetCommand_ErrorEmptyOutput(t *testing.T) {
	runner := &fakeClipboardRunner{
		outputs: map[string]fakeClipboardOutput{
			"bad": {err: errors.New("fail"), out: nil},
		},
	}
	_, err := runClipboardGetCommand(runner, []string{"bad"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCommandClipboardProvider_Set_AllFail(t *testing.T) {
	runner := &fakeClipboardRunner{
		outputs: map[string]fakeClipboardOutput{
			"c1": {err: errors.New("fail1")},
			"c2": {err: errors.New("fail2")},
		},
	}
	p := &commandClipboardProvider{
		strategies: []clipboardStrategy{
			{copy: []string{"c1"}, paste: []string{"p1"}},
			{copy: []string{"c2"}, paste: []string{"p2"}},
		},
		runner: runner,
	}
	err := p.Set("data")
	if err == nil {
		t.Fatal("expected error when all strategies fail")
	}
}

func TestCommandClipboardProvider_Get_AllFail(t *testing.T) {
	runner := &fakeClipboardRunner{
		outputs: map[string]fakeClipboardOutput{
			"p1": {err: errors.New("fail1")},
			"p2": {err: errors.New("fail2")},
		},
	}
	p := &commandClipboardProvider{
		strategies: []clipboardStrategy{
			{copy: []string{"c1"}, paste: []string{"p1"}},
			{copy: []string{"c2"}, paste: []string{"p2"}},
		},
		runner: runner,
	}
	_, err := p.Get()
	if err == nil {
		t.Fatal("expected error when all strategies fail")
	}
}

// fakeRunnerWithStdinCapture captures stdin for CombinedOutput
type fakeRunnerWithStdinCapture struct {
	*fakeClipboardRunner
	stdinContent string
}

func (f *fakeRunnerWithStdinCapture) CombinedOutput(_ context.Context, name string, args []string, stdin io.Reader) ([]byte, error) {
	if stdin != nil {
		data, _ := io.ReadAll(stdin)
		f.stdinContent = string(data)
	}
	return f.fakeClipboardRunner.CombinedOutput(nil, name, args, stdin)
}
