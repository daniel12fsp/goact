package services

import (
	"fmt"
	"os"
	"os/exec"
)

// SysDatePicker launches the standalone datepicker popup.
type SysDatePicker struct{}

// NewSysDatePicker creates the datepicker launcher service.
func NewSysDatePicker() *SysDatePicker { return &SysDatePicker{} }

// LaunchDatePicker opens the datepicker popup without blocking the bar.
func (s *SysDatePicker) LaunchDatePicker() error {
	root, err := projectRoot()
	if err != nil {
		return err
	}

	logFile, err := os.OpenFile("/tmp/go-datepicker.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return fmt.Errorf("datepicker log open: %w", err)
	}

	cmd := exec.Command("go", "run", "apps/datepicker/main.go")
	cmd.Dir = root
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	if err := cmd.Start(); err != nil {
		_ = logFile.Close()
		return fmt.Errorf("datepicker start: %w", err)
	}
	if err := logFile.Close(); err != nil {
		return fmt.Errorf("datepicker log close: %w", err)
	}
	if err := cmd.Process.Release(); err != nil {
		return fmt.Errorf("datepicker release: %w", err)
	}
	return nil
}
