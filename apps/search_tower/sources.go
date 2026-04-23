package searchtower

import "my_bar_root/apps/search_tower/tabs"

func BuildSources(config SearchTowerConfig, launcher func(string) error) map[string]tabs.TabSource {
	sources := make(map[string]tabs.TabSource, len(config.Tabs))

	entries, _ := tabs.LoadDesktopEntries(nil)

	for _, tab := range config.Tabs {
		switch tab.Type {
		case TabTypeDrun:
			sources[tab.ID] = tabs.NewDrunTabSource(entries, launcher)
		case TabTypeWindow:
			sources[tab.ID] = tabs.NewWindowTabSource()
		case TabTypeRun:
			sources[tab.ID] = tabs.NewRunTabSource()
		}
	}

	return sources
}
