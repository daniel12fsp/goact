package searchtower

import (
	"context"
	"strconv"
	"testing"

	"search_tower/tabs"
	uicomponent "toolkit/ui/components"
)

func TestEnterLaunchesThenCloses(t *testing.T) {
	for _, tab := range []string{"desktop", "path"} {
		t.Run(tab, func(t *testing.T) {
			var events []string
			source := tabs.NewDesktopTabSource([]tabs.DesktopEntry{{Name: "Zed", Exec: "zed"}}, func(command string) error {
				events = append(events, command)
				return nil
			})
			config := DefaultConfig()
			config.DefaultTab = tab
			rt := NewRuntimeWithCloseHandler(config, nil, map[string]tabs.TabSource{tab: source}, func() { events = append(events, "close") })
			props := rt.RuntimeRoot().Children[0].Children[0].Props
			component := uicomponent.NewSearchTowerComponent(props)
			component.HandleFocusedKey(uicomponent.KeySymEnter)
			if len(events) != 2 || events[0] != "zed" || events[1] != "close" {
				t.Fatalf("Enter events = %v, want [zed close]", events)
			}
			if history := rt.Controller().History(); len(history) != 1 || history[0].Exec != "zed" {
				t.Fatalf("selection history = %v", history)
			}
		})
	}
}

func TestEnterWithNoResultsDoesNotClose(t *testing.T) {
	closed := false
	rt := NewRuntimeWithCloseHandler(DefaultConfig(), nil, nil, func() { closed = true })
	component := uicomponent.NewSearchTowerComponent(rt.RuntimeRoot().Children[0].Children[0].Props)
	component.Handle(context.Background(), uicomponent.Event{Type: uicomponent.EventKeyPress, KeySym: uicomponent.KeySymEnter})
	if closed {
		t.Fatal("empty selection must not close launcher")
	}
}

func TestSelectionCyclesAtBothEnds(t *testing.T) {
	for _, count := range []int{0, 1, 15} {
		t.Run(strconv.Itoa(count), func(t *testing.T) {
			entries := make([]tabs.DesktopEntry, count)
			for i := range entries {
				entries[i] = tabs.DesktopEntry{Name: string(rune('A' + i))}
			}
			rt := NewRuntime(DefaultConfig(), nil, map[string]tabs.TabSource{"desktop": tabs.NewDesktopTabSource(entries, nil)})
			component := uicomponent.NewSearchTowerComponent(rt.RuntimeRoot().Children[0].Children[0].Props)
			component.HandleFocusedKey(uicomponent.KeySymArrowUp)
			want := max(0, count-1)
			if got := component.GetState().Extra["highlighted"]; got != want {
				t.Fatalf("Up from first = %v, want %d", got, want)
			}
			component.HandleFocusedKey(uicomponent.KeySymArrowDown)
			if got := component.GetState().Extra["highlighted"]; got != 0 {
				t.Fatalf("Down from last = %v, want 0", got)
			}
			for i := 0; i < count; i++ {
				component.HandleFocusedKey(uicomponent.KeySymArrowDown)
			}
			if got := component.GetState().Extra["highlighted"]; got != 0 {
				t.Fatalf("full cycle = %v, want 0", got)
			}
		})
	}
}
