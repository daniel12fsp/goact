package searchtower

import (
	"fmt"
	"maps"
	"sort"

	"search_tower/tabs"
	"toolkit/flux"
	uicomponent "toolkit/ui/components"
)

// SearchTower manages tabs, history, and item selection for the search tower.
type SearchTower struct {
	config Config
	store  *flux.Store
}

// New creates a new SearchTower with the given configuration, history, and tab sources.
func New(config Config, history []HistoryEntry, sources map[string]tabs.TabSource) (*SearchTower, error) {
	if len(config.Tabs) == 0 {
		return nil, fmt.Errorf("search_tower: config requires at least one tab")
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
		return nil, fmt.Errorf("search_tower: default tab is not present in tab list")
	}

	historyCopy := append([]HistoryEntry(nil), history...)
	historyMap := make(map[string]int, len(historyCopy))
	for _, entry := range historyCopy {
		historyMap[entry.Exec] = entry.Count
	}

	initial := controllerState{Sources: maps.Clone(sources), TabIndex: index, History: historyCopy, HistoryMap: historyMap}
	store := flux.NewStore(flux.State{Data: map[string]any{controllerKey: initial}},
		flux.WithVersioning(flux.Chain(controllerReducer(len(config.Tabs)), indexStatusReducer, flux.ComponentStateReducer, flux.FocusReducer)))
	return &SearchTower{config: config, store: store}, nil
}

// ActiveTabID returns the ID of the currently active tab.
func (s *SearchTower) ActiveTabID() string {
	return s.config.Tabs[s.snapshot().TabIndex].ID
}

// SwitchNextTab switches to the next tab and returns its ID.
func (s *SearchTower) SwitchNextTab() string {
	if len(s.config.Tabs) == 0 {
		return ""
	}
	s.store.Dispatch(flux.Action{Type: "search_tower/tab", Payload: 1})
	return s.ActiveTabID()
}

// SwitchPreviousTab switches to the previous tab and returns its ID.
func (s *SearchTower) SwitchPreviousTab() string {
	if len(s.config.Tabs) == 0 {
		return ""
	}
	s.store.Dispatch(flux.Action{Type: "search_tower/tab", Payload: -1})
	return s.ActiveTabID()
}

// Items returns items matching the query in the active tab.
func (s *SearchTower) Items(query string) []tabs.TabItem {
	state := s.snapshot()
	source := state.Sources[s.config.Tabs[state.TabIndex].ID]
	if source == nil {
		return nil
	}

	items := source.Filter(query)
	return applyHistoryBoost(items, state.HistoryMap)
}

// Select handles selection of an item and updates history.
func (s *SearchTower) Select(item tabs.TabItem) {
	state := s.snapshot()
	source := state.Sources[s.config.Tabs[state.TabIndex].ID]
	if source == nil {
		return
	}

	source.OnSelect(item)
	exec := item.Exec
	if exec == "" {
		exec = item.ID
	}
	s.store.Dispatch(flux.Action{Type: "search_tower/selected", Payload: exec})
}

// UIItems returns items as UI component model objects.
func (s *SearchTower) UIItems(query string) []uicomponent.SearchTowerItem {
	items := s.Items(query)
	out := make([]uicomponent.SearchTowerItem, 0, len(items))
	for _, item := range items {
		uiItem := uicomponent.SearchTowerItem{
			ID:          item.ID,
			Label:       item.Label,
			Description: item.Description,
			Icon:        item.Icon,
			Exec:        item.Exec,
		}
		for _, m := range item.Matches {
			uiItem.Matches = append(uiItem.Matches, uicomponent.MatchSpan{Start: m.Start, End: m.End})
		}
		out = append(out, uiItem)
	}
	return out
}

// UIModes exposes only configured modes to the shared launcher footer.
func (s *SearchTower) UIModes() []uicomponent.SearchTowerMode {
	modes := make([]uicomponent.SearchTowerMode, 0, len(s.config.Tabs))
	for _, tab := range s.config.Tabs {
		label := tab.Name
		if label == "" {
			label = tab.ID
		}
		modes = append(modes, uicomponent.SearchTowerMode{ID: tab.ID, Label: label})
	}
	return modes
}

// UISelect handles selection of a UI component item.
func (s *SearchTower) UISelect(item uicomponent.SearchTowerItem) {
	s.Select(tabs.TabItem{
		ID:    item.ID,
		Label: item.Label,
		Icon:  item.Icon,
		Exec:  item.Exec,
	})
}

// History returns a copy of the current history entries.
func (s *SearchTower) History() []HistoryEntry {
	return append([]HistoryEntry(nil), s.snapshot().History...)
}

func applyHistoryBoost(items []tabs.TabItem, history map[string]int) []tabs.TabItem {
	out := append([]tabs.TabItem(nil), items...)
	if len(out) < 2 {
		return out
	}

	sort.SliceStable(out, func(i, j int) bool {
		execI := out[i].Exec
		if execI == "" {
			execI = out[i].ID
		}
		execJ := out[j].Exec
		if execJ == "" {
			execJ = out[j].ID
		}
		return history[execI] > history[execJ]
	})

	return out
}
