package components

import (
	"context"
	"testing"
)

func launcherDesignFixture() *SearchTowerComponent {
	items := make([]SearchTowerItem, 14)
	for i := range items {
		items[i] = SearchTowerItem{Label: "Application", Description: "Description", Icon: "app"}
	}
	items[0].Icon = ""
	items[0].Matches = []MatchSpan{{Start: 0, End: 3}}
	controller := &fakeSearchController{activeTab: "desktop", items: items}
	return NewSearchTowerComponent(map[string]any{"controller": controller, "maxVisible": 11})
}

func TestLauncherFrameAndViewport(t *testing.T) {
	root := launcherDesignFixture().renderLauncher()
	if root.Style.Align != "stretch" || root.Style.BorderRadius != 12 {
		t.Fatalf("launcher frame style = %+v", root.Style)
	}
	header, body := root.Children[0], root.Children[1]
	if header.Children[0].Text != "MODE: desktop" || header.Children[1].Text != "Search applications..." {
		t.Fatalf("header = %+v", header)
	}
	rows := body.Children[0].Children
	if len(rows) != 11 || len(body.Children) != 2 || body.Style.Height != 330 {
		t.Fatalf("viewport = %+v", body)
	}
}

func TestLauncherRowsAndStatus(t *testing.T) {
	root := launcherDesignFixture().renderLauncher()
	rows := root.Children[1].Children[0].Children
	footer := root.Children[2]
	if rows[0].Style.Background == nil || rows[1].Style.Background != nil || rows[0].Children[0].Style.Background == nil {
		t.Fatal("selection must use a row background and left indicator")
	}
	if rows[0].Children[1].ImageSrc != "application-x-executable" || rows[0].Children[3].Text != "— Description" {
		t.Fatal("missing icon fallback or inline description")
	}
	status := footer.Children[1].Children
	if status[len(status)-1].Text != "1 / 14" {
		t.Fatalf("status = %+v", status)
	}
}

func TestLauncherScrollKeepsFooterFixed(t *testing.T) {
	c := launcherDesignFixture()
	footer := c.renderLauncher().Children[2]
	for i := 0; i < 13; i++ {
		c.HandleFocusedKey(KeySymArrowDown)
	}
	root := c.renderLauncher()
	track := root.Children[1].Children[1]
	if c.scrollOffset != 3 || len(track.Children) != 2 || track.Children[0].Style.Height <= 0 {
		t.Fatalf("scrolled track=%+v offset=%d", track, c.scrollOffset)
	}
	if root.Children[2].Style.Height != footer.Style.Height {
		t.Fatal("scrolling changed footer geometry")
	}
}

func TestLauncherHeaderKeepsContentInsideStroke(t *testing.T) {
	header := NewSearchTowerComponent(nil).launcherHeader("desktop")
	if header.Style.BorderWidth != 1 || header.Style.Height != 30 {
		t.Fatalf("header must keep its pixel-aligned 1px stroke: %+v", header.Style)
	}
	if header.Style.Padding[1] != 10 || header.Style.Padding[3] != 10 {
		t.Fatalf("header content must clear the rounded stroke: %+v", header.Style.Padding)
	}
}

func TestLauncherQueryAndEmptyState(t *testing.T) {
	c := NewSearchTowerComponent(nil)
	root := c.renderLauncher()
	body := root.Children[1]
	if body.Children[0].Children[0].Text != "No results" {
		t.Fatal("missing empty state")
	}
	status := root.Children[2].Children[1].Children
	if status[len(status)-1].Text != "0 / 0" {
		t.Fatal("empty selection counter must be zero")
	}
	c.props.Controller = &fakeSearchController{activeTab: "path"}
	if c.launcherHeader("path").Children[1].Text != "Run a command..." {
		t.Fatal("path placeholder must describe command launching")
	}
	if err := c.SetState(context.Background(), ComponentStatePatch{Value: "日本語"}); err != nil {
		t.Fatal(err)
	}
	if c.launcherHeader("path").Children[1].Text != "日本語" {
		t.Fatal("query is not rendered")
	}
	c.props.MaxVisible = 0
	_, _, rows := c.launcherRange()
	if rows != searchDefaultRows {
		t.Fatal("missing default row limit")
	}
	c.props.Overflow = "visible"
	c.items = make([]SearchTowerItem, 10)
	start, end, rows := c.launcherRange()
	if start != 0 || end != 10 || rows != 10 {
		t.Fatalf("unbounded range = %d,%d,%d", start, end, rows)
	}
}
