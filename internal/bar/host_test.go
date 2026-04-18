package bar

import (
	"testing"

	module "my_bar/internal/bar/bar_components"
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
