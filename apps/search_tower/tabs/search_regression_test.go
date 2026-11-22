package tabs

import (
	"strings"
	"testing"
)

func TestDesktopSearchDoesNotPoolCharactersAcrossMetadata(t *testing.T) {
	source := NewDesktopTabSource([]DesktopEntry{
		{Name: "Screensaver", GenericName: "Screensaver", Comment: "Screensaver settings", Categories: []string{"Settings", "DesktopSettings"}, Keywords: []string{"screensaver"}},
		{Name: "System Info", GenericName: "System information", Comment: "System settings", Categories: []string{"Settings", "DesktopSettings"}, Keywords: []string{"system", "settings"}},
	}, nil)
	if got := source.Filter("s"); len(got) != 2 {
		t.Fatalf("initial search = %+v, want both applications", got)
	}
	for _, query := range []string{strings.Repeat("s", 11), strings.Repeat("s", 11) + "%"} {
		if got := source.Filter(query); len(got) != 0 {
			t.Errorf("query %q matched unrelated metadata: %+v", query, got)
		}
	}
}

func TestDesktopSearchLiteralSymbols(t *testing.T) {
	source := NewDesktopTabSource([]DesktopEntry{{Name: "Plain App"}, {Name: "100% Tool"}}, nil)
	for _, query := range []string{"%", "100%"} {
		got := source.Filter(query)
		if len(got) != 1 || got[0].Label != "100% Tool" {
			t.Fatalf("query %q = %+v, want only 100%% Tool", query, got)
		}
	}
}

func TestPathSearchLiteralSymbols(t *testing.T) {
	dir := t.TempDir()
	createExecutable(t, dir, "plain-app")
	createExecutable(t, dir, "percent%tool")
	t.Setenv("PATH", dir)
	source := NewPathTabSource(nil)
	got := source.Filter("%")
	if len(got) != 1 || got[0].Label != "percent%tool" {
		t.Fatalf("symbol query = %+v, want percent%%tool", got)
	}
}

func TestDesktopSearchHighlightsOnlyLabelMatches(t *testing.T) {
	source := NewDesktopTabSource([]DesktopEntry{{Name: "Café", GenericName: "Coffee shop", Comment: "Café menu"}}, nil)
	got := source.Filter("cafe")
	if len(got) != 1 || len(got[0].Matches) != 1 {
		t.Fatalf("name matches = %+v", got)
	}
	if span := got[0].Matches[0]; span.Start != 0 || span.End != 4 {
		t.Fatalf("label span = %+v, want [0,4)", span)
	}
	got = source.Filter("shop")
	if len(got) != 1 || len(got[0].Matches) != 0 {
		t.Fatalf("metadata-only match must not highlight label: %+v", got)
	}
	if got := source.Filter(""); len(got[0].Matches) != 0 {
		t.Fatalf("empty search retained highlights: %+v", got)
	}
}
