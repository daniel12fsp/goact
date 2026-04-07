package config

import (
	"testing"

	"my_bar/internal/module"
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
