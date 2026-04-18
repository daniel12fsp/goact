package config

import (
	"os"
	"path/filepath"
	"testing"

	"my_bar/internal/bar_components"
)

type mockModule struct {
	name string
	caps []module.Capability
}

func (m *mockModule) Name() string {
	return m.name
}

func (m *mockModule) Capabilities() []module.Capability {
	return m.caps
}

func TestValidateCapabilities(t *testing.T) {
	tests := []struct {
		name    string
		mod     ModuleCapChecker
		wantErr bool
	}{
		{
			name: "valid capabilities",
			mod: &mockModule{
				name: "test",
				caps: []module.Capability{module.CapFilesystem, module.CapNetwork},
			},
			wantErr: false,
		},
		{
			name: "no capabilities",
			mod: &mockModule{
				name: "test",
				caps: []module.Capability{},
			},
			wantErr: false,
		},
		{
			name: "unknown capability",
			mod: &mockModule{
				name: "test",
				caps: []module.Capability{module.Capability("unknown")},
			},
			wantErr: true,
		},
		{
			name: "mixed valid and invalid",
			mod: &mockModule{
				name: "test",
				caps: []module.Capability{module.CapFilesystem, module.Capability("invalid")},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCapabilities(tt.mod)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateCapabilities() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCheckPermission(t *testing.T) {
	tests := []struct {
		name     string
		mod      ModuleCapChecker
		required module.Capability
		wantErr  bool
	}{
		{
			name: "has required capability",
			mod: &mockModule{
				name: "test",
				caps: []module.Capability{module.CapFilesystem},
			},
			required: module.CapFilesystem,
			wantErr:  false,
		},
		{
			name: "missing required capability",
			mod: &mockModule{
				name: "test",
				caps: []module.Capability{module.CapNetwork},
			},
			required: module.CapFilesystem,
			wantErr:  true,
		},
		{
			name: "multiple capabilities includes required",
			mod: &mockModule{
				name: "test",
				caps: []module.Capability{module.CapFilesystem, module.CapNetwork, module.CapIPC},
			},
			required: module.CapNetwork,
			wantErr:  false,
		},
		{
			name: "no capabilities",
			mod: &mockModule{
				name: "test",
				caps: []module.Capability{},
			},
			required: module.CapFilesystem,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckPermission(tt.mod, tt.required)
			if (err != nil) != tt.wantErr {
				t.Errorf("CheckPermission() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateModulePermissions(t *testing.T) {
	tests := []struct {
		name        string
		mod         ModuleCapChecker
		allowedCaps []module.Capability
		wantErr     bool
	}{
		{
			name: "all capabilities allowed",
			mod: &mockModule{
				name: "test",
				caps: []module.Capability{module.CapFilesystem, module.CapNetwork},
			},
			allowedCaps: []module.Capability{module.CapFilesystem, module.CapNetwork, module.CapExec},
			wantErr:     false,
		},
		{
			name: "capability not allowed",
			mod: &mockModule{
				name: "test",
				caps: []module.Capability{module.CapFilesystem, module.CapExec},
			},
			allowedCaps: []module.Capability{module.CapFilesystem},
			wantErr:     true,
		},
		{
			name: "no capabilities needed",
			mod: &mockModule{
				name: "test",
				caps: []module.Capability{},
			},
			allowedCaps: []module.Capability{module.CapFilesystem},
			wantErr:     false,
		},
		{
			name: "empty allowed caps with module caps",
			mod: &mockModule{
				name: "test",
				caps: []module.Capability{module.CapFilesystem},
			},
			allowedCaps: []module.Capability{},
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateModulePermissions(tt.mod, tt.allowedCaps)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateModulePermissions() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateConfigFilePermissions(t *testing.T) {
	t.Run("loose mode skips validation", func(t *testing.T) {
		err := ValidateConfigFilePermissions("/nonexistent", false)
		if err != nil {
			t.Error("expected no error in loose mode")
		}
	})

	t.Run("correct permissions", func(t *testing.T) {
		tmpDir := t.TempDir()
		tmpFile := filepath.Join(tmpDir, "config.toml")

		if err := os.WriteFile(tmpFile, []byte("test"), 0600); err != nil {
			t.Fatal(err)
		}

		err := ValidateConfigFilePermissions(tmpFile, true)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("wrong file permissions strict mode", func(t *testing.T) {
		tmpDir := t.TempDir()
		tmpFile := filepath.Join(tmpDir, "config.toml")

		if err := os.WriteFile(tmpFile, []byte("test"), 0644); err != nil {
			t.Fatal(err)
		}

		err := ValidateConfigFilePermissions(tmpFile, true)
		if err == nil {
			t.Error("expected error for wrong file permissions in strict mode")
		}
	})

	t.Run("loose mode ignores permissions", func(t *testing.T) {
		tmpDir := t.TempDir()
		tmpFile := filepath.Join(tmpDir, "config.toml")

		if err := os.WriteFile(tmpFile, []byte("test"), 0644); err != nil {
			t.Fatal(err)
		}

		err := ValidateConfigFilePermissions(tmpFile, false)
		if err != nil {
			t.Errorf("unexpected error in loose mode: %v", err)
		}
	})
}

func TestValidatePluginPath(t *testing.T) {
	tests := []struct {
		name       string
		pluginPath string
		pluginDir  string
		wantErr    bool
	}{
		{
			name:       "empty path",
			pluginPath: "",
			pluginDir:  "/plugins",
			wantErr:    false,
		},
		{
			name:       "valid relative path",
			pluginPath: "my_plugin.so",
			pluginDir:  "/plugins",
			wantErr:    false,
		},
		{
			name:       "absolute path rejected",
			pluginPath: "/absolute/path/plugin.so",
			pluginDir:  "/plugins",
			wantErr:    true,
		},
		{
			name:       "parent directory path rejected",
			pluginPath: "../outside.so",
			pluginDir:  "/plugins",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePluginPath(tt.pluginPath, tt.pluginDir)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePluginPath() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateResourceLimits(t *testing.T) {
	tests := []struct {
		name    string
		hz      int
		wantErr bool
	}{
		{"valid low", 1, false},
		{"valid high", 1000, false},
		{"valid middle", 30, false},
		{"invalid zero", 0, true},
		{"invalid negative", -1, true},
		{"invalid too high", 1001, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateResourceLimits(tt.hz)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateResourceLimits() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateCapabilityConflicts(t *testing.T) {
	tests := []struct {
		name         string
		modules      []ModuleCapChecker
		allowExec    bool
		allowNetwork bool
		wantErr      bool
	}{
		{
			name: "no conflicts",
			modules: []ModuleCapChecker{
				&mockModule{name: "m1", caps: []module.Capability{module.CapIPC}},
				&mockModule{name: "m2", caps: []module.Capability{}},
			},
			allowExec:    false,
			allowNetwork: false,
			wantErr:      false,
		},
		{
			name: "exec capability conflict",
			modules: []ModuleCapChecker{
				&mockModule{name: "m1", caps: []module.Capability{module.CapExec}},
			},
			allowExec:    false,
			allowNetwork: false,
			wantErr:      true,
		},
		{
			name: "network capability conflict",
			modules: []ModuleCapChecker{
				&mockModule{name: "m1", caps: []module.Capability{module.CapNetwork}},
			},
			allowExec:    false,
			allowNetwork: false,
			wantErr:      true,
		},
		{
			name: "exec allowed",
			modules: []ModuleCapChecker{
				&mockModule{name: "m1", caps: []module.Capability{module.CapExec}},
			},
			allowExec:    true,
			allowNetwork: false,
			wantErr:      false,
		},
		{
			name: "network allowed",
			modules: []ModuleCapChecker{
				&mockModule{name: "m1", caps: []module.Capability{module.CapNetwork}},
			},
			allowExec:    false,
			allowNetwork: true,
			wantErr:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCapabilityConflicts(tt.modules, tt.allowExec, tt.allowNetwork)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateCapabilityConflicts() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
