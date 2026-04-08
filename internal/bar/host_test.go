package bar

import (
	"testing"

	"my_bar/internal/module"
)

func TestNewHost_BasicCreation(t *testing.T) {
	caps := []module.Capability{module.CapFilesystem}
	host := NewHost(caps)

	if host == nil {
		t.Error("NewHost should return non-nil host")
	}
}

func TestNewHost_EmptyCapabilities(t *testing.T) {
	caps := []module.Capability{}
	host := NewHost(caps)

	if host == nil {
		t.Error("NewHost should work with empty capabilities")
	}
}

func TestHost_HasCapability(t *testing.T) {
	caps := []module.Capability{module.CapFilesystem, module.CapNetwork}
	host := NewHost(caps).(*hostImpl)

	if !host.hasCapability(module.CapFilesystem) {
		t.Error("hasCapability should return true for CapFilesystem")
	}
	if !host.hasCapability(module.CapNetwork) {
		t.Error("hasCapability should return true for CapNetwork")
	}
	if host.hasCapability(module.CapIPC) {
		t.Error("hasCapability should return false for CapIPC")
	}
}

func TestHost_CheckCapability(t *testing.T) {
	caps := []module.Capability{module.CapFilesystem, module.CapIPC}
	host := NewHost(caps).(*hostImpl)

	if err := host.CheckCapability(module.CapFilesystem); err != nil {
		t.Errorf("CheckCapability(CapFilesystem) error = %v", err)
	}
	if err := host.CheckCapability(module.CapIPC); err != nil {
		t.Errorf("CheckCapability(CapIPC) error = %v", err)
	}
	if err := host.CheckCapability(module.CapNetwork); err == nil {
		t.Error("CheckCapability(CapNetwork) should return error")
	}
}

func TestHost_CheckCapability_ErrorTypes(t *testing.T) {
	tests := []struct {
		name      string
		hasCaps   []module.Capability
		checkCap  module.Capability
		wantError error
	}{
		{
			name:      "filesystem denied",
			hasCaps:   []module.Capability{},
			checkCap:  module.CapFilesystem,
			wantError: ErrFilesystemAccess,
		},
		{
			name:      "network denied",
			hasCaps:   []module.Capability{},
			checkCap:  module.CapNetwork,
			wantError: ErrNetworkAccess,
		},
		{
			name:      "ipc denied",
			hasCaps:   []module.Capability{},
			checkCap:  module.CapIPC,
			wantError: ErrIPCAccess,
		},
		{
			name:      "exec denied",
			hasCaps:   []module.Capability{},
			checkCap:  module.CapExec,
			wantError: ErrExecAccess,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			host := NewHost(tt.hasCaps).(*hostImpl)
			err := host.CheckCapability(tt.checkCap)
			if err != tt.wantError {
				t.Errorf("CheckCapability() error = %v, want %v", err, tt.wantError)
			}
		})
	}
}

func TestHost_OpenConfig_Denied(t *testing.T) {
	caps := []module.Capability{}
	host := NewHost(caps)

	_, err := host.OpenConfig("test.conf")
	if err == nil {
		t.Error("OpenConfig should deny access without CapFilesystem")
	}
}

func TestHost_Subscribe(t *testing.T) {
	caps := []module.Capability{}
	host := NewHost(caps)

	ch := host.Subscribe(module.EventTypeWorkspaceChange, module.EventTypeWindowFocus)
	if ch == nil {
		t.Error("Subscribe should return channel")
	}
}

func TestHost_Schedule(t *testing.T) {
	caps := []module.Capability{}
	host := NewHost(caps)

	_ = host
}

func TestWithConfigDir(t *testing.T) {
	caps := []module.Capability{}
	testDir := "/test/config"
	host := NewHost(caps, WithConfigDir(testDir)).(*hostImpl)

	if host.configDir != testDir {
		t.Errorf("configDir = %s, want %s", host.configDir, testDir)
	}
}

func TestHost_GetX11Connection(t *testing.T) {
	caps := []module.Capability{}
	host := NewHost(caps).(*hostImpl)

	if host.GetX11Connection() != nil {
		t.Error("GetX11Connection should return nil for new host")
	}

	testConn := "test_connection"
	host.SetX11Connection(testConn)

	if host.GetX11Connection() != testConn {
		t.Error("GetX11Connection should return the set connection")
	}
}

func TestHost_SetGetX11Connection(t *testing.T) {
	caps := []module.Capability{}
	host := NewHost(caps).(*hostImpl)

	if host.GetX11Connection() != nil {
		t.Error("initial X11Connection should be nil")
	}

	host.SetX11Connection("connection1")
	if host.GetX11Connection() != "connection1" {
		t.Error("GetX11Connection should return connection1")
	}

	host.SetX11Connection("connection2")
	if host.GetX11Connection() != "connection2" {
		t.Error("GetX11Connection should return connection2")
	}

	host.SetX11Connection(nil)
	if host.GetX11Connection() != nil {
		t.Error("GetX11Connection should return nil after setting nil")
	}
}
