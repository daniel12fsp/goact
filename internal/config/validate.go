package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var (
	ErrConfigPermissions = errors.New("config file has incorrect permissions")
	ErrPluginPath        = errors.New("invalid plugin path")
	ErrResourceLimits    = errors.New("invalid resource limits")
)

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
