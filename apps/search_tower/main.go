package searchtower

import (
	"errors"

	"my_bar_root/apps/search_tower/tabs"
	uicomponent "ui_toolkit/ui/components"
)

type SearchTower struct {
	config     SearchTowerConfig
	sources    map[string]tabs.TabSource
	activeTab  string
	tabIndex   int
	history    []HistoryEntry
	historyMap map[string]int
}

func New(config SearchTowerConfig, history []HistoryEntry, sources map[string]tabs.TabSource) (*SearchTower, error) {
	if len(config.Tabs) == 0 {
		return nil, errors.New("search tower config requires at least one tab")
	}

	active := config.DefaultTab
	if active == "" {
		active = config.Tabs[0].ID
	}

	index := 0
	found := false
	for i := range config.Tabs {
		if config.Tabs[i].ID == active {
			index = i
			found = true
			break
		}
	}
	if !found {
		return nil, errors.New("default tab is not present in tab list")
	}

	historyCopy := append([]HistoryEntry(nil), history...)
	historyMap := make(map[string]int, len(historyCopy))
	for _, entry := range historyCopy {
		historyMap[entry.Exec] = entry.Count
	}

	return &SearchTower{
		config:     config,
		sources:    sources,
		activeTab:  active,
		tabIndex:   index,
		history:    historyCopy,
		historyMap: historyMap,
	}, nil
}

func (s *SearchTower) ActiveTabID() string {
	return s.activeTab
}

func (s *SearchTower) SwitchNextTab() string {
	if len(s.config.Tabs) == 0 {
		return ""
	}
	s.tabIndex = (s.tabIndex + 1) % len(s.config.Tabs)
	s.activeTab = s.config.Tabs[s.tabIndex].ID
	return s.activeTab
}

func (s *SearchTower) SwitchPreviousTab() string {
	if len(s.config.Tabs) == 0 {
		return ""
	}
	s.tabIndex = (s.tabIndex - 1 + len(s.config.Tabs)) % len(s.config.Tabs)
	s.activeTab = s.config.Tabs[s.tabIndex].ID
	return s.activeTab
}

func (s *SearchTower) Items(query string) []tabs.TabItem {
	source := s.sources[s.activeTab]
	if source == nil {
		return nil
	}

	items := source.Filter(query)
	return s.applyHistoryBoost(items)
}

func (s *SearchTower) Select(item tabs.TabItem) {
	source := s.sources[s.activeTab]
	if source == nil {
		return
	}

	source.OnSelect(item)
	exec := item.Exec
	if exec == "" {
		exec = item.ID
	}
	s.history = IncrementHistory(s.history, exec)
	s.historyMap[exec] = s.historyMap[exec] + 1
}

func (s *SearchTower) UIItems(query string) []uicomponent.SearchTowerItem {
	items := s.Items(query)
	out := make([]uicomponent.SearchTowerItem, 0, len(items))
	for _, item := range items {
		out = append(out, uicomponent.SearchTowerItem{
			ID:    item.ID,
			Label: item.Label,
			Icon:  item.Icon,
			Exec:  item.Exec,
		})
	}
	return out
}

func (s *SearchTower) UISelect(item uicomponent.SearchTowerItem) {
	s.Select(tabs.TabItem{
		ID:    item.ID,
		Label: item.Label,
		Icon:  item.Icon,
		Exec:  item.Exec,
	})
}

func (s *SearchTower) History() []HistoryEntry {
	return append([]HistoryEntry(nil), s.history...)
}

func (s *SearchTower) applyHistoryBoost(items []tabs.TabItem) []tabs.TabItem {
	out := append([]tabs.TabItem(nil), items...)
	if len(out) < 2 {
		return out
	}

	for i := 0; i < len(out)-1; i++ {
		for j := i + 1; j < len(out); j++ {
			execI := out[i].Exec
			if execI == "" {
				execI = out[i].ID
			}
			execJ := out[j].Exec
			if execJ == "" {
				execJ = out[j].ID
			}
			if s.historyMap[execJ] > s.historyMap[execI] {
				out[i], out[j] = out[j], out[i]
			}
		}
	}

	return out
}
