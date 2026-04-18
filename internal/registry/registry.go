package registry

import (
	"fmt"
	"sync"
	"time"

	"github.com/BurntSushi/toml"

	"my_bar/internal/config"
	"my_bar/internal/log"
	"my_bar/internal/bar_components"
	"my_bar/internal/plugin"
)

var (
	registryMu sync.RWMutex
	registry   = make(map[string]func() module.Module)
)

func Register(name string, factory func() module.Module) {
	registryMu.Lock()
	defer registryMu.Unlock()
	registry[name] = factory
}

func Get(name string) (module.Module, bool) {
	registryMu.RLock()
	defer registryMu.RUnlock()
	factory, exists := registry[name]
	if !exists {
		return nil, false
	}
	return factory(), true
}

func List() []string {
	registryMu.RLock()
	defer registryMu.RUnlock()
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	return names
}

func LoadPluginsFromConfig(cfg *config.Config) error {
	loader, err := plugin.NewPluginLoader()
	if err != nil {
		return fmt.Errorf("failed to create plugin loader: %w", err)
	}

	verifier, err := plugin.NewSignatureVerifier()
	if err != nil {
		return fmt.Errorf("failed to create signature verifier: %w", err)
	}

	verifier.SetStrict(cfg.Security.StrictPlugins)

	for moduleName, primitive := range cfg.Modules.Modules {
		plugincfg, err := config.ParsePluginConfig(primitive)
		if err != nil {
			log.Error("failed to parse plugin config", "module", moduleName, "error", err)
			continue
		}

		if !plugincfg.Enabled {
			continue
		}

		if plugincfg.Plugin == "" {
			continue
		}

		pluginPath := plugincfg.Plugin

		if cfg.Security.VerifyPlugins {
			if err := verifier.VerifyPlugin(pluginPath); err != nil {
				if err == plugin.ErrNoSignature && cfg.Security.AllowUnsignedPlugins {
					log.Warn("plugin is unsigned", "plugin", pluginPath)
				} else if err != nil {
					log.Error("plugin verification failed", "plugin", pluginPath, "error", err)
					continue
				}
			}
		}

		m, err := loader.LoadPlugin(pluginPath)
		if err != nil {
			log.Error("failed to load plugin", "plugin", pluginPath, "error", err)
			continue
		}

		pluginWrapper := plugin.NewPluginSandboxWrapper(
			m,
			plugin.NewPluginSandbox(module.Limits{
				MaxGoroutines:   10,
				MemoryBytes:     50 * 1024 * 1024,
				UpdateFrequency: plugincfg.GetUpdateIntervalDefault(),
				Timeout:         5 * time.Second,
			}),
			plugin.NewGoSandbox(),
		)

		registryMu.Lock()
		registry[moduleName] = func() module.Module {
			return pluginWrapper
		}
		registryMu.Unlock()

		log.Info("loaded plugin", "plugin", pluginPath, "as", moduleName)
	}

	return nil
}

func LoadModule(name string, primitive toml.Primitive) (module.Module, error) {
	registryMu.RLock()
	factory, exists := registry[name]
	registryMu.RUnlock()

	if exists {
		return factory(), nil
	}

	plugincfg, err := config.ParsePluginConfig(primitive)
	if err != nil {
		return nil, fmt.Errorf("failed to parse module config: %w", err)
	}

	if plugincfg.Plugin != "" {
		loader, err := plugin.NewPluginLoader()
		if err != nil {
			return nil, fmt.Errorf("failed to create plugin loader: %w", err)
		}

		m, err := loader.LoadPlugin(plugincfg.Plugin)
		if err != nil {
			return nil, fmt.Errorf("failed to load plugin: %w", err)
		}

		return m, nil
	}

	return nil, fmt.Errorf("module %s not found", name)
}
