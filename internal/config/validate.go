package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"my_bar/internal/bar_components"
)

var (
	ErrUndeclaredCapability = errors.New("module attempts to use undeclared capability")
	ErrConfigPermissions    = errors.New("config file has incorrect permissions")
	ErrPluginPath           = errors.New("invalid plugin path")
	ErrResourceLimits       = errors.New("invalid resource limits")
	ErrCapabilityConflict   = errors.New("module capability conflict detected")
)

type ModuleCapChecker interface {
	Name() string
	Capabilities() []module.Capability
}

func ValidateCapabilities(mod ModuleCapChecker) error {
	caps := mod.Capabilities()

	for _, cap := range caps {
		switch cap {
		case module.CapFilesystem, module.CapNetwork, module.CapIPC, module.CapExec:
		default:
			return fmt.Errorf("module %s declares unknown capability: %s", mod.Name(), cap)
		}
	}

	return nil
}

func CheckPermission(mod ModuleCapChecker, required module.Capability) error {
	caps := mod.Capabilities()

	for _, cap := range caps {
		if cap == required {
			return nil
		}
	}

	return fmt.Errorf("module %s lacks capability %s: %w", mod.Name(), required, ErrUndeclaredCapability)
}

func ValidateModulePermissions(mod ModuleCapChecker, allowedCaps []module.Capability) error {
	moduleCaps := mod.Capabilities()

	for _, modCap := range moduleCaps {
		found := false
		for _, allowedCap := range allowedCaps {
			if modCap == allowedCap {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("module %s requests capability %s not in allowed set", mod.Name(), modCap)
		}
	}

	return nil
}

func ValidateConfigFilePermissions(path string, strictMode bool) error {
	if !strictMode {
		return nil
	}

	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("failed to stat config file: %w", err)
	}

	perms := info.Mode().Perm()
	if perms != 0600 {
		return fmt.Errorf("%w: expected 0600, got %04o", ErrConfigPermissions, perms)
	}

	return nil
}

func ValidatePluginPath(pluginPath, pluginDir string) error {
	if pluginPath == "" {
		return nil
	}

	if filepath.IsAbs(pluginPath) {
		return fmt.Errorf("%w: plugin path must be relative to plugin directory", ErrPluginPath)
	}

	if filepath.Dir(pluginPath) != "." && filepath.Dir(pluginPath) != "" {
		cleanPath := filepath.Clean(pluginPath)
		if cleanPath == ".." || len(cleanPath) >= 3 && cleanPath[:3] == "../" {
			return fmt.Errorf("%w: plugin path cannot escape plugin directory", ErrPluginPath)
		}
	}

	fullPath := filepath.Join(pluginDir, pluginPath)
	absPath, err := filepath.Abs(fullPath)
	if err != nil {
		return fmt.Errorf("failed to resolve plugin path: %w", err)
	}

	absPluginDir, err := filepath.Abs(pluginDir)
	if err != nil {
		return fmt.Errorf("failed to resolve plugin directory: %w", err)
	}

	if filepath.Dir(absPath) != absPluginDir {
		return fmt.Errorf("%w: plugin path resolves outside plugin directory", ErrPluginPath)
	}

	return nil
}

func ValidateResourceLimits(maxUpdateHz int) error {
	if maxUpdateHz < 1 || maxUpdateHz > 1000 {
		return fmt.Errorf("%w: max_update_hz must be 1-1000, got %d", ErrResourceLimits, maxUpdateHz)
	}

	return nil
}

func ValidateCapabilityConflicts(modules []ModuleCapChecker, allowExec, allowNetwork bool) error {
	for _, mod := range modules {
		caps := mod.Capabilities()
		for _, cap := range caps {
			if cap == module.CapExec && !allowExec {
				return fmt.Errorf("%w: module %s requires exec capability but not allowed", ErrCapabilityConflict, mod.Name())
			}
			if cap == module.CapNetwork && !allowNetwork {
				return fmt.Errorf("%w: module %s requires network capability but not allowed", ErrCapabilityConflict, mod.Name())
			}
		}
	}

	return nil
}
