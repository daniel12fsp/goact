package components

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

const clipboardCommandTimeout = 750 * time.Millisecond

type clipboardStrategy struct {
	copy  []string
	paste []string
}

type commandClipboardProvider struct {
	strategies []clipboardStrategy
	runner     clipboardCommandRunner
}

type clipboardCommandRunner interface {
	LookPath(name string) error
	CombinedOutput(ctx context.Context, name string, args []string, stdin io.Reader) ([]byte, error)
}

type execClipboardCommandRunner struct{}

func (execClipboardCommandRunner) LookPath(name string) error {
	_, err := exec.LookPath(name)
	return err
}

func (execClipboardCommandRunner) CombinedOutput(ctx context.Context, name string, args []string, stdin io.Reader) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = stdin
	return cmd.CombinedOutput()
}

func newCommandClipboardProvider() inputClipboardProvider {
	return newCommandClipboardProviderWithRunner(execClipboardCommandRunner{})
}

func newCommandClipboardProviderWithRunner(runner clipboardCommandRunner) inputClipboardProvider {
	if runner == nil {
		runner = execClipboardCommandRunner{}
	}
	strategies := availableClipboardStrategies(runner)
	if len(strategies) == 0 {
		return nil
	}
	return &commandClipboardProvider{strategies: strategies, runner: runner}
}

func availableClipboardStrategies(runner clipboardCommandRunner) []clipboardStrategy {
	if runner == nil {
		runner = execClipboardCommandRunner{}
	}
	all := []clipboardStrategy{
		{copy: []string{"wl-copy"}, paste: []string{"wl-paste", "-n"}},
		{copy: []string{"xclip", "-selection", "clipboard"}, paste: []string{"xclip", "-selection", "clipboard", "-o"}},
		{copy: []string{"xsel", "--clipboard", "--input"}, paste: []string{"xsel", "--clipboard", "--output"}},
	}
	if runtime.GOOS == "darwin" {
		all = append(all, clipboardStrategy{copy: []string{"pbcopy"}, paste: []string{"pbpaste"}})
	}

	out := make([]clipboardStrategy, 0, len(all))
	for _, s := range all {
		if len(s.copy) == 0 || len(s.paste) == 0 {
			continue
		}
		if err := runner.LookPath(s.copy[0]); err != nil {
			continue
		}
		if err := runner.LookPath(s.paste[0]); err != nil {
			continue
		}
		out = append(out, s)
	}
	return out
}

func (p *commandClipboardProvider) Set(text string) error {
	var lastErr error
	for _, s := range p.strategies {
		if err := runClipboardSetCommand(p.runner, s.copy, text); err == nil {
			return nil
		} else {
			lastErr = err
		}
	}
	if lastErr == nil {
		return errors.New("no clipboard command available")
	}
	return lastErr
}

func (p *commandClipboardProvider) Get() (string, error) {
	var lastErr error
	for _, s := range p.strategies {
		text, err := runClipboardGetCommand(p.runner, s.paste)
		if err == nil {
			return text, nil
		}
		lastErr = err
	}
	if lastErr == nil {
		return "", errors.New("no clipboard command available")
	}
	return "", lastErr
}

func runClipboardSetCommand(runner clipboardCommandRunner, args []string, text string) error {
	if len(args) == 0 {
		return errors.New("missing clipboard set command")
	}
	if runner == nil {
		runner = execClipboardCommandRunner{}
	}
	ctx, cancel := context.WithTimeout(context.Background(), clipboardCommandTimeout)
	defer cancel()
	out, err := runner.CombinedOutput(ctx, args[0], args[1:], bytes.NewBufferString(text))
	if err != nil {
		return fmt.Errorf("clipboard set failed: %w (%s)", err, string(out))
	}
	return nil
}

func runClipboardGetCommand(runner clipboardCommandRunner, args []string) (string, error) {
	if len(args) == 0 {
		return "", errors.New("missing clipboard get command")
	}
	if runner == nil {
		runner = execClipboardCommandRunner{}
	}
	ctx, cancel := context.WithTimeout(context.Background(), clipboardCommandTimeout)
	defer cancel()
	out, err := runner.CombinedOutput(ctx, args[0], args[1:], nil)
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			return "", fmt.Errorf("clipboard get failed: %w", err)
		}
		return "", fmt.Errorf("clipboard get failed: %w (%s)", err, msg)
	}
	return string(out), nil
}
