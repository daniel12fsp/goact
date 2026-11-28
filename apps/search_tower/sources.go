package searchtower

import (
	"search_tower/tabs"
	"toolkit/log"
)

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
		case TabTypeDesktop:
			return tabs.NewDesktopTabSource(entries, launcher)
		case TabTypePath:
			return tabs.NewPathTabSource(launcher)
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

	var entries []tabs.DesktopEntry
	for _, tab := range config.Tabs {
		if tab.Type == TabTypeDesktop {
			var err error
			entries, err = tabs.LoadDesktopEntries(nil)
			if err != nil {
				log.Warn("search_tower: load desktop sources", "error", err)
			}
			break
		}
	}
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
