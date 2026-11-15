package main

import (
	"reflect"
	"testing"
)

func TestWaylandConfig(t *testing.T) {
	for _, value := range []string{"", "true", "false"} {
		t.Run(value, func(t *testing.T) {
			t.Setenv("RUN_WAYLAND", value)
			t.Setenv("TIMEOUT", "1m")
			cfg, err := loadConfig(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			if cfg.runWayland != (value != "false") {
				t.Fatalf("RUN_WAYLAND=%q: got %v", value, cfg.runWayland)
			}
		})
	}
}

func TestWaylandPhase(t *testing.T) {
	for _, integration := range []bool{false, true} {
		for _, wayland := range []bool{false, true} {
			cfg := config{rootDir: "/project", runIntegration: integration, runWayland: wayland}
			ph := phaseWayland(cfg)
			if ph.Name != "integration-wayland" || ph.Parallel || len(ph.Tasks) != 1 {
				t.Fatalf("unexpected phase: %+v", ph)
			}
			task := ph.Tasks[0]
			if task.Step != "integration_wayland" || task.Dir != cfg.rootDir || task.Enabled != (integration && wayland) {
				t.Fatalf("unexpected task: %+v", task)
			}
			assertWaylandTaskCommand(t, task)
		}
	}
}

func TestWaylandStepSelection(t *testing.T) {
	cfg := config{rootDir: t.TempDir(), runIntegration: true, runWayland: true, failOnUnregisteredStep: true}
	phases, err := buildPhases(cfg, []string{"integration_wayland"})
	if err != nil {
		t.Fatal(err)
	}
	enabled := 0
	for _, ph := range phases {
		for _, task := range ph.Tasks {
			if task.Enabled {
				enabled++
				if task.Step != "integration_wayland" {
					t.Fatalf("unexpected enabled step: %s", task.Step)
				}
			}
		}
	}
	if enabled != 1 {
		t.Fatalf("enabled steps: got %d, want 1", enabled)
	}
}

func TestWaylandAllowedCommand(t *testing.T) {
	command := []string{"python3", "test/wayland/run.py", "--json"}
	cmd, err := newAllowedCmd(command)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cmd.Args, command) {
		t.Fatalf("args: got %v, want %v", cmd.Args, command)
	}
	for _, args := range [][]string{
		{"python3"},
		{"python3", "-c", "pass"},
		{"python3", "other.py", "--json"},
		{"python3", "test/wayland/run.py", "--other"},
	} {
		if _, err := newAllowedCmd(args); err == nil {
			t.Fatalf("expected rejection of %v", args)
		}
	}
}

func assertWaylandTaskCommand(t *testing.T, task task) {
	t.Helper()
	if !task.SkipTaskTimeout {
		t.Fatal("harness must finish its bounded cleanup")
	}
	want := []string{"python3", "test/wayland/run.py", "--json"}
	if !reflect.DeepEqual(task.Command, want) {
		t.Fatalf("command: got %v, want %v", task.Command, want)
	}
}
