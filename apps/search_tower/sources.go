package searchtower

import "my_bar_root/apps/search_tower/tabs"

type TabSourceFactory interface {
	Create(tab SearchTowerTab, entries []tabs.DesktopEntry, launcher func(string) error) tabs.TabSource
}

type TabSourceFactoryFunc func(tab SearchTowerTab, entries []tabs.DesktopEntry, launcher func(string) error) tabs.TabSource

func (f TabSourceFactoryFunc) Create(tab SearchTowerTab, entries []tabs.DesktopEntry, launcher func(string) error) tabs.TabSource {
	if f == nil {
		return nil
	}
	return f(tab, entries, launcher)
}

var defaultTabSourceFactory TabSourceFactory = TabSourceFactoryFunc(func(tab SearchTowerTab, entries []tabs.DesktopEntry, launcher func(string) error) tabs.TabSource {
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

func BuildSources(config SearchTowerConfig, launcher func(string) error) map[string]tabs.TabSource {
	return BuildSourcesWithFactory(config, launcher, defaultTabSourceFactory)
}

func BuildSourcesWithFactory(config SearchTowerConfig, launcher func(string) error, factory TabSourceFactory) map[string]tabs.TabSource {
	sources := make(map[string]tabs.TabSource, len(config.Tabs))

	entries, _ := tabs.LoadDesktopEntries(nil)
	actualFactory := factory
	if actualFactory == nil {
		actualFactory = defaultTabSourceFactory
	}

	for _, tab := range config.Tabs {
		source := actualFactory.Create(tab, entries, launcher)
		if source != nil {
			sources[tab.ID] = source
		}
	}

	return sources
}
