package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"
)

func runCommand(ctx context.Context, dir string, extraEnv []string, argv []string) (stdout []byte, stderr []byte, exitCode int, err error) {
	if len(argv) == 0 {
		return nil, nil, 0, fmt.Errorf("verify/exec: empty command")
	}

	cmd, err := newAllowedCmd(argv)
	if err != nil {
		return nil, nil, 0, err
	}
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), extraEnv...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf

	if err := cmd.Start(); err != nil {
		return nil, nil, 0, err
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	select {
	case <-ctx.Done():
		if terr := terminateProcessGroup(cmd.Process.Pid, 750*time.Millisecond); terr != nil {
			fmt.Fprintf(os.Stderr, "[verify] warn: terminate process group: %v\n", terr)
		}
		waitErr := <-done
		return outBuf.Bytes(), errBuf.Bytes(), exitCodeFromErr(waitErr), ctx.Err()
	case waitErr := <-done:
		return outBuf.Bytes(), errBuf.Bytes(), exitCodeFromErr(waitErr), waitErr
	}
}

func newAllowedCmd(argv []string) (*exec.Cmd, error) {
	bin := argv[0]
	args := argv[1:]

	// Whitelist the binaries we launch. This prevents arbitrary execution
	// if command construction is ever extended to consume user input.
	// The args are statically defined in task definitions, not user input.
	switch bin {
	case "go":
		// #nosec G204 -- binary whitelisted, args are from static task definitions
		return exec.Command("go", args...), nil
	case "gofmt":
		// #nosec G204 -- binary whitelisted, args are from static task definitions
		return exec.Command("gofmt", args...), nil
	case "python3":
		if len(args) != 2 || args[0] != "test/wayland/run.py" || args[1] != "--json" {
			return nil, fmt.Errorf("verify/exec: python3 is restricted to the Wayland harness")
		}
		return exec.Command("python3", "test/wayland/run.py", "--json"), nil
	case "golangci-lint":
		// #nosec G204 -- binary whitelisted, args are from static task definitions
		return exec.Command("golangci-lint", args...), nil
	default:
		return nil, fmt.Errorf("verify/exec: binary not allowed: %s", bin)
	}
}
