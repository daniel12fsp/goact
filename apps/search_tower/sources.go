package searchtower

import "ui_toolkit_root/apps/search_tower/tabs"

// TabSourceFactoryFunc is a function type that implements TabSourceFactory.
type TabSourceFactoryFunc func(tab Tab, entries []tabs.DesktopEntry, launcher func(string) error) tabs.TabSource

// Create calls the factory function to create a TabSource.
func (f TabSourceFactoryFunc) Create(tab Tab, entries []tabs.DesktopEntry, launcher func(string) error) tabs.TabSource {
	if f == nil {
		return nil
	}
	return f(tab, entries, launcher)
}

func defaultTabSourceFactory() TabSourceFactory {
	return TabSourceFactoryFunc(func(tab Tab, entries []tabs.DesktopEntry, launcher func(string) error) tabs.TabSource {
		switch tab.Type {
		case TabTypeDrun:
			return tabs.NewDrunTabSource(entries, launcher)
		case TabTypeWindow:
			return tabs.NewWindowTabSource()
		case TabTypeRun:
			return tabs.NewRunTabSource()
		default:
			return nil
		}
	})
}

// BuildSources builds tab sources from the configuration using the default factory.
func BuildSources(config Config, launcher func(string) error) map[string]tabs.TabSource {
	return BuildSourcesWithFactory(config, launcher, defaultTabSourceFactory())
}

// BuildSourcesWithFactory builds tab sources using a custom factory.
func BuildSourcesWithFactory(config Config, launcher func(string) error, factory TabSourceFactory) map[string]tabs.TabSource {
	sources := make(map[string]tabs.TabSource, len(config.Tabs))

	entries, loadErr := tabs.LoadDesktopEntries(nil)
	_ = loadErr
	actualFactory := factory
	if actualFactory == nil {
		actualFactory = defaultTabSourceFactory()
	}

	for _, tab := range config.Tabs {
		source := actualFactory.Create(tab, entries, launcher)
		if source != nil {
			sources[tab.ID] = source
		}
	}

	return sources
}
