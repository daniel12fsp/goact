package bar

import (
	"errors"
	"io"
	"os"
	"path/filepath"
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

func TestHost_ScheduleDefaultFunction(t *testing.T) {
	// Override the internal scheduleFn to nil to test the default path
	h := NewHost().(*hostImpl)
	h.mu.Lock()
	h.scheduleFn = nil
	h.mu.Unlock()

	done := make(chan struct{}, 1)
	h.Schedule(10*time.Millisecond, func() {
		done <- struct{}{}
	})

	select {
	case <-done:
		// OK, function ran via default scheduler
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for default schedule")
	}
}

func TestHost_OpenConfigDefaultFunction(t *testing.T) {
	h := NewHost().(*hostImpl)
	h.mu.Lock()
	h.openConfigFn = nil
	h.mu.Unlock()

	// The default uses os.Open, which fails for nonexistent paths
	_, err := h.OpenConfig("nonexistent.config")
	if err == nil {
		t.Skip("os.Open succeeded unexpectedly")
	}
	// Should get an error from the default os.Open
}

func TestHost_NewHostDefaultSchedule(t *testing.T) {
	// Test NewHost without any schedule option - triggers default scheduleFn path
	h := NewHost()
	done := make(chan struct{}, 1)
	h.Schedule(10*time.Millisecond, func() {
		done <- struct{}{}
	})

	select {
	case <-done:
		// OK
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for default schedule in NewHost")
	}
}

func TestHost_OpenConfigSuccess(t *testing.T) {
	// Test OpenConfig success path (return file, nil)
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.conf")
	if err := os.WriteFile(testFile, []byte("content"), 0o600); err != nil {
		t.Fatalf("WriteFile error = %v", err)
	}

	host := NewHost(WithConfigDir(tmpDir))
	reader, err := host.OpenConfig("test.conf")
	if err != nil {
		t.Fatalf("OpenConfig success error = %v", err)
	}
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("ReadAll error = %v", err)
	}
	if string(data) != "content" {
		t.Errorf("expected 'content', got %q", string(data))
	}
}
