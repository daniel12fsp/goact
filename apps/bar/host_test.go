package bar

import (
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	module "bar/components"
)

func TestNewHost_BasicCreation(t *testing.T) {
	host := NewHost()
	if host == nil {
		t.Error("NewHost should return non-nil host")
	}
}

func TestHost_OpenConfig(t *testing.T) {
	host := NewHost(WithConfigDir("/definitely/not/found"))
	if _, err := host.OpenConfig("test.conf"); err == nil {
		t.Error("OpenConfig should return OS error for missing file")
	}
}

func TestHost_Subscribe(t *testing.T) {
	host := NewHost()
	ch := host.Subscribe(module.EventTypeWorkspaceChange, module.EventTypeWindowFocus)
	if ch == nil {
		t.Error("Subscribe should return channel")
	}
}

func TestWithConfigDir(t *testing.T) {
	testDir := "/test/config"
	host := NewHost(WithConfigDir(testDir)).(*hostImpl)
	if host.configDir != testDir {
		t.Errorf("configDir = %s, want %s", host.configDir, testDir)
	}
}

func TestHost_OpenConfigUsesInjectedFunction(t *testing.T) {
	host := NewHost(
		WithConfigDir("/prefix"),
		WithOpenConfigFn(func(path string) (io.ReadCloser, error) {
			if !strings.HasSuffix(path, "/test.conf") {
				t.Fatalf("unexpected path: %s", path)
			}
			return nil, errors.New("boom")
		}),
	)

	if _, err := host.OpenConfig("test.conf"); err == nil || err.Error() != "boom" {
		t.Fatalf("OpenConfig error = %v, want boom", err)
	}
}

func TestHost_ScheduleUsesInjectedFunction(t *testing.T) {
	called := false
	host := NewHost(
		WithScheduleFn(func(d time.Duration, fn func()) {
			if d != 123*time.Millisecond {
				t.Fatalf("duration = %v, want 123ms", d)
			}
			called = true
			fn()
		}),
	)

	ran := false
	host.Schedule(123*time.Millisecond, func() {
		ran = true
	})

	if !called {
		t.Fatal("expected injected scheduler to be called")
	}
	if !ran {
		t.Fatal("expected scheduled callback to run")
	}
}
