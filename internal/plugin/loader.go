//go:build linux

package plugin

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"plugin"
	"sync"

	"my_bar/internal/bar_components"
)

type PluginLoader struct {
	pluginDir string
	loaded    map[string]*loadedPlugin
	mu        sync.RWMutex
}

type loadedPlugin struct {
	path   string
	module module.Module
}

func NewPluginLoader() (*PluginLoader, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	pluginDir := filepath.Join(homeDir, ".local", "share", "my_bar", "plugins")

	if err := os.MkdirAll(pluginDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create plugin directory: %w", err)
	}

	return &PluginLoader{
		pluginDir: pluginDir,
		loaded:    make(map[string]*loadedPlugin),
	}, nil
}

func (l *PluginLoader) PluginDir() string {
	return l.pluginDir
}

func (l *PluginLoader) LoadPlugin(pluginName string) (module.Module, error) {
	l.mu.RLock()
	if loaded, exists := l.loaded[pluginName]; exists {
		l.mu.RUnlock()
		return loaded.module, nil
	}
	l.mu.RUnlock()

	pluginPath := filepath.Join(l.pluginDir, pluginName)

	if !filepath.IsAbs(pluginPath) {
		return nil, errors.New("plugin path must be within plugin directory")
	}

	absPath, err := filepath.Abs(pluginPath)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve plugin path: %w", err)
	}

	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("plugin not found: %s", absPath)
	}

	p, err := plugin.Open(absPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load plugin: %w", err)
	}

	moduleSym, err := p.Lookup("Module")
	if err != nil {
		return nil, fmt.Errorf("plugin does not export 'Module' symbol: %w", err)
	}

	moduleFunc, ok := moduleSym.(func() module.Module)
	if !ok {
		return nil, errors.New("plugin 'Module' symbol must be func() module.Module")
	}

	loadedModule := moduleFunc()

	if loadedModule == nil {
		return nil, errors.New("plugin Module() returned nil")
	}

	nameSym, err := p.Lookup("Name")
	if err == nil {
		if nameFunc, ok := nameSym.(func() string); ok {
			pluginName := nameFunc()
			if loadedModule.Name() != pluginName {
				return nil, fmt.Errorf("plugin name mismatch: expected %s, got %s", pluginName, loadedModule.Name())
			}
		}
	}

	l.mu.Lock()
	l.loaded[pluginName] = &loadedPlugin{
		path:   absPath,
		module: loadedModule,
	}
	l.mu.Unlock()

	return loadedModule, nil
}

func (l *PluginLoader) LoadPluginFromPath(path string) (module.Module, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve plugin path: %w", err)
	}

	relPath, err := filepath.Rel(l.pluginDir, absPath)
	if err != nil {
		return nil, fmt.Errorf("plugin path must be within plugin directory: %w", err)
	}

	if relPath == absPath || len(relPath) > 0 && relPath[0] == '.' {
		return nil, errors.New("plugin path must be within plugin directory")
	}

	return l.LoadPlugin(filepath.Base(absPath))
}

func (l *PluginLoader) UnloadPlugin(pluginName string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if _, exists := l.loaded[pluginName]; !exists {
		return nil
	}

	delete(l.loaded, pluginName)
	return nil
}

func (l *PluginLoader) UnloadAll() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.loaded = make(map[string]*loadedPlugin)
	return nil
}

func (l *PluginLoader) ListLoaded() []string {
	l.mu.RLock()
	defer l.mu.RUnlock()

	names := make([]string, 0, len(l.loaded))
	for name := range l.loaded {
		names = append(names, name)
	}
	return names
}

func (l *PluginLoader) ListAvailable() ([]string, error) {
	entries, err := os.ReadDir(l.pluginDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read plugin directory: %w", err)
	}

	plugins := make([]string, 0)
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".so" {
			plugins = append(plugins, entry.Name())
		}
	}

	return plugins, nil
}
