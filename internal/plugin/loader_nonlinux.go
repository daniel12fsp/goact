//go:build !linux

package plugin

import (
	"errors"

	"my_bar/internal/bar_components"
)

type PluginLoader struct{}

func NewPluginLoader() (*PluginLoader, error) {
	return &PluginLoader{}, nil
}

func (l *PluginLoader) PluginDir() string {
	return ""
}

func (l *PluginLoader) LoadPlugin(pluginName string) (module.Module, error) {
	return nil, errors.New("plugins are only supported on Linux")
}

func (l *PluginLoader) LoadPluginFromPath(path string) (module.Module, error) {
	return nil, errors.New("plugins are only supported on Linux")
}

func (l *PluginLoader) UnloadPlugin(pluginName string) error {
	return nil
}

func (l *PluginLoader) UnloadAll() error {
	return nil
}

func (l *PluginLoader) ListLoaded() []string {
	return nil
}

func (l *PluginLoader) ListAvailable() ([]string, error) {
	return nil, errors.New("plugins are only supported on Linux")
}
