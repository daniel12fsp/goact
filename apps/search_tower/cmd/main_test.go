package main

import (
	"testing"
)

func TestLaunchCommand_Empty(t *testing.T) {
	if err := launchCommand(""); err != nil {
		t.Errorf("empty command should not error: %v", err)
	}
	if err := launchCommand("   "); err != nil {
		t.Errorf("whitespace command should not error: %v", err)
	}
}

func TestLaunchCommand_Nonexistent(t *testing.T) {
	err := launchCommand("nonexistent_command_xyz_12345")
	if err == nil {
		t.Fatal("expected error for nonexistent command")
	}
}

func TestLaunchCommand_Valid(t *testing.T) {
	// Start a command that will just print and exit
	err := launchCommand("echo hello")
	if err != nil {
		t.Errorf("echo should launch: %v", err)
	}
}
