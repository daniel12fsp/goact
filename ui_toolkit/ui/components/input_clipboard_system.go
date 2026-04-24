package components

import (
	"bytes"
	"context"
	"errors"
	"fmt"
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
}

func newCommandClipboardProvider() inputClipboardProvider {
	strategies := availableClipboardStrategies()
	if len(strategies) == 0 {
		return nil
	}
	return &commandClipboardProvider{strategies: strategies}
}

func availableClipboardStrategies() []clipboardStrategy {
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
		if _, err := exec.LookPath(s.copy[0]); err != nil {
			continue
		}
		if _, err := exec.LookPath(s.paste[0]); err != nil {
			continue
		}
		out = append(out, s)
	}
	return out
}

func (p *commandClipboardProvider) Set(text string) error {
	var lastErr error
	for _, s := range p.strategies {
		if err := runClipboardSetCommand(s.copy, text); err == nil {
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
		text, err := runClipboardGetCommand(s.paste)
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

func runClipboardSetCommand(args []string, text string) error {
	if len(args) == 0 {
		return errors.New("missing clipboard set command")
	}
	ctx, cancel := context.WithTimeout(context.Background(), clipboardCommandTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Stdin = bytes.NewBufferString(text)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("clipboard set failed: %w (%s)", err, string(out))
	}
	return nil
}

func runClipboardGetCommand(args []string) (string, error) {
	if len(args) == 0 {
		return "", errors.New("missing clipboard get command")
	}
	ctx, cancel := context.WithTimeout(context.Background(), clipboardCommandTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			return "", fmt.Errorf("clipboard get failed: %w", err)
		}
		return "", fmt.Errorf("clipboard get failed: %w (%s)", err, msg)
	}
	return string(out), nil
}
