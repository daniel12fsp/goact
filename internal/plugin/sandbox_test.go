package plugin

import (
	"testing"
	"time"

	"my_bar/internal/bar_components"
)

func TestNewSeccompSandbox(t *testing.T) {
	sandbox := NewSeccompSandbox()
	if sandbox == nil {
		t.Fatal("NewSeccompSandbox returned nil")
	}
}

func TestSeccompEnableDisable(t *testing.T) {
	sandbox := NewSeccompSandbox()

	sandbox.Enable()

	sandbox.Disable()
}

func TestNewPluginSandbox(t *testing.T) {
	limits := module.Limits{
		MaxGoroutines:   5,
		MemoryBytes:     10 * 1024 * 1024,
		UpdateFrequency: 100 * time.Millisecond,
		Timeout:         2 * time.Second,
	}

	sandbox := NewPluginSandbox(limits)
	if sandbox == nil {
		t.Fatal("NewPluginSandbox returned nil")
	}

	if sandbox.GetLimits().MaxGoroutines != 5 {
		t.Errorf("expected MaxGoroutines 5, got %d", sandbox.GetLimits().MaxGoroutines)
	}
}

func TestPluginSandboxApplySeccomp(t *testing.T) {
	sandbox := NewPluginSandbox(module.Limits{Timeout: 1 * time.Second})

	err := sandbox.ApplySeccomp()
	if err == nil {
		t.Log("seccomp applied successfully")
	}
}

func TestNewGoSandbox(t *testing.T) {
	sandbox := NewGoSandbox()
	if sandbox == nil {
		t.Fatal("NewGoSandbox returned nil")
	}

	if sandbox.GetMaxGoroutines() != 10 {
		t.Errorf("expected default MaxGoroutines 10, got %d", sandbox.GetMaxGoroutines())
	}

	if sandbox.GetMaxMemory() != 50*1024*1024 {
		t.Errorf("expected default MaxMemory 50MB, got %d", sandbox.GetMaxMemory())
	}
}

func TestGoSandboxSetMaxGoroutines(t *testing.T) {
	sandbox := NewGoSandbox()

	sandbox.SetMaxGoroutines(20)

	if sandbox.GetMaxGoroutines() != 20 {
		t.Errorf("expected MaxGoroutines 20, got %d", sandbox.GetMaxGoroutines())
	}
}

func TestGoSandboxSetMaxMemory(t *testing.T) {
	sandbox := NewGoSandbox()

	sandbox.SetMaxMemory(100 * 1024 * 1024)

	if sandbox.GetMaxMemory() != 100*1024*1024 {
		t.Errorf("expected MaxMemory 100MB, got %d", sandbox.GetMaxMemory())
	}
}
